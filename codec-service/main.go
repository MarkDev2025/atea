package main

import (
    "encoding/json"
    "log"
    "net/http"
)

type statusResponse struct {
    Status  string `json:"status"`
    Message string `json:"message"`
}

type commandResponse struct {
    Result string `json:"result"`
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
    resp := statusResponse{Status: "online", Message: "Codec service operational"}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

func commandHandler(w http.ResponseWriter, r *http.Request) {
    resp := commandResponse{Result: "success"}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/status", statusHandler)
    mux.HandleFunc("/command", commandHandler)

    addr := ":4000"
    log.Printf("codec-service listening on %s", addr)
    if err := http.ListenAndServe(addr, mux); err != nil {
        log.Fatalf("server error: %v", err)
    }
}
