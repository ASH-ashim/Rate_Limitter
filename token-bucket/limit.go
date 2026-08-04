package main

import (
	"encoding/json"
	"net/http"

	"golang.org/x/time/rate"
)

func rateLimiter(next http.HandlerFunc) http.HandlerFunc {
	limiter := rate.NewLimiter(2, 4)

	return func(w http.ResponseWriter, r *http.Request) {

		if !limiter.Allow() {

			message := Message{
				Status: "Request Failed",
				Body:   "You trying to break into ,my system??, Not in your lifetime.😒🥱💀 ",
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)

			err := json.NewEncoder(w).Encode(message)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		next(w, r)
	}
}
