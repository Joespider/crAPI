package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)


func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]string {
		"status": "healthy",
		"service": "go api",
	})
}

func main() {
	http.HandleFunc("/health",handleHealth)

	var port string = ":8080"
	fmt.Println("curl -X GET http://localhost:8080/health")

	log.Fatal(http.ListenAndServe(port,nil))
}

