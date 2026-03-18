package controllers

import (
	"encoding/json"
	"fmt"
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
	log.Log(utils.INFO, "UserHandler (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var lErr error
	var lRespRec models.ApiResponse
	lRespRec.Status = "S"

	lPath := strings.TrimPrefix(r.URL.Path, "/users")
	lPath = strings.TrimPrefix(lPath, "/")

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
			lUsers, lErrGet := c.Service.GetAllUsers(lBrokerID)
			if lErrGet != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "UserHandler - 002 " + lErrGet.Error()
				log.Log(utils.ERROR, "UserHandler - 002 "+lErrGet.Error())
				goto marshal
			}
			lRespRec.Data = lUsers
		}

	case http.MethodPost:
		{
			var lUser models.User
			if lErrDec := json.NewDecoder(r.Body).Decode(&lUser); lErrDec != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "UserHandler - 003 Invalid input"
				log.Log(utils.ERROR, "UserHandler - 003 Invalid input")
				goto marshal
			}
			lUser.BrokerID = lBrokerID
			if lErrCrt := c.Service.CreateUser(&lUser); lErrCrt != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "UserHandler - 004 " + lErrCrt.Error()
				log.Log(utils.ERROR, "UserHandler - 004 "+lErrCrt.Error())
				goto marshal
			}
			lRespRec.Data = "User created"
		}

	case http.MethodPut:
		{
			lID, lErrAtoi := strconv.Atoi(lPath)
			if lErrAtoi != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "UserHandler - 005 Invalid ID"
				log.Log(utils.ERROR, "UserHandler - 005 Invalid ID")
				goto marshal
			}
			var lUser models.User
			if lErrDec := json.NewDecoder(r.Body).Decode(&lUser); lErrDec != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "UserHandler - 006 Invalid input"
				log.Log(utils.ERROR, "UserHandler - 006 Invalid input")
				goto marshal
			}
			if lErrUpd := c.Service.UpdateUser(lID, &lUser); lErrUpd != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "UserHandler - 007 " + lErrUpd.Error()
				log.Log(utils.ERROR, "UserHandler - 007 "+lErrUpd.Error())
				goto marshal
			}
			lRespRec.Data = "User updated"
		}

	case http.MethodDelete:
		{
			lID, lErrAtoi := strconv.Atoi(lPath)
			if lErrAtoi != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "UserHandler - 008 Invalid ID"
				log.Log(utils.ERROR, "UserHandler - 008 Invalid ID")
				goto marshal
			}
			if lErrDel := c.Service.UpdateUserStatus(lID); lErrDel != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "UserHandler - 009 " + lErrDel.Error()
				log.Log(utils.ERROR, "UserHandler - 009 "+lErrDel.Error())
				goto marshal
			}
			lRespRec.Data = "User deleted"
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
	log.Log(utils.INFO, "UserHandler (-)")
}
