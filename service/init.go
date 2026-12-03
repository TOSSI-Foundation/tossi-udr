// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
// Copyright 2019 free5GC.org
// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
//
// SPDX-License-Identifier: Apache-2.0
//

package service

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"

	openapiLogger "github.com/TOSSI-Foundation/Tossi-libs/openapi/logger"
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/TOSSI-Foundation/Tossi-libs/util/http2_util"
	utilLogger "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	udrContext "github.com/TOSSI-Foundation/tossi-udr/context"
	"github.com/TOSSI-Foundation/tossi-udr/datarepository"
	"github.com/TOSSI-Foundation/tossi-udr/factory"
	"github.com/TOSSI-Foundation/tossi-udr/logger"
	"github.com/TOSSI-Foundation/tossi-udr/metrics"
	"github.com/TOSSI-Foundation/tossi-udr/nfregistration"
	"github.com/TOSSI-Foundation/tossi-udr/polling"
	"github.com/TOSSI-Foundation/tossi-udr/producer"
	"github.com/TOSSI-Foundation/tossi-udr/util"
	"github.com/urfave/cli/v3"
)

type UDR struct{}

type (
	// Config information.
	Config struct {
		cfg string
	}
)

var config Config

var udrCLi = []cli.Flag{
	&cli.StringFlag{
		Name:     "cfg",
		Usage:    "udr config file",
		Required: true,
	},
}

func (*UDR) GetCliCmd() (flags []cli.Flag) {
	return udrCLi
}

func (udr *UDR) Initialize(c *cli.Command) error {
	config = Config{
		cfg: c.String("cfg"),
	}

	absPath, err := filepath.Abs(config.cfg)
	if err != nil {
		logger.CfgLog.Errorw("Initialize failed", "error", err)
		return err
	}

	if err := factory.InitConfigFactory(absPath); err != nil {
		return err
	}

	factory.UdrConfig.CfgLocation = absPath

	udr.setLogLevel()

	if err := factory.CheckConfigVersion(); err != nil {
		return err
	}
	return nil
}

func (udr *UDR) setLogLevel() {
	cfgLogger := factory.UdrConfig.Logger
	if cfgLogger == nil {
		logger.InitLog.Warnw("No log level in the configuration: using the default")
		return
	}

	utilLogger.ApplyLogSetting("UDR", cfgLogger.UDR, logger.InitLog, logger.SetLogLevel)
	utilLogger.ApplyLogSetting("OpenApi", cfgLogger.OpenApi, openapiLogger.OpenapiLog, openapiLogger.SetLogLevel)
	utilLogger.ApplyLogSetting("Util", cfgLogger.Util, utilLogger.UtilLog, utilLogger.SetLogLevel)
}

func (udr *UDR) Start() {
	// get config file info
	config := factory.UdrConfig
	mongodb := config.Configuration.Mongodb
	logger.InitLog.Infow("Configuration loaded", "version", config.Info.Version, "description", config.Info.Description)

	// Connect to MongoDB
	producer.ConnectMongo(mongodb.Url, mongodb.Name, mongodb.AuthUrl, mongodb.AuthKeysDbName)

	// Serving without these means every subscriber lookup, and every write that
	// filters by the same key, scans its whole collection -- a cost that grows
	// with the number of subscribers provisioned and that nothing at runtime
	// reports. Exit instead, and let the deployment restart the UDR once
	// MongoDB accepts the writes.
	if err := producer.EnsureIndexes(); err != nil {
		logger.InitLog.Fatalw("Could not ensure the UDR indexes", "error", err)
	}

	logger.InitLog.Infow("Starting the NF services")

	router := utilLogger.NewGinWithZap(logger.GinLog)

	datarepository.AddService(router)

	go metrics.InitMetrics()

	self := udrContext.UDR_Self()
	util.InitUdrContext(self)

	plmnConfigChan := make(chan []models.PlmnId, 1)
	ctx, cancelServices := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		polling.StartPollingService(ctx, factory.UdrConfig.Configuration.WebuiUri, plmnConfigChan)
	}()
	if factory.UdrConfig.Configuration.EnableNfLoadReport {
		cpus := nfregistration.EnableLoadReport(factory.UdrConfig.Configuration.NfLoadCpus)
		logger.InitLog.Infow("NF load is reported in the NRF heartbeat, as a percentage of the CPUs", "cpus", cpus)
	}
	go func() {
		defer wg.Done()
		nfregistration.StartNfRegistrationService(ctx, plmnConfigChan)
	}()

	addr := fmt.Sprintf("%s:%d", self.BindingIPv4, self.SBIPort)

	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signalChannel
		udr.Terminate(cancelServices, &wg)
		os.Exit(0)
	}()

	sslLog := filepath.Dir(factory.UdrConfig.CfgLocation) + "/sslkey.log"
	server, err := http2_util.NewServer(addr, sslLog, router)
	if server == nil {
		logger.InitLog.Errorw("Initialize HTTP server failed", "error", err)
		return
	}

	if err != nil {
		logger.InitLog.Warnw("SBI server could not be set up", "error", err)
	}

	serverScheme := factory.UdrConfig.Configuration.Sbi.Scheme
	switch serverScheme {
	case "http":
		err = server.ListenAndServe()
	case "https":
		err = server.ListenAndServeTLS(self.PEM, self.Key)
	default:
		logger.InitLog.Fatalw("HTTP server setup failed: invalid server scheme", "server_scheme", utilLogger.Text(serverScheme))
		return
	}

	if err != nil {
		logger.InitLog.Fatalw("Http server setup failed", "error", err)
	}
}

func (udr *UDR) Terminate(cancelServices context.CancelFunc, wg *sync.WaitGroup) {
	logger.InitLog.Infow("TossiCore UDR stopping")
	cancelServices()
	nfregistration.DeregisterNF()
	wg.Wait()
	logger.InitLog.Infow("TossiCore UDR stopped")
}
