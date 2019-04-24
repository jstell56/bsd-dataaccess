package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/denisenkom/go-mssqldb"
)

var db *sql.DB

var server = "<DB_HOST>"
var port = 1433
var user = "<DB_USER>"
var password = "<DB_PASSWORD>"
var database = "<DB_NAME>"

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the HomePage!")
	fmt.Println("Endpoint Hit: homePage")
}

func handleRequests() {
	http.HandleFunc("/", homePage)
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func main() {
	handleRequests()
	// Build connection string
	connString := fmt.Sprintf("server=%s;user id=%s;password=%s;port=%d;database=%s;",
		server, user, password, port, database)

	var err error

	// Create connection pool
	db, err = sql.Open("sqlserver", connString)
	if err != nil {
		log.Fatal("Error creating connection pool: ", err.Error())
	}
	ctx := context.Background()
	err = db.PingContext(ctx)
	if err != nil {
		log.Fatal(err.Error())
	}
	fmt.Printf("Connected!\n")

	// Read employees
	count, err := ReadPlayers()
	if err != nil {
		log.Fatal("Error reading Players: ", err.Error())
	}
	fmt.Printf("Read %d row(s) successfully.\n", count)

}

// ReadPlayers gets a list of all players
func ReadPlayers() (int, error) {
	ctx := context.Background()

	// Check if database is alive.
	err := db.PingContext(ctx)
	if err != nil {
		return -1, err
	}

	tsql := fmt.Sprintf("SELECT player_id, last_name, used_name, birthdate FROM players_bsd;")

	// Execute query
	rows, err := db.QueryContext(ctx, tsql)
	if err != nil {
		return -1, err
	}

	defer rows.Close()

	var count int

	// Iterate through the result set.
	for rows.Next() {
		var lName, fName, birthdate string
		var id int

		// Get values from row.
		err := rows.Scan(&id, &lName, &fName, &birthdate)
		if err != nil {
			return -1, err
		}

		count++
	}

	return count, nil
}
