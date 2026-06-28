/*import packages -> define struct -> create map for the seats ->
start the main function -> call handle function -> listen on port 8080 
-> define the handle func -> define the book func -> define the show func 
->in bookSeats func: define choice var; check if choice is invalid or valid
->in showSeats func: loop through the map and print the status of each seat */


package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Seat struct {
	Number   string `json:"number"`
	IsBooked bool   `json:"is_booked"`
}

// Global seats map starts empty now!
var seats = make(map[string]*Seat)
const filename = "seats.json"

func main() {
	// 1. Load existing data from the file before starting the web routes
	loadDataFromFile()

	http.HandleFunc("/seats", showSeatsJSON)
	http.HandleFunc("/book", bookSeatJSON)

	fmt.Println("Persistent Server starting on http://localhost:8080...")
	http.ListenAndServe(":8080", nil)
}

// 2. HELPER FUNCTION: Save current map data to a file
func saveDataToFile() {
	// Turn our map into a formatted JSON string (Indent makes it human-readable)
	jsonData, err := json.MarshalIndent(seats, "", "  ")
	if err != nil {
		fmt.Println("❌ Error formatting JSON:", err)
		return
	}

	// Write the JSON string to a file. 0644 sets standard file read/write permissions.
	err = os.WriteFile(filename, jsonData, 0644)
	if err != nil {
		fmt.Println("❌ Error writing to file:", err)
	}
}

// 3. HELPER FUNCTION: Load data from file when server boots up
func loadDataFromFile() {
	// Check if the file exists
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		fmt.Println("📝 No existing save file found. Initializing default seats...")
		// Default starter data if no file exists yet
		seats = map[string]*Seat{
			"A1": {Number: "A1", IsBooked: false},
			"A2": {Number: "A2", IsBooked: false},
			"A3": {Number: "A3", IsBooked: true},
			"B1": {Number: "B1", IsBooked: false},
			"B2": {Number: "B2", IsBooked: false},
		}
		saveDataToFile() // Create the file initially
		return
	}

	// Read the file bytes
	fileData, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("❌ Error reading file:", err)
		return
	}

	// json.Unmarshal takes JSON bytes and decodes them BACK into our Go 'seats' map
	err = json.Unmarshal(fileData, &seats)
	if err != nil {
		fmt.Println("❌ Error parsing file data:", err)
		return
	}
	fmt.Println("✅ Successfully loaded seat data from disk!")
}

func showSeatsJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(seats)
}

func bookSeatJSON(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	choice := r.URL.Query().Get("seat")

	if choice == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Please provide a seat number"}`))
		return
	}

	seat, exists := seats[choice]

	if !exists {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "Seat not found"}`))
	} else if seat.IsBooked {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"error": "Seat already taken"}`))
	} else {
		seat.IsBooked = true // 1. Update memory
		
		saveDataToFile()     // 2. CRUCIAL: Immediately sync memory to hard drive!
		
		w.Write([]byte(`{"success": true, "message": "Seat booked and saved!"}`))
	}
}