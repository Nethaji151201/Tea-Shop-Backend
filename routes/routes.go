package routes

import (
	"net/http"

	Dashboard "tea-shop-backend/apps/Dashboard/apis"
	"tea-shop-backend/controllers"
)

// SetupRoutes registers API endpoints with the HTTP router
func SetupRoutes() {
	// Initialize controllers
	authController := controllers.NewAuthController()
	userController := controllers.NewUserController()
	productController := controllers.NewProductController()
	orderController := controllers.NewOrderController()
	roleController := controllers.NewRoleController()

	// Auth routes
	http.HandleFunc("/login", authController.LoginHandler)

	// User Routes
	http.HandleFunc("/users", userController.Handler)
	http.HandleFunc("/users/", userController.Handler)

	// Product Routes
	http.HandleFunc("/products", productController.Handler)
	http.HandleFunc("/products/", productController.Handler)

	// Order Routes
	http.HandleFunc("/orders", orderController.Handler)

	// Roles Routes
	http.HandleFunc("/roles", roleController.Handler)

	// Dashboard Routes
	http.HandleFunc("/dashboard", Dashboard.GetDashboardData)
}
