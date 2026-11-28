// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0
//

package producer

import (
	"context"
	"net/http"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/utils"
	"github.com/TOSSI-Foundation/Tossi-libs/util/httpwrapper"
	"github.com/TOSSI-Foundation/tossi-udm/logger"
)

func HandleUpdateRequest(request *httpwrapper.Request) *httpwrapper.Response {
	logger.PpLog.Infow("Parameter provisioning update received")
	updateRequest := request.Body.([]models.PatchItem)
	gpsi := request.Params["gpsi"]
	problemDetails := UpdateProcedure(updateRequest, gpsi)
	if problemDetails != nil {
		return httpwrapper.NewResponse(int(problemDetails.GetStatus()), nil, problemDetails)
	} else {
		return httpwrapper.NewResponse(http.StatusNoContent, nil, nil)
	}
}

func UpdateProcedure(updateRequest []models.PatchItem, gpsi string) (problemDetails *models.ProblemDetails) {
	clientAPI, err := createUDMClientToUDR(gpsi)
	if err != nil {
		return utils.ProblemDetailsSystemFailure(err.Error())
	}
	apiModifyPpDataRequest := clientAPI.ProvisionedParameterDataDocumentAPI.ModifyPpData(context.Background(), gpsi)
	apiModifyPpDataRequest = apiModifyPpDataRequest.PatchItem(updateRequest)
	_, res, err := clientAPI.ProvisionedParameterDataDocumentAPI.ModifyPpDataExecute(apiModifyPpDataRequest)
	if err != nil {
		problemDetails = utils.ProblemDetailsFromOpenAPIError(res, err)
		if res != nil {
			defer func() {
				if rspCloseErr := res.Body.Close(); rspCloseErr != nil {
					logger.PpLog.Errorw("ModifyPpData response body cannot close", "error", rspCloseErr)
				}
			}()
		}
		return problemDetails
	}
	if res != nil {
		defer func() {
			if rspCloseErr := res.Body.Close(); rspCloseErr != nil {
				logger.PpLog.Errorw("ModifyPpData response body cannot close", "error", rspCloseErr)
			}
		}()
	}
	return nil
}
