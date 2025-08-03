package main

import (
	"database/sql"
	"github.com/pdawson/gator/internal/config"
	"github.com/pdawson/gator/internal/database"
)

type State struct {
	cfg       *config.Config
	dbQueries *database.Queries
}

func NewState() (*State, error) {
	s := &State{}
	cfg := config.Read()
	s.cfg = &cfg

	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		return nil, err
	}

	s.dbQueries = database.New(db)

	return s, nil
}
