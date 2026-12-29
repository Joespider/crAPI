//https://tutorialedge.net/golang/creating-restful-api-with-golang/
//https://go.dev/doc/tutorial/web-service-gin
//https://tutorialedge.net/golang/go-rest-api-guide/
//https://pkg.go.dev/net/http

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
	var port string = "8080"
	var path string = "health"

	http.HandleFunc("/"+path,handleHealth)
	fmt.Println("curl -X GET http://localhost:"+port+"/"+path)

	log.Fatal(http.ListenAndServe(":"+port,nil))
}

