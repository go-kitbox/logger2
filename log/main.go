package main

import (
	"github.com/go-kitbox/logger2/log/logger"
	"github.com/go-kitbox/logger2/log/server"
	"net/http"
)

func main() {

	log := logger.Init("warn")

	log.Info("service start")

	http.HandleFunc("/admin/log/level", server.LogLevelHandler)

	http.ListenAndServe(":8080", nil)
}
