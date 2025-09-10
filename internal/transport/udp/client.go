package udp

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/gasuhwbab/udp_time_server/internal/proto"
)

type Client struct {
	raddr     string
	ioTimeout *time.Duration

	conn *net.UDPConn
}

func NewClient(raddr string, ioTimeout *time.Duration) *Client {
	return &Client{
		raddr:     raddr,
		ioTimeout: ioTimeout,
	}
}

func (cl *Client) Run() error {
	udpAddr, err := net.ResolveUDPAddr("udp", cl.raddr)
	if err != nil {
		return err
	}
	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	cl.conn = conn

	conn.SetDeadline(time.Now().Add(*cl.ioTimeout))
	nonce := proto.Rnd()
	t1 := time.Now().UTC().UnixNano()

	req := proto.CreateReq(nonce, t1)
	if _, err := conn.Write(req); err != nil {
		return err
	}

	buf := make([]byte, 40)
	n, _, err := conn.ReadFromUDP(buf)
	t4 := time.Now().UTC().UnixNano()
	if err != nil {
		return err
	}
	buf = buf[:n]
	resp, ok := proto.ParseResponse(buf)
	if !ok {
		return fmt.Errorf("invalid reply: expected bytes %d and magic %s", proto.ResponseSize, proto.Magic)
	}
	if resp.Nonce != nonce {
		return errors.New("reply does not match request: nonce mismatch")
	}
	if resp.T1 != t1 {
		return errors.New("reply does not match request: t1 mismatch (echo)")
	}

	delay := (t4 - t1) - (resp.T3 - resp.T2) // rtt
	offset := ((resp.T2 - t1) + (resp.T3 - t4)) / 2

	fmt.Printf("reply from %s\n", udpAddr.String())
	fmt.Printf("  magic: %s\n", proto.Magic)
	fmt.Printf("  nonce: 0x%016x\n", nonce)
	fmt.Printf("  t1 (client send):  %s  (unix ns: %d)\n", time.Unix(0, t1).UTC().Format(time.RFC3339Nano), t1)
	fmt.Printf("  t2 (server recv):  %s  (unix ns: %d)\n", time.Unix(0, resp.T2).UTC().Format(time.RFC3339Nano), resp.T2)
	fmt.Printf("  t3 (server send):  %s  (unix ns: %d)\n", time.Unix(0, resp.T3).UTC().Format(time.RFC3339Nano), resp.T3)
	fmt.Printf("  t4 (client recv):  %s  (unix ns: %d)\n\n", time.Unix(0, t4).UTC().Format(time.RFC3339Nano), t4)
	fmt.Printf("  RTT (delay)    : %.3f ms\n", float64(delay)/1e6)
	fmt.Printf("  clock offset   : %+0.3f ms   (client − server)\n", float64(offset)/1e6)
	return nil
}
