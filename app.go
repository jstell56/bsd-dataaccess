package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

type App struct {
	Router *mux.Router
	DB     *sql.DB
}

func (a *App) Run(addr string) {
	log.Fatal(http.ListenAndServe(addr, handlers.CORS(handlers.AllowedHeaders(
		[]string{"Origin", "Content-Type", "Access-Control-Allow-Origin"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "HEAD"}),
		handlers.AllowedOrigins([]string{"*"}))(a.Router)))
}

func (a *App) initializeRoutes() {
	a.Router.HandleFunc("/players", a.getPlayers).Methods("GET")
	a.Router.HandleFunc("/players/{id}", a.getPlayer).Methods("GET")
	a.Router.HandleFunc("/batter/{id}", a.getBatterInfo).Methods("GET")
	a.Router.HandleFunc("/eventResults/{id}", a.getEventResults).Methods("GET")
}

func (a *App) getPlayers(w http.ResponseWriter, r *http.Request) {
	players, err := getPlayers(a.DB)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, players)
}

func (a *App) getPlayer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	player, err := getPlayer(a.DB, id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if player == nil {
		respondWithError(w, http.StatusNotFound, "Invalid Player ID")
	}
	respondWithJSON(w, http.StatusOK, player)
}

func (a *App) getBatterInfo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	batter, err := getBatterInfo(a.DB, id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if batter == nil {
		respondWithError(w, http.StatusNotFound, "Invalid Player ID")
	}
	respondWithJSON(w, http.StatusOK, batter)
}

func (a *App) getEventResults(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	eventResults, err := getEventResultsByPlayer(a.DB, id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if eventResults == nil {
		respondWithError(w, http.StatusNotFound, "Invalid Player ID")
	}
	respondWithJSON(w, http.StatusOK, eventResults)
}

func (a *App) createDB() {
	connString := fmt.Sprintf("server=%s;user id=%s;password=%s;port=%d;database=%s;",
		server, user, password, port, database)

	var err error

	a.DB, err = sql.Open("sqlserver", connString)
	if err != nil {
		log.Fatal("Error creating connection pool: ", err.Error())
	}

	if err != nil {
		log.Fatal(err.Error())
	}
	fmt.Printf("Connected!\n")
}
