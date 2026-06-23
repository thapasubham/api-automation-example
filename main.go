package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type User struct {
	Name string `json:string`
	Age  int    `json:number`
}
type UserStore struct {
	sync.Mutex
	users []User
}

func main() {
	u := &UserStore{
		users: []User{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", greetings)
	mux.HandleFunc("/uploadUser", u.uploadUser)
	mux.HandleFunc("/getUser", u.getUser)

	http.ListenAndServe(":8080", mux)
}

func greetings(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Hello World!!")
}
func (u *UserStore) uploadUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, "Unable to upload User")
		return
	}

	var newUser User
	err := json.NewDecoder(r.Body).Decode(&newUser)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "Invalid JSON payload")
		return
	}
	u.Lock()
	defer u.Unlock()
	u.users = append(u.users, newUser)
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "User %s successfully uploaded!", newUser.Name)
}
func (u *UserStore) getUser(w http.ResponseWriter, r *http.Request) {
	u.Lock()
	defer u.Unlock()

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, "Method not allowed")
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(u.users)
}
