// Copyright 2019 free5GC.org
// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
//
// SPDX-License-Identifier: Apache-2.0
//

package producer

import (
	tossilog "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"net/http"
	"strings"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	nrfCache "github.com/TOSSI-Foundation/Tossi-libs/openapi/nrfcache"
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/utils"
	"github.com/TOSSI-Foundation/Tossi-libs/util/httpwrapper"
	"github.com/TOSSI-Foundation/tossi-udm/consumer"
	udmContext "github.com/TOSSI-Foundation/tossi-udm/context"
	"github.com/TOSSI-Foundation/tossi-udm/logger"
	"github.com/TOSSI-Foundation/tossi-udm/producer/callback"
)

var (
	NRFCacheRemoveNfProfileFromNrfCache = nrfCache.RemoveNfProfileFromNrfCache
	SendRemoveSubscription              = consumer.SendRemoveSubscription
)

// HandleDataChangeNotificationToNFRequest ... Send Data Change Notification
func HandleDataChangeNotificationToNFRequest(request *httpwrapper.Request) *httpwrapper.Response {
	logger.CallbackLog.Infow("Data change notification received")
	dataChangeNotify := request.Body.(models.DataChangeNotify)
	supi := request.Params["supi"]
	problemDetails := callback.DataChangeNotificationProcedure(dataChangeNotify.NotifyItems, supi)
	if problemDetails != nil {
		return httpwrapper.NewResponse(int(problemDetails.GetStatus()), nil, problemDetails)
	} else {
		return httpwrapper.NewResponse(http.StatusNoContent, nil, nil)
	}
}

// HandleNfSubscriptionStatusNotify gets the notification data from NRF
// and perform some actions according to the notification types.
func HandleNfSubscriptionStatusNotify(request *httpwrapper.Request) *httpwrapper.Response {
	logger.ProducerLog.Debugw("Handle NF Status Notify")

	notificationData := request.Body.(models.NotificationData)

	problemDetails := NfSubscriptionStatusNotifyProcedure(notificationData)
	if problemDetails != nil {
		return httpwrapper.NewResponse(int(problemDetails.GetStatus()), nil, problemDetails)
	} else {
		return httpwrapper.NewResponse(http.StatusNoContent, nil, nil)
	}
}

// NfSubscriptionStatusNotifyProcedure is handler method of notification procedure.
// According to event type retrieved in the notification data, it performs some actions.
// For example, if event type is deregistered, it deletes cached NF profile and performs an NF discovery.
func NfSubscriptionStatusNotifyProcedure(notificationData models.NotificationData) *models.ProblemDetails {
	logger.ProducerLog.Debugw("NfSubscriptionStatusNotify", "nf_subscription_status_notify", tossilog.Lazy(notificationData))

	if notificationData.GetEvent() == "" || notificationData.GetNfInstanceUri() == "" {
		return utils.ProblemDetailsMandatoryIeMissing("Missing IE [Event]/[NfInstanceUri] in NotificationData") // Defined in TS 29.510 6.1.6.2.17
	}
	nfInstanceURI := notificationData.GetNfInstanceUri()
	nfInstanceId := nfInstanceURI[strings.LastIndex(nfInstanceURI, "/")+1:]

	logger.ProducerLog.Infow("NF status notification from the NRF", "event", notificationData.GetEvent())
	// If nrf caching is enabled, go ahead and delete the entry from the cache.
	// This will force the UDM to do nf discovery and get the updated nf profile from the NRF.
	if notificationData.GetEvent() == models.NOTIFICATIONEVENTTYPE_NF_DEREGISTERED {
		if udmContext.UDM_Self().EnableNrfCaching {
			ok := NRFCacheRemoveNfProfileFromNrfCache(nfInstanceId)
			logger.ProducerLog.Debugw("Nfinstance deleted from cache", "nf_instance", tossilog.Lazy(nfInstanceId), "ok", tossilog.Lazy(ok))
		}
		if subscriptionId, ok := udmContext.UDM_Self().NfStatusSubscriptions.Load(nfInstanceId); ok {
			logger.ConsumerLog.Debugw("SubscriptionId is", "nf_instance", tossilog.Lazy(nfInstanceId), "string", tossilog.Lazy(subscriptionId.(string)))
			problemDetails, err := SendRemoveSubscription(subscriptionId.(string))
			if problemDetails != nil {
				logger.ConsumerLog.Errorw("Remove NF Subscription Failed Problem", "problem_details", tossilog.Text(problemDetails))
			} else if err != nil {
				logger.ConsumerLog.Errorw("Remove NF Subscription failed", "error", err)
			} else {
				logger.ConsumerLog.Infow("NF status subscription removed at the NRF")
				udmContext.UDM_Self().NfStatusSubscriptions.Delete(nfInstanceId)
			}
		} else {
			logger.ProducerLog.Infow("NF instance not known here", "nf_instance", nfInstanceId)
		}
	}

	return nil
}
