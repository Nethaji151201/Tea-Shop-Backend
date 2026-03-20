package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"tea-shop-backend/apps/utils"
	"tea-shop-backend/models"
	"tea-shop-backend/services"
)

type OrderController struct {
	Service *services.OrderService
}

func NewOrderController() *OrderController {
	return &OrderController{
		Service: services.NewOrderService(),
	}
}

func (c *OrderController) Handler(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "OrderHandler (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var lErr error
	var lRespRec models.ApiResponse
	lRespRec.Status = "S"

	lBrokerID, lErr := utils.GetBrokerID(r)
	if lErr != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "UserHandler - 001 " + lErr.Error()
		log.Log(utils.ERROR, "UserHandler - 001 "+lErr.Error())
		goto marshal
	}

	switch r.Method {
	case http.MethodGet:
		{
			lOrders, lErrGet := c.Service.GetAllOrders()
			if lErrGet != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "OrderHandler - 001 " + lErrGet.Error()
				log.Log(utils.ERROR, "OrderHandler - 001 "+lErrGet.Error())
				goto marshal
			}
			lRespRec.Data = lOrders
		}

	case http.MethodPost:
		{
			var lReq services.OrderCreateRequest
			if lErrDec := json.NewDecoder(r.Body).Decode(&lReq); lErrDec != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "OrderHandler - 002 Invalid input"
				log.Log(utils.ERROR, "OrderHandler - 002 Invalid input")
				goto marshal
			}
			lReq.Order.BrokerID = lBrokerID
			lReq.Order.Order_Date = time.Now().Format("2006-01-02 15:04:05")
			if lErrCrt := c.Service.CreateOrder(lReq); lErrCrt != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "OrderHandler - 003 " + lErrCrt.Error()
				log.Log(utils.ERROR, "OrderHandler - 003 "+lErrCrt.Error())
				goto marshal
			}
			lRespRec.Data = "Order created"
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
		fmt.Fprintf(w, "Error taking data"+lErr.Error())
	} else {
		fmt.Fprintf(w, string(lData))
	}
	log.Log(utils.INFO, "OrderHandler (-)")
}
