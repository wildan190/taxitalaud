package httpapi

import "time"

// ---------------------------------------------------------------------------
// Kesehatan
// ---------------------------------------------------------------------------

type healthResponse struct {
	Status  string      `json:"status"`
	App     string      `json:"app"`
	Version string      `json:"version"`
	Env     string      `json:"env"`
	Checks  readyChecks `json:"checks"`
	Time    time.Time   `json:"time"`
}

type readyChecks struct {
	Postgres string `json:"postgres"`
	Redis    string `json:"redis"`
}

type readyResponse struct {
	Status               string      `json:"status"`
	Checks               readyChecks `json:"checks"`
	WebsocketConnections int         `json:"websocket_connections"`
	Time                 time.Time   `json:"time"`
}
