package main

import (
	"context"
	"database/sql"
	"fmt"
)

type player struct {
	ID         int     `json:"id"`
	FirstName  string  `json:"firstName"`
	LastName   string  `json:"lastName"`
	DOB        string  `json:"dob"`
	Age        float32 `json:"age"`
	HighSchool *string `json:"highSchool"`
	College    *string `json:"college"`
	HeightFt   int     `json:"height_ft"`
	HeightIn   int     `json:"height_in"`
	Weight     int     `json:"weight"`
}

type batterInfo struct {
	SequenceNum      int     `json:"sequenceNumber"`
	AtBatNum         int     `json:"atBatNumber"`
	PitchNum         int     `json:"pitchNumber"`
	Inning           int     `json:"inning"`
	TopInning        string  `json:"topOfInning"`
	EventType        string  `json:"eventType"`
	EventResult      *string `json:"eventResult"`
	BallsBefore      int     `json:"ballsBefore"`
	StrikesBefore    int     `json:"strikesBefore"`
	BallsAfter       int     `json:"ballsAfter"`
	StrikesAfter     int     `json:"ballAfter"`
	PitcherLastName  string  `json:"pitcherLastName"`
	PitcherFirstName string  `json:"pitchersFirstName"`
	PitchType        *string `json:"pitchType"`
}

type eventResult struct {
	Result *string `json:"result"`
	Count  int     `json:"count"`
}

func getPlayers(db *sql.DB) ([]player, error) {
	ctx := context.Background()
	tsql := fmt.Sprintf("SELECT player_id, last_name, used_name, birthdate, DATEDIFF(hour,birthdate,GETDATE())/8766.0 AS age, high_school, college, height_feet, height_inches, weight FROM players_bsd;")

	rows, err := db.QueryContext(ctx, tsql)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var players []player

	for rows.Next() {
		var p player
		if err := rows.Scan(&p.ID, &p.LastName, &p.FirstName, &p.DOB, &p.Age, &p.HighSchool, &p.College, &p.HeightFt, &p.HeightIn, &p.Weight); err != nil {
			return nil, err
		}
		players = append(players, p)
	}

	return players, nil

}

func getPlayer(db *sql.DB, id int) (*player, error) {
	ctx := context.Background()
	tsql := fmt.Sprintf("SELECT player_id, last_name, used_name, birthdate, college, height_feet, height_inches, weight FROM players_bsd WHERE player_id = %v;", id)

	rows, err := db.QueryContext(ctx, tsql)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var p player

	for rows.Next() {

		if err := rows.Scan(&p.ID, &p.LastName, &p.FirstName, &p.DOB, &p.College, &p.HeightFt, &p.HeightIn, &p.Weight); err != nil {
			return nil, err
		}
	}
	return &p, nil
}

func getBatterInfo(db *sql.DB, id int) ([]batterInfo, error) {
	ctx := context.Background()
	tsql := fmt.Sprintf("SELECT sequence_number, at_bat_number, pitch_number, inning, top_inning_sw, pitch_type, players_bsd.last_name, players_bsd.used_name  FROM pitches_bsd INNER JOIN players_bsd ON pitches_bsd.pitcher_id = players_bsd.player_id WHERE pitches_bsd.batter_id = %v ORDER BY 1;", id)

	rows, err := db.QueryContext(ctx, tsql)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var info []batterInfo

	for rows.Next() {
		var b batterInfo
		if err := rows.Scan(&b.SequenceNum, &b.AtBatNum, &b.PitchNum, &b.Inning, &b.TopInning, &b.PitchType, &b.PitcherLastName, &b.PitcherFirstName); err != nil {
			return nil, err
		}
		info = append(info, b)
	}

	return info, nil
}

func getEventResultsByPlayer(db *sql.DB, id int) ([]eventResult, error) {
	ctx := context.Background()
	tsql := fmt.Sprintf("Select event_result, count(event_result) FROM pitches_bsd WHERE batter_id = %v AND event_result IS NOT NULL GROUP BY event_result", id)

	rows, err := db.QueryContext(ctx, tsql)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var results []eventResult

	for rows.Next() {
		var r eventResult
		if err := rows.Scan(&r.Result, &r.Count); err != nil {
			return nil, err
		}
		results = append(results, r)
	}

	return results, nil
}
