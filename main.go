package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/gorilla/mux"
)

var db *sql.DB

var server = "0.0.0.0"
var port = 22
var user = "sa"
var password = "Astros2019"
var database = "dev"

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the HomePage!")
	fmt.Println("Endpoint Hit: homePage")
}

/* func handleRequests() {
	//db, _ := createDB()

	r := mux.NewRouter()
	r.HandleFunc("/players", func(w http.ResponseWriter, r *http.Request) {
		GetAllPlayers(w, r)
	})
	// r.HandleFunc("/players/{id}", GetSpecificPlayer)
	// http.Handle("/", r)
	http.ListenAndServe(":8080", r)
} */

func main() {
	a := App{}
	a.Router = mux.NewRouter()
	a.createDB()
	a.initializeRoutes()
	a.Run(":8080")

}

/* func (a *App) getPlayers(w http.ResponseWriter, r *http.Request) {

	p := player{}
	if players, err := p.getPlayers(a.DB); err != nil {
		switch err {
		case sql.ErrNoRows:
			respondWithError(w, http.StatusNotFound, "Players not found")
		default:
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		respondWithJSON(w, http.StatusOK, players)
	}

}
*/
// GetAllPlayers gets a list of all players

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
