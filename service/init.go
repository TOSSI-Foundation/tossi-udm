// SPDX-License-Identifier: Apache-2.0
// Copyright 2019 free5GC.org
// Copyright 2021 Open Networking Foundation <info@opennetworking.org>
// SPDX-FileCopyrightText: 2024 Canonical Ltd.
// Copyright 2022 Intel Corporation
// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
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
	"time"

	openapiLogger "github.com/TOSSI-Foundation/Tossi-libs/openapi/logger"
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	nrfCache "github.com/TOSSI-Foundation/Tossi-libs/openapi/nrfcache"
	"github.com/TOSSI-Foundation/Tossi-libs/util/http2_util"
	utilLogger "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"github.com/TOSSI-Foundation/tossi-udm/consumer"
	udmContext "github.com/TOSSI-Foundation/tossi-udm/context"
	"github.com/TOSSI-Foundation/tossi-udm/eventexposure"
	"github.com/TOSSI-Foundation/tossi-udm/factory"
	"github.com/TOSSI-Foundation/tossi-udm/httpcallback"
	"github.com/TOSSI-Foundation/tossi-udm/logger"
	"github.com/TOSSI-Foundation/tossi-udm/metrics"
	"github.com/TOSSI-Foundation/tossi-udm/nfregistration"
	"github.com/TOSSI-Foundation/tossi-udm/parameterprovision"
	"github.com/TOSSI-Foundation/tossi-udm/polling"
	"github.com/TOSSI-Foundation/tossi-udm/subscribecallback"
	"github.com/TOSSI-Foundation/tossi-udm/subscriberdatamanagement"
	"github.com/TOSSI-Foundation/tossi-udm/ueauthentication"
	"github.com/TOSSI-Foundation/tossi-udm/uecontextmanagement"
	"github.com/TOSSI-Foundation/tossi-udm/util"
	"github.com/urfave/cli/v3"
)

type UDM struct{}

type (
	// Config information.
	Config struct {
		cfg string
	}
)

var config Config

var udmCLi = []cli.Flag{
	&cli.StringFlag{
		Name:     "cfg",
		Usage:    "udm config file",
		Required: true,
	},
}

func (udm *UDM) GetCliCmd() (flags []cli.Flag) {
	return udmCLi
}

func (udm *UDM) Initialize(c *cli.Command) error {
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

	factory.UdmConfig.CfgLocation = absPath

	udm.setLogLevel()

	if err := factory.CheckConfigVersion(); err != nil {
		return err
	}
	return nil
}

func (udm *UDM) setLogLevel() {
	cfgLogger := factory.UdmConfig.Logger
	if cfgLogger == nil {
		logger.InitLog.Warnw("No log level in the configuration: using the default")
		return
	}

	utilLogger.ApplyLogSetting("UDM", cfgLogger.UDM, logger.InitLog, logger.SetLogLevel)
	utilLogger.ApplyLogSetting("OpenApi", cfgLogger.OpenApi, openapiLogger.OpenapiLog, openapiLogger.SetLogLevel)
	utilLogger.ApplyLogSetting("Util", cfgLogger.Util, utilLogger.UtilLog, utilLogger.SetLogLevel)
}

func (udm *UDM) Start() {
	config := factory.UdmConfig
	configuration := config.Configuration
	sbi := configuration.Sbi
	serviceName := configuration.ServiceList

	logger.InitLog.Infow("UDM Config Info Description", "version", config.Info.Version, "description", config.Info.Description)

	logger.InitLog.Infow("Starting the NF services")

	router := utilLogger.NewGinWithZap(logger.GinLog)

	eventexposure.AddService(router)
	httpcallback.AddService(router)
	parameterprovision.AddService(router)
	subscriberdatamanagement.AddService(router)
	ueauthentication.AddService(router)
	uecontextmanagement.AddService(router)
	subscribecallback.AddService(router)

	go metrics.InitMetrics()

	self := udmContext.UDM_Self()
	util.InitUDMContext(self)
	self.InitNFService(serviceName, config.Info.Version)

	addr := fmt.Sprintf("%s:%d", self.BindingIPv4, self.SBIPort)
	if self.EnableNrfCaching {
		logger.InitLog.Infow("NRF discovery cache on")
		nrfCache.InitNrfCaching(self.NrfCacheEvictionInterval*time.Second, consumer.SendNfDiscoveryToNrf)
	}

	plmnConfigChan := make(chan []models.PlmnId, 1)
	ctx, cancelServices := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		polling.StartPollingService(ctx, factory.UdmConfig.Configuration.WebuiUri, plmnConfigChan)
	}()
	if factory.UdmConfig.Configuration.EnableNfLoadReport {
		cpus := nfregistration.EnableLoadReport(factory.UdmConfig.Configuration.NfLoadCpus)
		logger.InitLog.Infow("NF load is reported in the NRF heartbeat, as a percentage of the CPUs", "cpus", cpus)
	}
	go func() {
		defer wg.Done()
		nfregistration.StartNfRegistrationService(ctx, plmnConfigChan)
	}()

	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signalChannel
		udm.Terminate(cancelServices, &wg)
		os.Exit(0)
	}()

	sslLog := filepath.Dir(factory.UdmConfig.CfgLocation) + "/sslkey.log"
	server, err := http2_util.NewServer(addr, sslLog, router)
	if server == nil {
		logger.InitLog.Errorw("Initialize HTTP server failed", "error", err)
		return
	}

	if err != nil {
		logger.InitLog.Warnw("SBI server could not be set up", "error", err)
	}

	serverScheme := factory.UdmConfig.Configuration.Sbi.Scheme
	switch serverScheme {
	case "http":
		err = server.ListenAndServe()
	case "https":
		err = server.ListenAndServeTLS(sbi.Tls.Pem, sbi.Tls.Key)
	default:
		logger.InitLog.Fatalw("HTTP server setup failed: invalid server scheme", "server_scheme", utilLogger.Text(serverScheme))
		return
	}

	if err != nil {
		logger.InitLog.Fatalw("HTTP server setup failed", "error", err)
	}
}

func (udm *UDM) Terminate(cancelServices context.CancelFunc, wg *sync.WaitGroup) {
	logger.InitLog.Infow("TossiCore UDM stopping")
	cancelServices()
	nfregistration.DeregisterNF()
	wg.Wait()
	logger.InitLog.Infow("TossiCore UDM stopped")
}
