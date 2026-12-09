package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func validateJSON(w http.ResponseWriter, r *http.Request){
  type parameters struct {
		Body string `json:"body"`
	}

	type ack struct {
		Valid bool `json:"valid"`
	}

	chirpConfirmed := ack{
		Valid: true,
	}

	decoder := json.NewDecoder(r.Body)
  params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, err.Error())
	}
	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
	}
	
	respondWithJSON(w, 200, chirpConfirmed)
}

func respondWithError(w http.ResponseWriter, code int, msg string){
	log.Printf("%s", msg)
	w.WriteHeader(code)
	return
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}){
	resp, err := json.Marshal(payload)
	if err != nil {
		respondWithError(w, 500, "Error marshalling JSON")
	}
  w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(resp)
}
