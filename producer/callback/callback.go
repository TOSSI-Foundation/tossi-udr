// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0
//

package callback

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	udr_context "github.com/TOSSI-Foundation/tossi-udr/context"
	"github.com/TOSSI-Foundation/tossi-udr/logger"
)

const callbackRequestTimeout = 5 * time.Second

func closeCallbackResponseBody(httpResponse *http.Response) {
	if httpResponse != nil && httpResponse.Body != nil {
		if err := httpResponse.Body.Close(); err != nil {
			logger.HttpLog.Errorw("Callback response body close failed", "error", err)
		}
	}
}

func postCallbackJSON(ctx context.Context, callbackURI string, body any) (*http.Response, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, callbackURI, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")

	return http.DefaultClient.Do(request)
}

func SendOnDataChangeNotify(ueId string, notifyItems []models.NotifyItem) {
	udrSelf := udr_context.UDR_Self()

	for _, subscriptionDataSubscription := range udrSelf.SubscriptionDataSubscriptions {
		if ueId == subscriptionDataSubscription.GetUeId() {
			dataChangeNotify := models.NewDataChangeNotify()
			dataChangeNotify.SetUeId(ueId)
			dataChangeNotify.SetNotifyItems(notifyItems)
			dataChangeNotify.SetOriginalCallbackReference([]string{subscriptionDataSubscription.GetOriginalCallbackReference()})
			ctx, cancel := context.WithTimeout(context.Background(), callbackRequestTimeout)
			httpResponse, err := postCallbackJSON(ctx, subscriptionDataSubscription.GetCallbackReference(), dataChangeNotify)
			cancel()
			if err != nil {
				if httpResponse == nil {
					logger.HttpLog.Errorw("Send on data change notify failed", "error", err)
				} else if err.Error() != httpResponse.Status {
					logger.HttpLog.Errorw("Send on data change notify failed", "error", err)
				}
			}
			closeCallbackResponseBody(httpResponse)
		}
	}
}

func SendPolicyDataChangeNotification(policyDataChangeNotification []models.PolicyDataChangeNotification) {
	udrSelf := udr_context.UDR_Self()

	for _, policyDataSubscription := range udrSelf.PolicyDataSubscriptions {
		ctx, cancel := context.WithTimeout(context.Background(), callbackRequestTimeout)
		httpResponse, err := postCallbackJSON(ctx, policyDataSubscription.GetNotificationUri(), policyDataChangeNotification)
		cancel()
		if err != nil {
			if httpResponse == nil {
				logger.HttpLog.Errorw("Send policy data change notification failed", "error", err)
			} else if err.Error() != httpResponse.Status {
				logger.HttpLog.Errorw("Send policy data change notification failed", "error", err)
			}
		}
		closeCallbackResponseBody(httpResponse)
	}
}
