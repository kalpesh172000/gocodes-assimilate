package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Request struct {
	Text string `json:"text"`
}

type Response struct {
	Result string `json:"result"`
}

func capitalize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only post method allowed", http.StatusMethodNotAllowed)
		return
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid json", http.StatusBadRequest)
		return
	}

	result := strings.ToUpper(req.Text)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Result: result})
}


func api(){
	http.HandleFunc("/", capitalize)
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8007", nil)
}
