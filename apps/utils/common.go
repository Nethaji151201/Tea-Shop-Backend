package utils

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"tea-shop-backend/db"
	"tea-shop-backend/models"
)

// GetBrokerID extracts the domain from the request and finds the corresponding Broker ID
func GetBrokerID(r *http.Request) (int, error) {
	host := r.Host
	if strings.Contains(host, ":") {
		host = strings.Split(host, ":")[0]
	}

	// Also fallback to Origin header if present
	origin := r.Header.Get("Origin")
	if origin != "" {
		origin = strings.TrimPrefix(origin, "http://")
		origin = strings.TrimPrefix(origin, "https://")
		fmt.Println("origin", origin)
		if strings.Contains(origin, ":") {
			origin = strings.Split(origin, ":")[0]
		}
		host = origin
	}

	var broker models.BrokerMaster
	result := db.GDB.Where("domain = ?", host).Find(&broker)
	if result.Error != nil {
		return 0, errors.New("broker not found for domain")
	}

	return broker.ID, nil
}
