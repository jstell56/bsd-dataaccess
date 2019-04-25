package main

import (
	"context"
	"database/sql"
	"fmt"
)

type player struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	DOB       string `json:"dob"`
	College   string `json:"college"`
	HeightFt  int    `json:"height_ft"`
	HeightIn  int    `json:"height_in"`
}

func getPlayers(db *sql.DB) ([]player, error) {
	ctx := context.Background()

	tsql := fmt.Sprintf("SELECT top 50 player_id, last_name, used_name, birthdate, height_feet, height_inches FROM players_bsd;")

	rows, err := db.QueryContext(ctx, tsql)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var players []player

	for rows.Next() {
		var p player
		if err := rows.Scan(&p.ID, &p.LastName, &p.FirstName, &p.DOB, &p.HeightFt, &p.HeightIn); err != nil {
			return nil, err
		}
		players = append(players, p)
	}

	return players, nil

}
