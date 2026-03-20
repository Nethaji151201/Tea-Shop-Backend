package main

import (
	"fmt"
	"log"
	"net/http"

	"tea-shop-backend/db"
	"tea-shop-backend/routes"
)

func main() {
	// logDir := "./log"

	// // Create directory if not exists
	// err := os.MkdirAll(logDir, os.ModePerm)
	// if err != nil {
	// 	fmt.Println("Error creating log directory:", err)
	// 	return
	// }

	// file, err := os.OpenFile(logDir+"/log"+time.Now().Format("02012006.15.04.05.000000000")+".log",
	// 	os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)

	// if err != nil {
	// 	fmt.Println("Error open file ", err.Error())
	// }
	// defer file.Close()
	// log.SetOutput(file)
	// Initialize Database Connection
	if err := db.InitDB(); err != nil {
		fmt.Println("Failed to initialize database: %v", err)
	}
	defer db.CloseDB()

	// Setup Routes
	routes.SetupRoutes()

	// Start Server
	port := "8080"
	log.Printf("Starting server on port %s...", port)
	fmt.Println("Server started on port ", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
