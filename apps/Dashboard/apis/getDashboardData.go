package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"

	"tea-shop-backend/apps/utils"
	"tea-shop-backend/db"
	"tea-shop-backend/models"
	"tea-shop-backend/services"
)

type DashboardDataStruct struct {
	TotalSales    float64 `json:"totalSales"`
	TotalOrders   int     `json:"totalOrders"`
	TotalProducts int     `json:"totalProducts"`
	TotalUsers    int     `json:"totalUsers"`
}

func GetDashboardData(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "GetDashboardData (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var lErr error
	var lRespRec models.ApiResponse
	var lReqRec services.OrderCreateRequest // Pre-declared lReq
	var lDashboardData DashboardDataStruct
	var lErrGet error
	lRespRec.Status = "S"

	lBrokerID, lErr := utils.GetBrokerID(r)
	if lErr != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "UserHandler - 001 " + lErr.Error()
		log.Log(utils.ERROR, "UserHandler - 001 "+lErr.Error())
		goto marshal
	}

	if lErrDec := json.NewDecoder(r.Body).Decode(&lReqRec); lErrDec != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "OrderHandler - 002 Invalid input"
		log.Log(utils.ERROR, "OrderHandler - 002 Invalid input")
		goto marshal
	}

	lDashboardData, lErrGet = getDashboardData(lBrokerID, lReqRec)
	if lErrGet != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "OrderHandler - 001 " + lErrGet.Error()
		log.Log(utils.ERROR, "OrderHandler - 001 "+lErrGet.Error())
		goto marshal
	}

	lRespRec.Data = lDashboardData

marshal:
	lData, lErr := json.Marshal(lRespRec)
	if lErr != nil {
		fmt.Fprintf(w, "Error taking data"+lErr.Error())
	} else {
		fmt.Fprintf(w, string(lData))
	}
	log.Log(utils.INFO, "OrderHandler (-)")
}

func getDashboardData(pBrokerID int, lReqRec services.OrderCreateRequest) (DashboardDataStruct, error) {
	var lDashboardData DashboardDataStruct
	lOrdersCount, lTotalAmount, lErr := getTotalOrdersCount(pBrokerID, lReqRec)
	if lErr != nil {
		return lDashboardData, lErr
	}
	lDashboardData.TotalOrders = lOrdersCount
	lDashboardData.TotalSales = lTotalAmount
	lDashboardData.TotalUsers, lErr = getTotalUsersCount(pBrokerID)
	if lErr != nil {
		return lDashboardData, lErr
	}
	lDashboardData.TotalProducts, lErr = getTotalItemsCount(pBrokerID)
	if lErr != nil {
		return lDashboardData, lErr
	}
	return lDashboardData, nil
}

type orderStats struct {
	OrderCount  int     `gorm:"column:order_count"`
	TotalAmount float64 `gorm:"column:total_amount"`
}

func getTotalOrdersCount(pBrokerID int, lReqRec services.OrderCreateRequest) (int, float64, error) {
	var lStats orderStats
	lWhere := "broker_id = ?"
	if lReqRec.FromDate != "" || lReqRec.ToDate != "" {
		lWhere += ` and date(order_date) between '` + lReqRec.FromDate + `' and '` + lReqRec.ToDate + `'`
	}
	lErr := db.GDB.Table(`ts_orders`).
		Select(`count(1) as order_count, COALESCE(sum(total_amount), 0) as total_amount`).
		Where(lWhere, pBrokerID).
		Scan(&lStats).Error
	return lStats.OrderCount, lStats.TotalAmount, lErr
}

func getTotalUsersCount(pBrokerID int) (int, error) {
	var lUsersCount int
	lWhere := "broker_id = ? and status = 'Y'"
	lErr := db.GDB.Table(`ts_users`).
		Select(`count(1)`).
		Where(lWhere, pBrokerID).
		Scan(&lUsersCount).Error
	return lUsersCount, lErr
}

func getTotalItemsCount(pBrokerID int) (int, error) {
	var lItemsCount int
	lWhere := "broker_id = ?"
	lErr := db.GDB.Table(`ts_products`).
		Select(`count(1)`).
		Where(lWhere, pBrokerID).
		Scan(&lItemsCount).Error
	return lItemsCount, lErr
}
