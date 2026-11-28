// SPDX-License-Identifier: Apache-2.0
// Copyright 2022 Intel Corporation
// Copyright 2019 free5GC.org

package main

import (
	"context"
	"fmt"
	"os"

	tossilog "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	udmContext "github.com/TOSSI-Foundation/tossi-udm/context"
	"github.com/TOSSI-Foundation/tossi-udm/logger"
	"github.com/TOSSI-Foundation/tossi-udm/service"
	"github.com/urfave/cli/v3"
)

var UDM = &service.UDM{}

func main() {
	app := &cli.Command{}
	app.Name = "udm"
	tossilog.LogStart(logger.AppLog, "UDM")
	app.Usage = "Unified Data Management"
	app.UsageText = "udm -cfg <udm_config_file.conf>"
	app.Action = action
	app.Flags = UDM.GetCliCmd()
	if err := app.Run(context.Background(), os.Args); err != nil {
		logger.AppLog.Fatalw("UDM run failed", "error", err)
	}
}

func action(ctx context.Context, c *cli.Command) error {
	if err := UDM.Initialize(c); err != nil {
		logger.CfgLog.Errorw("Action failed", "error", err)
		return fmt.Errorf("failed to initialize")
	}

	tossilog.StartStatus(logger.AppLog, "UDM", udmContext.UDM_Self().StatusNumbers)
	UDM.Start()

	return nil
}
