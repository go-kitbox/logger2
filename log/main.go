package main

import (
	"go-logging-demo/log/logger"
	"go-logging-demo/log/server"
	"net/http"
)

func main() {

	log := logger.Init("warn")

	log.Info("service start")

	http.HandleFunc("/admin/log/level", server.LogLevelHandler)

	http.ListenAndServe(":8080", nil)
}
