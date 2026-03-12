package controllers

import (
	"encoding/json"
	"net/http"

	"tea-shop-backend/apps/utils"
	"tea-shop-backend/models"
	"tea-shop-backend/services"
)

type AuthController struct {
	Service *services.AuthService
}

func NewAuthController() *AuthController {
	return &AuthController{
		Service: services.NewAuthService(),
	}
}

// LoginHandler handles POST /login
func (c *AuthController) LoginHandler(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "LoginHandler (+)")

	// CORS Headers
	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "POST,OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, `{"status": "E", "ErrMsg": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req models.LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Log(utils.ERROR, "LoginHandler - failed to decode request body: ", err)
		http.Error(w, `{"status": "E", "ErrMsg": "Invalid request body"}`, http.StatusBadRequest)
		return
	}

	res, err := c.Service.Login(req)
	
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		log.Log(utils.ERROR, "LoginHandler - login failed: ", err)
		// Custom format from earlier
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "E",
			"ErrMsg": err.Error(),
		})
		return
	}

	// Success Response
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "S",
		"data":   res,
	})

	log.Log(utils.INFO, "LoginHandler (-)")
}
