package handlers

import (
	"encoding/json"
	"net/http"
	"sav-rest-api/mockdb"

	"github.com/gorilla/mux"
)

func GetBookings(w http.ResponseWriter, r *http.Request) {
	mockdb.Mutex.RLock()
	defer mockdb.Mutex.RUnlock()

	var list []map[string]interface{}
	for _, v := range mockdb.Bookings {
		list = append(list, v)
	}

	json.NewEncoder(w).Encode(list)
}

func GetBooking(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	mockdb.Mutex.RLock()
	defer mockdb.Mutex.RUnlock()

	if v, ok := mockdb.Bookings[id]; ok {
		json.NewEncoder(w).Encode(v)
		return
	}
	http.NotFound(w, r)
}

func CreateBooking(w http.ResponseWriter, r *http.Request) {
	var input map[string]interface{}
	json.NewDecoder(r.Body).Decode(&input)

	id := "b" // simple placeholder
	id += string(len(mockdb.Bookings) + 1)
	input["id"] = id

	mockdb.Mutex.Lock()
	mockdb.Bookings[id] = input
	mockdb.Mutex.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}

func UpdateBooking(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var input map[string]interface{}
	json.NewDecoder(r.Body).Decode(&input)

	mockdb.Mutex.Lock()
	defer mockdb.Mutex.Unlock()

	if _, ok := mockdb.Bookings[id]; !ok {
		http.NotFound(w, r)
		return
	}

	input["id"] = id
	mockdb.Bookings[id] = input

	w.WriteHeader(http.StatusOK)
}

func DeleteBooking(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	mockdb.Mutex.Lock()
	defer mockdb.Mutex.Unlock()

	delete(mockdb.Bookings, id)

	w.WriteHeader(http.StatusNoContent)
}

func GetBookingDetails(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	mockdb.Mutex.RLock()
	defer mockdb.Mutex.RUnlock()

	if v, ok := mockdb.BookingDetails[id]; ok {
		json.NewEncoder(w).Encode(v)
		return
	}
	http.NotFound(w, r)
}
