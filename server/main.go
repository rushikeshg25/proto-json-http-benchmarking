package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	u "server/pb"

	"google.golang.org/protobuf/proto"
)

type UserJSON struct {
	Id       int32   `json:"id"`
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	IsActive bool    `json:"isActive"`
	Score    float32 `json:"score"`
}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	var user UserJSON
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Println(err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func protoHandler(w http.ResponseWriter, r *http.Request) {
	var user u.User
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "reading request", http.StatusBadRequest)
		return
	}
	err = proto.Unmarshal(body, &user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Println(err)
		return
	}
	data, err := proto.Marshal(&user)
	if err != nil {
		http.Error(w, "encoding response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
	w.Write(data)

}

func main() {
	http.HandleFunc("/json", jsonHandler)
	http.HandleFunc("/proto", protoHandler)
	log.Println("Listening on Port :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
