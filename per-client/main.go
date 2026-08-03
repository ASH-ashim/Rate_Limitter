package main

import (
	"encoding/json"
	"net/http"
)

type Message struct {
	Status string `json:"status"`
	Body   string `json:"body"`
}

func endPointHandler(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(http.StatusOK)

	message := Message{
		Status: "Successful",
		Body:   "Api is created. You are a legitimate User",
	}

	err := json.NewEncoder(writer).Encode(&message)

	if err != nil {
		return
	}
}
func main() {

}
