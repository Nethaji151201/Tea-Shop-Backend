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

type ProductController struct {
	Service *services.ProductService
}

func NewProductController() *ProductController {
	return &ProductController{
		Service: services.NewProductService(),
	}
}

func (c *ProductController) Handler(w http.ResponseWriter, r *http.Request) {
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

	path := strings.TrimPrefix(r.URL.Path, "/products")
	path = strings.TrimPrefix(path, "/")
	
	switch r.Method {
	case http.MethodGet:
		products, err := c.Service.GetAllProducts()
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"Status": "S", "Data": products})
	
	case http.MethodPost:
		var p models.Product
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": "Invalid input"})
			return
		}
		if err := c.Service.CreateProduct(&p); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"Status": "S", "Data": "Product created"})
	
	case http.MethodPut:
		id, err := strconv.Atoi(path)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": "Invalid ID"})
			return
		}
		var p models.Product
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": "Invalid input"})
			return
		}
		if err := c.Service.UpdateProduct(id, &p); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"Status": "S", "Data": "Product updated"})

	case http.MethodDelete:
		id, err := strconv.Atoi(path)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": "Invalid ID"})
			return
		}
		if err := c.Service.DeleteProduct(id); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"Status": "E", "ErrMsg": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"Status": "S", "Data": "Product deleted"})
	
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
