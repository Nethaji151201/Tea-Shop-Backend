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
	log.Log(utils.INFO, "ProductHandler (+)")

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

	lPath := strings.TrimPrefix(r.URL.Path, "/products")
	lPath = strings.TrimPrefix(lPath, "/")

	lBrokerID, lErr := utils.GetBrokerID(r)
	if lErr != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "ProductHandler - 001 " + lErr.Error()
		log.Log(utils.ERROR, "ProductHandler - 001 "+lErr.Error())
		goto marshal
	}

	switch r.Method {
	case http.MethodGet:
		{
			lProducts, lErrGet := c.Service.GetAllProducts()
			if lErrGet != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "ProductHandler - 002 " + lErrGet.Error()
				log.Log(utils.ERROR, "ProductHandler - 002 "+lErrGet.Error())
				goto marshal
			}
			lRespRec.Data = lProducts
		}

	case http.MethodPost:
		{
			var lProducts []models.Product
			if lErrDec := json.NewDecoder(r.Body).Decode(&lProducts); lErrDec != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "ProductHandler - 003 Invalid input"
				log.Log(utils.ERROR, "ProductHandler - 003 Invalid input")
				goto marshal
			}
			for i := range lProducts {
				lProducts[i].BrokerID = lBrokerID
			}
			if lErrCrt := c.Service.CreateProducts(lProducts); lErrCrt != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "ProductHandler - 004 " + lErrCrt.Error()
				log.Log(utils.ERROR, "ProductHandler - 004 "+lErrCrt.Error())
				goto marshal
			}
			lRespRec.Data = "Products created"
		}

	case http.MethodPut:
		{
			lID, lErrAtoi := strconv.Atoi(lPath)
			if lErrAtoi != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "ProductHandler - 005 Invalid ID"
				log.Log(utils.ERROR, "ProductHandler - 005 Invalid ID")
				goto marshal
			}
			var lProduct models.Product
			if lErrDec := json.NewDecoder(r.Body).Decode(&lProduct); lErrDec != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "ProductHandler - 006 Invalid input"
				log.Log(utils.ERROR, "ProductHandler - 006 Invalid input")
				goto marshal
			}
			if lErrUpd := c.Service.UpdateProduct(lID, &lProduct); lErrUpd != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "ProductHandler - 007 " + lErrUpd.Error()
				log.Log(utils.ERROR, "ProductHandler - 007 "+lErrUpd.Error())
				goto marshal
			}
			lRespRec.Data = "Product updated"
		}

	case http.MethodDelete:
		{
			lID, lErrAtoi := strconv.Atoi(lPath)
			if lErrAtoi != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "ProductHandler - 008 Invalid ID"
				log.Log(utils.ERROR, "ProductHandler - 008 Invalid ID")
				goto marshal
			}
			if lErrDel := c.Service.DeleteProduct(lID); lErrDel != nil {
				lRespRec.Status = "E"
				lRespRec.ErrMsg = "ProductHandler - 009 " + lErrDel.Error()
				log.Log(utils.ERROR, "ProductHandler - 009 "+lErrDel.Error())
				goto marshal
			}
			lRespRec.Data = "Product deleted"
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
	log.Log(utils.INFO, "ProductHandler (-)")
}
