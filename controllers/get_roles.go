package controllers

import (
	"encoding/json"
	"net/http"
	"strings"

	"tea-shop-backend/apps/utils"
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
	path := strings.TrimPrefix(r.URL.Path, "/roles")
	path = strings.TrimPrefix(path, "/")
	
	switch r.Method {
	case http.MethodGet:
		roles, err := c.Service.GetAllRoles()
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"status": "E", "errMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "S", "data": roles})
	
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
