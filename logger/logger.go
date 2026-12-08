// SPDX-FileCopyrightText: 2024 Intel Corporation
// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	tossilog "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	log                *zap.Logger
	AppLog             *zap.SugaredLogger
	InitLog            *zap.SugaredLogger
	CfgLog             *zap.SugaredLogger
	HandlerLog         *zap.SugaredLogger
	DataRepoLog        *zap.SugaredLogger
	UtilLog            *zap.SugaredLogger
	HttpLog            *zap.SugaredLogger
	ConsumerLog        *zap.SugaredLogger
	GinLog             *zap.SugaredLogger
	PollConfigLog      *zap.SugaredLogger
	NrfRegistrationLog *zap.SugaredLogger
	atomicLevel        zap.AtomicLevel
)

func init() {
	atomicLevel = zap.NewAtomicLevelAt(zap.InfoLevel)
	log = tossilog.NewTossiLogger(atomicLevel)
	// P1: no subscriber identifier in any log line or field (redact_core.go).
	log = log.WithOptions(zap.WrapCore(NewRedactingCore))

	AppLog = log.Sugar().With("component", "UDR", "category", "App")
	InitLog = log.Sugar().With("component", "UDR", "category", "Init")
	CfgLog = log.Sugar().With("component", "UDR", "category", "CFG")
	HandlerLog = log.Sugar().With("component", "UDR", "category", "HDLR")
	DataRepoLog = log.Sugar().With("component", "UDR", "category", "DRepo")
	UtilLog = log.Sugar().With("component", "UDR", "category", "Util")
	HttpLog = log.Sugar().With("component", "UDR", "category", "HTTP")
	ConsumerLog = log.Sugar().With("component", "UDR", "category", "Consumer")
	GinLog = log.Sugar().With("component", "UDR", "category", "GIN")
	PollConfigLog = log.Sugar().With("component", "UDR", "category", "PollConfig")
	NrfRegistrationLog = log.Sugar().With("component", "UDR", "category", "NrfRegistration")
}

// SetLogLevel: set the log level (panic|fatal|error|warn|info|debug)
func SetLogLevel(level zapcore.Level) {
	CfgLog.Infow("Log level set", "level", level)
	atomicLevel.SetLevel(level)
}
