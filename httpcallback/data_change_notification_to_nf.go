// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0
//

package httpcallback

import (
	tossilog "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"net/http"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi"
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/utils"
	"github.com/TOSSI-Foundation/Tossi-libs/util/httpwrapper"
	"github.com/gin-gonic/gin"
	"github.com/TOSSI-Foundation/tossi-udm/logger"
	"github.com/TOSSI-Foundation/tossi-udm/producer"
)

const contentTypeJson = "application/json"

func HTTPDataChangeNotificationToNF(c *gin.Context) {
	var dataChangeNotify models.DataChangeNotify
	// step 1: retrieve http request body
	requestBody, err := c.GetRawData()
	if err != nil {
		problemDetail := utils.ProblemDetailsSystemFailure(err.Error())
		logger.CallbackLog.Errorw("Get Request Body failed", "error", err)
		c.JSON(http.StatusInternalServerError, problemDetail)
		return
	}

	// step 2: convert requestBody to openapi models
	err = openapi.Decode(&dataChangeNotify, requestBody, contentTypeJson)
	if err != nil {
		problemDetail := "[Request Body] " + err.Error()
		rsp := utils.ProblemDetailsMalformedRequestSyntax(problemDetail)
		logger.CallbackLog.Errorw("Data change notification to NF failed", "problem_detail", tossilog.Text(problemDetail))
		c.JSON(http.StatusBadRequest, rsp)
		return
	}

	req := httpwrapper.NewRequest(c.Request, dataChangeNotify)
	req.Params["supi"] = c.Params.ByName("supi")

	rsp := producer.HandleDataChangeNotificationToNFRequest(req)
	if rsp.Status == http.StatusNoContent {
		c.Status(rsp.Status)
		return
	}
	responseBody, err := openapi.SetBody(rsp.Body, contentTypeJson)
	if err != nil {
		logger.CallbackLog.Errorw("Data change notification to NF failed", "error", err)
		problemDetails := utils.ProblemDetailsSystemFailure(err.Error())
		c.JSON(http.StatusInternalServerError, problemDetails)
	} else {
		c.Data(rsp.Status, contentTypeJson, responseBody.Bytes())
	}
}
