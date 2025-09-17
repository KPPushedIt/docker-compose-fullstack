package main

import (
    "encoding/json"
    "net/http"
    "log"
)

type Request struct {
    Name string `json:"name"`
}

type Response struct {
    Message string `json:"message"`
}

func submitHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == "OPTIONS" {
        // Handle preflight request
        w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
        w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        w.WriteHeader(http.StatusOK)
        return
    }

    var req Request
    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    res := Response{Message: "Hello " + req.Name + "!"}
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
    json.NewEncoder(w).Encode(res)
}

func main() {
    http.HandleFunc("/submit", submitHandler)
    log.Println("Server started on :8080")
    http.ListenAndServe(":8080", nil)
}

