package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"tea-shop-backend/apps/utils"
	"tea-shop-backend/models"
	"tea-shop-backend/services"
)

type RoleController struct {
	Service *services.RolesRepository
}

func NewRoleController() *RoleController {
	return &RoleController{
		Service: services.NewRolesRepository(),
	}
}

func (c *RoleController) Handler(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "RoleHandler (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var lErr error
	var lRespRec models.ApiResponse
	lRespRec.Status = "S"

	switch r.Method {
	case http.MethodGet:
		{
			lRoles, lErrGet := c.Service.GetAllRoles()
			if lErrGet != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "RoleHandler - 001 " + lErrGet.Error()
				log.Log(utils.ERROR, "RoleHandler - 001 "+lErrGet.Error())
				goto marshal
			}
			lRespRec.Data = lRoles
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
	log.Log(utils.INFO, "RoleHandler (-)")
}
