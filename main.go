package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	gohm "github.com/ristryder/gohm/src"
)

func main() {
	hosts := flag.String("h", "", "Comma-separated list of hosts to probe")
	port := flag.Int("p", 1337, "Port number to use for websocket connections")
	probeInterval := flag.Duration("i", time.Second, "Duration to wait between probe attempts")
	usePriveleged := flag.Bool("priveleged", false, "")
	flag.Parse()

	ctx := context.Background()

	monitor, monitorErr := gohm.NewMonitor(*probeInterval, *usePriveleged)
	if monitorErr != nil {
		log.Fatal(monitorErr)
	}

	for _, host := range strings.Split(*hosts, ",") {
		monitor.WatchHost(host)

		log.Printf("monitoring host %s\n", host)
	}

	server, serverErr := gohm.NewServer(monitor, *port)
	if serverErr != nil {
		log.Fatal(serverErr)
	}

	server.Start(ctx, func(err error) {
		if err != http.ErrServerClosed {
			log.Fatal(err)
		}
	})

	log.Printf("started websocket server on port %d\n", *port)

	monitor.Start()

	stopChannel := make(chan os.Signal, 1)
	signal.Notify(stopChannel, os.Interrupt)

	<-stopChannel
}
