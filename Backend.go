package main

import (
	"database/sql"
	"log/slog"

	_ "github.com/glebarez/go-sqlite"
)

/*
	Handles processing of requests from the middleware before sending to the middleware again

	Will process request coming in from the backend before sending it back to the middleware to be processed back to client)
*/

// TODO: Need to determine what to send to the middleware application after getting the request from Middleware (Paying a balance, Getting money deposited into account, etc and then processing that request before sending back to Middleware)

func initDatabase() {
	slog.Info("Starting Database")
	db, err := sql.Open("sqlite", "./pipeline.db")
	if err != nil {
		slog.Error("%d", err)
		return
	}

	defer db.Close()
	slog.Info("Connected to the SQLite database successfully.")

	var sqliteVersion string
	err = db.QueryRow("select sqlite_version()").Scan(&sqliteVersion)
	if err != nil {
		slog.Error("%d", err)
		return
	}

	slog.Info("SQLITE DB Version: " + sqliteVersion)
}

func initBackendTable() {
	slog.Info("Creating Backend Table...")

	db, err := sql.Open("sqlite", "./pipeline.db")
	if err != nil {
		slog.Error("%d", err)
		return
	}

	defer db.Close()

	var backendTable string = `CREATE TABLE BACKEND`
	var backendTableQuery string = `SELECT * FROM BACKEND`

	_, err = db.Exec(backendTable)
	if err != nil {
		slog.Error("%d", err)
		return
	}

}

func BackendStart() {
	slog.Info("Starting Backend")
	initDatabase()
}
