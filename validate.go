package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func validateJSON(w http.ResponseWriter, r *http.Request){
  type parameters struct {
		Body string `json:"body"`
	}

	type ack struct {
		Cleaned string `json:"cleaned_body"`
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
	
	// Let's try and keep a sense of decency...
	censor := "****"
	naughty := []string{"kerfuffle", "sharbert", "fornax"}
	origChirp := strings.Split(params.Body, " ")
	var cleaned []string

	for i := 0; i < len(origChirp); i++ {
		isProfane := false
		for j := 0; j < len(naughty); j++ {
			if strings.ToLower(origChirp[i]) == strings.ToLower(naughty[j]) {
				isProfane = true
			}
		}

		if isProfane {
			cleaned = append(cleaned, censor)
		} else {
			cleaned = append(cleaned, origChirp[i])
		}
	}

	chirpConfirmed := ack{
		Cleaned: strings.Join(cleaned, " "),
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
