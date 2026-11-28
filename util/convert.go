// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0
//

package util

import (
	"encoding/json"
	"fmt"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/TOSSI-Foundation/tossi-udr/logger"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func MapToByte(data map[string]interface{}) []byte {
	ret, err := json.Marshal(data)
	if err != nil {
		logger.UtilLog.Errorw("Map to byte failed", "error", err)
	}
	return ret
}

func MapArrayToByte(data []map[string]interface{}) []byte {
	ret, err := json.Marshal(data)
	if err != nil {
		logger.UtilLog.Errorw("Map array to byte failed", "error", err)
	}
	return ret
}

func PrimitiveAToByte(data []interface{}) []byte {
	ret, err := json.Marshal(data)
	if err != nil {
		logger.UtilLog.Errorw("Primitive a to byte failed", "error", err)
	}
	return ret
}

func ToBsonM(data interface{}) bson.M {
	tmp, err := json.Marshal(data)
	if err != nil {
		logger.UtilLog.Errorw("To bson m failed", "error", err)
	}
	putData := bson.M{}
	err = json.Unmarshal(tmp, &putData)
	if err != nil {
		logger.UtilLog.Errorw("To bson m failed", "error", err)
	}
	return putData
}

func SnssaiModelsToHex(snssai models.Snssai) string {
	sst := fmt.Sprintf("%02x", snssai.Sst)
	return sst + snssai.GetSd()
}
