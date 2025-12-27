package main

import (
	"log"
	"net/http"
	"sav-rest-api/handlers"
	"sav-rest-api/middleware"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	r.Use(middleware.MockEntraAuth)

	r.HandleFunc("/bookings", handlers.GetBookings).Methods("GET")
	r.HandleFunc("/booking/{id}", handlers.GetBooking).Methods("GET")
	r.HandleFunc("/booking", handlers.CreateBooking).Methods("POST")
	r.HandleFunc("/booking/{id}", handlers.UpdateBooking).Methods("PUT")
	r.HandleFunc("/booking/{id}", handlers.DeleteBooking).Methods("DELETE")
	r.HandleFunc("/booking-details/{id}", handlers.GetBookingDetails).Methods("GET")

	log.Println("POC API running on :8080")
	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Println("Server stopped:", err)
	}
}
