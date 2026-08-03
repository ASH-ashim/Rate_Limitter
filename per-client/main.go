package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type Message struct {
	Status string `json:"status"`
	Body   string `json:"body"`
}

func perClientrateLimitter(next func(writer http.ResponseWriter, request *http.Request)) http.Handler {

	type Client struct {
		limiter  *rate.Limiter
		lastseen time.Time
	}

	var (
		mu      sync.Mutex
		clients = make(map[string]*client)
	)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if _, found := clients[ip]; !found {
			clients[ip] = &client{limiter: rate.NewLimiter(2, 8)}
		}
	})
	next(w, r)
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
	http.Handle("/ping", perClientrateLimitter(endPointHandler))
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Println("Error listening on the port: 8080")
	}
}
