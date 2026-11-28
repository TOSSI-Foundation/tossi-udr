// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0
//

package util

import (
	"fmt"
	"os"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/google/uuid"
	"github.com/TOSSI-Foundation/tossi-udr/context"
	"github.com/TOSSI-Foundation/tossi-udr/factory"
	"github.com/TOSSI-Foundation/tossi-udr/logger"
)

func InitUdrContext(context *context.UDRContext) {
	config := factory.UdrConfig
	logger.UtilLog.Infow("Configuration loaded", "version", config.Info.Version, "description", config.Info.Description)
	configuration := config.Configuration
	context.NfId = uuid.New().String()
	context.RegisterIPv4 = factory.UDR_DEFAULT_IPV4 // default localhost
	context.SBIPort = factory.UDR_DEFAULT_PORT_INT  // default port
	if sbi := configuration.Sbi; sbi != nil {
		context.UriScheme = models.UriScheme(sbi.Scheme)
		if sbi.RegisterIPv4 != "" {
			context.RegisterIPv4 = sbi.RegisterIPv4
		}
		if sbi.Port != 0 {
			context.SBIPort = sbi.Port
		}
		if tls := sbi.Tls; tls != nil {
			if tls.Key != "" {
				context.Key = tls.Key
			}
			if tls.Pem != "" {
				context.PEM = tls.Pem
			}
		}
		setBindingIPv4(context, sbi)
	}
	if configuration.NrfUri != "" {
		context.NrfUri = configuration.NrfUri
	} else {
		logger.UtilLog.Warnw("No NRF address configured: using localhost")
		context.NrfUri = fmt.Sprintf("%s://%s:%d", context.UriScheme, "127.0.0.1", 29510)
	}
}

func setBindingIPv4(context *context.UDRContext, sbi *factory.Sbi) {
	context.BindingIPv4 = os.Getenv(sbi.BindingIPv4)
	if context.BindingIPv4 != "" {
		logger.UtilLog.Infow("Reading the SBI server address from the environment")
	} else {
		context.BindingIPv4 = sbi.BindingIPv4
		if context.BindingIPv4 == "" {
			logger.UtilLog.Warnw("Server IPv4 address unreadable: using 0.0.0.0")
			context.BindingIPv4 = "0.0.0.0"
		}
	}
}
