package brokers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"tea-shop-backend/apps/utils"
	"tea-shop-backend/db"
	"tea-shop-backend/models"
)

// GetBrokersHandler handles the GET /brokers request
func GetBrokersHandler(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "GetBrokersHandler (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "GET,OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	var lErr error
	var lRespRec models.BrokerResponseStruct

	switch r.Method {
	case http.MethodGet:
		{
			lRespRec.Status = "S"

			lRespRec.Brokers, lErr = BrokersList(log, lRespRec)
			if lErr != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "GetBrokersHandler-001 " + lErr.Error()
				log.Log(utils.ERROR, "GetBrokersHandler-001 ", lErr.Error())
				goto marshal
			}
		}
	default:
		{
			lRespRec.Status = "E"
			lRespRec.ErrMsg = "Invalid Method"
		}
	}
marshal:
	lData, lErr := json.Marshal(lRespRec)
	if lErr != nil {
		fmt.Fprintf(w, "Error taking data: "+lErr.Error())
	} else {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, string(lData))
	}
	log.Log(utils.INFO, "GetBrokersHandler (-)")
}

func BrokersList(log *utils.Logger, lRespRec models.BrokerResponseStruct) ([]models.Broker, error) {
	log.Log(utils.INFO, "BrokersList (+)")

	var results []models.Broker

	lErr := db.GDB.Find(&results).Error
	if lErr != nil {
		log.Log(utils.ERROR, "BrokersList - 001", lErr.Error())
		return results, fmt.Errorf("failed to get brokers: %w", lErr)
	}

	log.Log(utils.INFO, "BrokersList (-)")
	return results, nil
}
