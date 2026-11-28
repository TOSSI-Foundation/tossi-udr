// Copyright 2024-present Intel Corporation
// Copyright 2019 free5GC.org
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"os"

	tossilog "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"github.com/TOSSI-Foundation/tossi-udr/logger"
	"github.com/TOSSI-Foundation/tossi-udr/service"
	"github.com/urfave/cli/v3"
)

var UDR = &service.UDR{}

func main() {
	app := &cli.Command{}
	app.Name = "udr"
	tossilog.LogStart(logger.AppLog, "UDR")
	app.Usage = "Unified Data Repository"
	app.UsageText = "udr -cfg <udr_config_file.conf>"
	app.Action = action
	app.Flags = UDR.GetCliCmd()
	if err := app.Run(context.Background(), os.Args); err != nil {
		logger.AppLog.Fatalw("UDR run failed", "error", err)
	}
}

func action(ctx context.Context, c *cli.Command) error {
	if err := UDR.Initialize(c); err != nil {
		logger.CfgLog.Errorw("Action failed", "error", err)
		return fmt.Errorf("failed to initialize")
	}

	tossilog.StartStatus(logger.AppLog, "UDR", nil)
	UDR.Start()

	return nil
}
