package server

import (
	"encoding/json"
	"go-logging-demo/log/logger"
	"net/http"
)

type Req struct {
	Level string `json:"level"`
}

func LogLevelHandler(w http.ResponseWriter, r *http.Request) {

	var req Req

	json.NewDecoder(r.Body).Decode(&req)

	logger.SetLevel(req.Level)

	w.Write([]byte("log level updated"))
}
