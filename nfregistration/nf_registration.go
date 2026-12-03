// SPDX-FileCopyrightText: 2025 Canonical Ltd
// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
//
// SPDX-License-Identifier: Apache-2.0
//

package nfregistration

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	tossilog "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"github.com/TOSSI-Foundation/tossi-udm/consumer"
	"github.com/TOSSI-Foundation/tossi-udm/logger"
)

var (
	keepAliveTimer      *time.Timer
	keepAliveTimerMutex sync.Mutex
	registerCtxMutex    sync.Mutex
	afterFunc           = time.AfterFunc
)

const (
	defaultHeartbeatTimer int32 = 60
	retryTime                   = 10 * time.Second
)

// StartNfRegistrationService starts the registration service. If the new config is empty, the NF
// deregisters from the NRF. Else, it registers to the NRF. It cancels registerCancel to ensure
// that only one registration process runs at the time.
func StartNfRegistrationService(ctx context.Context, plmnConfigChan <-chan []models.PlmnId) {
	var registerCancel context.CancelFunc
	var registerCtx context.Context
	logger.NrfRegistrationLog.Infow("NRF registration service started")
	for {
		select {
		case <-ctx.Done():
			if registerCancel != nil {
				registerCancel()
			}
			logger.NrfRegistrationLog.Infow("NRF registration service stopping")
			return
		case newPlmnConfig := <-plmnConfigChan:
			// Cancel current sync if running
			if registerCancel != nil {
				logger.NrfRegistrationLog.Infow("NRF registration cancelled")
				registerCancel()
			}

			if len(newPlmnConfig) == 0 {
				logger.NrfRegistrationLog.Debugw("PLMN config is empty. UDM will deregister")
				DeregisterNF()
				continue
			}
			logger.NrfRegistrationLog.Debugw("PLMN config is not empty. UDM will update registration")
			registerCtx, registerCancel = context.WithCancel(context.Background())
			// Create new cancellable context for this registration
			go registerNF(registerCtx, newPlmnConfig)
		}
	}
}

// registerNF sends a RegisterNFInstance. If it fails, it keeps retrying, until the context is cancelled by StartNfRegistrationService
var registerNF = func(registerCtx context.Context, newPlmnConfig []models.PlmnId) {
	registerCtxMutex.Lock()
	defer registerCtxMutex.Unlock()
	interval := 0 * time.Millisecond
	for {
		select {
		case <-registerCtx.Done():
			logger.NrfRegistrationLog.Infow("NRF registration no longer needed: it was cancelled")
			return
		case <-time.After(interval):
			nfProfile, _, err := consumer.SendRegisterNFInstance(newPlmnConfig)
			if err != nil {
				logger.NrfRegistrationLog.Errorw("Registration with the NRF failed, retrying", "error", err.Error())
				interval = retryTime
				continue
			}
			logger.NrfRegistrationLog.Infow("Registered with the NRF", "heartbeat_s", nfProfile.GetHeartBeatTimer())
			tossilog.LogReady(logger.AppLog, "UDM", "heartbeat_s", nfProfile.GetHeartBeatTimer())
			heartbeatTimer := defaultHeartbeatTimer
			if nfProfile != nil {
				heartbeatTimer = nfProfile.GetHeartBeatTimer()
			}
			startKeepAliveTimer(heartbeatTimer, newPlmnConfig)
			return
		}
	}
}

// heartbeatNF is the callback function, this is called when keepalivetimer elapsed.
// It sends a Update NF instance to the NRF. If it fails, it tries to register again.
// keepAliveTimer is restarted at the end.
func heartbeatNF(plmnConfig []models.PlmnId) {
	keepAliveTimerMutex.Lock()
	if keepAliveTimer == nil {
		keepAliveTimerMutex.Unlock()
		logger.NrfRegistrationLog.Infow("NRF heartbeat stopped")
		return
	}
	keepAliveTimerMutex.Unlock()

	registeredPatchItem := models.NewPatchItem(models.PATCHOPERATION_REPLACE, "/nfStatus")
	registeredPatchItem.SetValue(models.NFSTATUS_REGISTERED)
	patchItem := []models.PatchItem{*registeredPatchItem}
	patchItem = append(patchItem, loadPatch()...)
	nfProfile, problemDetails, err := consumer.SendUpdateNFInstance(patchItem)

	if shouldRegister(problemDetails, err) {
		logger.NrfRegistrationLog.Debugw("NF heartbeat failed. Trying to register again")
		nfProfile, _, err = consumer.SendRegisterNFInstance(plmnConfig)
		if err != nil {
			logger.NrfRegistrationLog.Errorw("Registration with the NRF failed", "error", err.Error())
		} else {
			logger.NrfRegistrationLog.Infow("Registered with the NRF", "heartbeat_s", nfProfile.GetHeartBeatTimer())
		}
	} else {
		logger.NrfRegistrationLog.Debugw("UDM update NF instance (heartbeat) succeeded")
	}
	heartbeatTimer := defaultHeartbeatTimer
	if nfProfile != nil {
		heartbeatTimer = nfProfile.GetHeartBeatTimer()
	}
	startKeepAliveTimer(heartbeatTimer, plmnConfig)
}

func shouldRegister(problemDetails *models.ProblemDetails, err error) bool {
	if problemDetails != nil {
		logger.NrfRegistrationLog.Warnw("The NRF refused a heartbeat", "problem", fmt.Sprintf("%+v", problemDetails))
		return true
	}
	if err != nil {
		logger.NrfRegistrationLog.Warnw("Heartbeat to the NRF failed", "error", err.Error())
		return true
	}
	return false
}

var DeregisterNF = func() {
	keepAliveTimerMutex.Lock()
	stopKeepAliveTimer()
	keepAliveTimerMutex.Unlock()
	err := consumer.SendDeregisterNFInstance()
	if err != nil {
		logger.NrfRegistrationLog.Warnw("Deregistration from the NRF failed", "error", err.Error())
		return
	}
	logger.NrfRegistrationLog.Infow("Deregistered from the NRF")
}

func startKeepAliveTimer(profileHeartbeatTimer int32, plmnConfig []models.PlmnId) {
	keepAliveTimerMutex.Lock()
	defer keepAliveTimerMutex.Unlock()
	stopKeepAliveTimer()
	heartbeatTimer := defaultHeartbeatTimer
	if profileHeartbeatTimer > 0 {
		heartbeatTimer = profileHeartbeatTimer
	}
	heartbeatFunction := func() { heartbeatNF(plmnConfig) }
	// AfterFunc starts timer and waits for keepAliveTimer to elapse and then calls heartbeatNF function
	keepAliveTimer = afterFunc(time.Duration(heartbeatTimer)*time.Second, heartbeatFunction)
	logger.NrfRegistrationLog.Debugw("Started heartbeat timer sec", "heartbeat_timer", heartbeatTimer)
}

func stopKeepAliveTimer() {
	if keepAliveTimer != nil {
		keepAliveTimer.Stop()
		keepAliveTimer = nil
		logger.NrfRegistrationLog.Debugw("Stopped heartbeat timer")
	}
}
