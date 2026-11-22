package Consumer

import "log/slog"

/*
	Handles sending requests to the Middleware application from the enduser
*/

// TODO: Need to determine what to send to the Middleware application (Paying a balance, Getting money deposited into account, etc)

// TODO: Get final post-processed request from the middleware to serve back to the client

func ConsumerStart() {
	slog.Info("Starting Consumer...")
}
