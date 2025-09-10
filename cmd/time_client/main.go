package main

import (
	"flag"
	"log"
	"time"

	"github.com/gasuhwbab/udp_time_server/internal/transport/udp"
)

func main() {
	var (
		server    = flag.String("server", "127.0.0.1:8080", "UDP server address (host:port)")
		ioTimeout = flag.Duration("ioTimeout", 500*time.Millisecond, "I/O timeout")
		// debug     = flag.Bool("debug", false, "debug")
	)
	flag.Parse()
	cli := udp.NewClient(*server, ioTimeout)
	if err := cli.Run(); err != nil {
		log.Fatal(err)
	}
}
