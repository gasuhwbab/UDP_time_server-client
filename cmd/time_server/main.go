package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gasuhwbab/udp_time_server/internal/clock"
	"github.com/gasuhwbab/udp_time_server/internal/transport/udp"
)

func main() {
	var (
		//host    = flag.String("host", "localhost", "")
		port    = flag.String("host", "8080", "")
		readbuf = flag.Int("read-buf", 2048, "UDP read buffer size (bytes)")
	)

	flag.Parse()

	addr := ":" + *port
	logger := log.New(os.Stdout, "[time-server] ", log.LstdFlags|log.Lmicroseconds)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	s := udp.NewServer(addr, *readbuf, clock.SystemClock{}, logger)
	logger.Printf("starting UDP time-server on %s", addr)
	if err := s.Run(ctx); err != nil {
		logger.Fatalf("server error: %v", err)
	}

	time.Sleep(100 * time.Millisecond)
	logger.Println("shutdown complete")
}
