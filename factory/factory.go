// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0
//

/*
 * UDM Configuration Factory
 */

package factory

import (
	"fmt"
	"net/url"
	"os"

	"github.com/TOSSI-Foundation/tossi-udm/logger"
	"go.yaml.in/yaml/v4"
)

var UdmConfig Config

// defaultWebuiUri is used when no webuiUri is configured.
const defaultWebuiUri = "http://webui:5001"

// TODO: Support configuration update from REST api
func InitConfigFactory(f string) error {
	content, err := os.ReadFile(f)
	if err != nil {
		return err
	}
	UdmConfig = Config{}

	if err = yaml.Unmarshal(content, &UdmConfig); err != nil {
		return err
	}
	if UdmConfig.Configuration.WebuiUri == "" {
		UdmConfig.Configuration.WebuiUri = defaultWebuiUri
		logger.CfgLog.Infow("NMS address not set in the configuration file: using the default", "nms", UdmConfig.Configuration.WebuiUri)
		return nil
	}
	err = validateWebuiUri(UdmConfig.Configuration.WebuiUri)
	return err
}

func CheckConfigVersion() error {
	currentVersion := UdmConfig.GetVersion()

	if currentVersion != UDM_EXPECTED_CONFIG_VERSION {
		return fmt.Errorf("config version is [%s], but expected is [%s]",
			currentVersion, UDM_EXPECTED_CONFIG_VERSION)
	}

	logger.CfgLog.Infow("Configuration file version", "version", currentVersion)

	return nil
}

func validateWebuiUri(uri string) error {
	parsedUrl, err := url.ParseRequestURI(uri)
	if err != nil {
		return err
	}
	if parsedUrl.Scheme != "http" && parsedUrl.Scheme != "https" {
		return fmt.Errorf("unsupported scheme for the NMS address (webuiUri): %s", parsedUrl.Scheme)
	}
	if parsedUrl.Hostname() == "" {
		return fmt.Errorf("the NMS address (webuiUri) has no host")
	}
	return nil
}
