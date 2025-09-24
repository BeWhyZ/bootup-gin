package main

import (
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"

	"example.com/common/util/cleanup"

	"github.com/sirupsen/logrus"
)

func waitForTeardown() {
	sigCh := make(chan os.Signal, 1)

	signal.Reset(os.Interrupt, syscall.SIGTERM)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	<-sigCh
}

func main() {
	server := InitializeKafkaServer()
	err := server.Init()
	if err != nil {
		logrus.Fatalf(" server.Init failed,err = %v", err)
	}

	server.Start()

	waitForTeardown()

	_ = server.Close()

	cleanup.Run()
	logrus.Info("server stopped")
}
