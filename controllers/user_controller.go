package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"tea-shop-backend/apps/utils"
	"tea-shop-backend/models"
	"tea-shop-backend/services"
)

type UserController struct {
	Service *services.UserService
}

func NewUserController() *UserController {
	return &UserController{
		Service: services.NewUserService(),
	}
}

func (c *UserController) Handler(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	
	// Setup CORS
	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// Determine method and ID
	path := strings.TrimPrefix(r.URL.Path, "/users")
	path = strings.TrimPrefix(path, "/")
	
	brokerID, err := utils.GetBrokerID(r)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": err.Error()})
		return
	}

	switch r.Method {
	case http.MethodGet:
		users, err := c.Service.GetAllUsers(brokerID)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "S", "data": users})
	
	case http.MethodPost:
		var u models.User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": "Invalid input"})
			return
		}
		u.BrokerID = brokerID
		if err := c.Service.CreateUser(&u); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "S", "data": "User created"})
	
	case http.MethodPut:
		id, err := strconv.Atoi(path)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": "Invalid ID"})
			return
		}
		var u models.User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": "Invalid input"})
			return
		}
		if err := c.Service.UpdateUser(id, &u); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "S", "data": "User updated"})

	case http.MethodDelete:
		id, err := strconv.Atoi(path)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": "Invalid ID"})
			return
		}
		if err := c.Service.DeleteUser(id); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "S", "data": "User deleted"})
	
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
