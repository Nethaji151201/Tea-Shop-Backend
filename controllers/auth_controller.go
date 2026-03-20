package controllers

import (
	"encoding/json"
	"fmt"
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

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "POST,OPTIONS")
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
	case http.MethodPost:
		{
			var lReq models.LoginRequest
			if lErrDec := json.NewDecoder(r.Body).Decode(&lReq); lErrDec != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "LoginHandler - 001 Invalid request body"
				log.Log(utils.ERROR, "LoginHandler - 001 Invalid request body")
				goto marshal
			}
			lRes, lErrLogin := c.Service.Login(lReq, lBrokerID)
			if lErrLogin != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "LoginHandler - 002 " + lErrLogin.Error()
				log.Log(utils.ERROR, "LoginHandler - 002 "+lErrLogin.Error())
				goto marshal
			}
			lRespRec.Data = lRes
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
	log.Log(utils.INFO, "LoginHandler (-)")
}
