package udp

import (
	"context"
	"errors"
	"log"
	"net"
	"time"

	"github.com/gasuhwbab/udp_time_server/internal/clock"
	"github.com/gasuhwbab/udp_time_server/internal/proto"
)

type Server struct {
	addr    string
	readBuf int

	clock  clock.Clock
	logger *log.Logger

	conn *net.UDPConn
}

func NewServer(addr string, readBuf int, clock clock.Clock, logger *log.Logger) *Server {
	if readBuf <= 0 {
		readBuf = 2048
	}
	return &Server{
		addr:    addr,
		readBuf: readBuf,
		clock:   clock,
		logger:  logger,
	}
}

func (serv *Server) Run(ctx context.Context) error {
	laddr, err := net.ResolveUDPAddr("udp", serv.addr)
	if err != nil {
		return err
	}
	conn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		return err
	}
	defer conn.Close()
	serv.conn = conn

	conn.SetReadBuffer(serv.readBuf)
	buf := make([]byte, serv.readBuf)

	for {
		conn.SetDeadline(time.Now().Add(500 * time.Millisecond))
		n, raddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			if e, ok := err.(net.Error); ok && e.Timeout() {
				select {
				case <-ctx.Done():
				default:
				}
				continue
			}
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			serv.logger.Printf("read error: %v", err)
			continue
		}
		t2 := serv.clock.Now().UTC().UnixNano()

		packet := buf[:n]
		req, ok := proto.ParseRequest(packet)
		if !ok {
			continue
		}
		t3 := serv.clock.Now().UTC().UnixNano()
		resp := proto.CreateResp(req, t2, t3)
		if _, err := conn.WriteToUDP(resp, raddr); err != nil {
			serv.logger.Printf("write error to %s: %v", raddr, err)
			continue
		}
	}
}
