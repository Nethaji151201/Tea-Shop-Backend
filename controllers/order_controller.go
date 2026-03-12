package controllers

import (
	"encoding/json"
	"net/http"

	"tea-shop-backend/apps/utils"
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
	
	// Setup CORS
	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	
	switch r.Method {
	case http.MethodGet:
		orders, err := c.Service.GetAllOrders()
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"Status": "S", "Data": orders})
	
	case http.MethodPost:
		var req services.OrderCreateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": "Invalid input"})
			return
		}
		if err := c.Service.CreateOrder(req); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"Status": "S", "Data": "Order created"})
	
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
