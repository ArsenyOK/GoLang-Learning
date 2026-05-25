package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)


type response1 struct {
    Page   int      `json:"page"`
    Users []User `json:"users"`
}

type User struct {
	Name string `json:"name"`
	Role string `json:"role"`
	ID int `json:"id"`
}


func usersHandler(w http.ResponseWriter, r *http.Request) {
	res1:= &response1{
		Page: 1,
		Users: []User{
			{Name: "Arseniy", Role: "Software Developer", ID: 1},
			{Name: "Stas", Role: "Designer", ID: 2},
		},
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(res1);
}


func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello World!")
	})

	http.HandleFunc("/users", usersHandler);

	http.ListenAndServe(":8080", nil)
}