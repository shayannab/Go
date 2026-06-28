/*import packages -> define struct -> create map for the seats ->
start the main function -> call handle function -> listen on port 8080 
-> define the handle func -> define the book func -> define the show func 
->in bookSeats func: define choice var; check if choice is invalid or valid
->in showSeats func: loop through the map and print the status of each seat */


package main

import (
	"fmt"
	"net/http"
	"encoding/json"
)
type Seat struct {
	Number   string `json:"number"`
	IsBooked bool   `json:"is_booked"`
}

var seats = map[string]*Seat{
	"A1": {Number: "A1", IsBooked: false},
	"A2": {Number: "A2", IsBooked: false},
	"A3": {Number: "A3", IsBooked: true},
	"B1": {Number: "B1", IsBooked: false},
	"B2": {Number: "B2", IsBooked: false},
}

func main() {
	
	http.HandleFunc("/seats", showSeatsJSON)
	http.HandleFunc("/book", bookSeatJSON)
	fmt.Println("Server starting on http://localhost:8080...")
	http.ListenAndServe(":8080", nil)
}

func showSeatsJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(seats)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Failed to generate JSON"}`))
	}
}

type BookingResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}


func bookSeatJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	choice := r.URL.Query().Get("seat")
	sendResponse := func(statusCode int, success bool, msg string) {
		w.WriteHeader(statusCode)
		resp := BookingResponse{Success: success, Message: msg}
		json.NewEncoder(w).Encode(resp)
	}

	if choice == "" {
		sendResponse(http.StatusBadRequest, false, "PLease provide a seat number.")
		return
	}

	seat, exists := seats[choice]

	if !exists {
		sendResponse(http.StatusNotFound, false, "Invalid seat number." )
	} else if seat.IsBooked {
		sendResponse(http.StatusBadRequest, false, " Seat is already taken.")
	} else {
		seat.IsBooked = true 
		sendResponse(http.StatusOK, true, "Seat booked successfully.")
	}
}