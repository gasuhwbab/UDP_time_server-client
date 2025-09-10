package proto

import (
	"encoding/binary"
)

const (
	Magic        = "UTS1"
	RequestSize  = 24
	ResponseSize = 40
)

type Request struct {
	Nonce uint64
	T1    int64
}

type Response struct {
	Nonce uint64
	T1    int64
	T2    int64
	T3    int64
}

// Server

func ParseRequest(buf []byte) (Request, bool) {
	var r Request
	if len(buf) != RequestSize {
		return r, false
	}
	if string(buf[0:4]) != Magic {
		return r, false
	}
	r.Nonce = binary.BigEndian.Uint64(buf[4:12])
	r.T1 = int64(binary.BigEndian.Uint64(buf[12:20]))
	return r, true
}

func CreateResp(req Request, t2, t3 int64) []byte {
	out := make([]byte, ResponseSize)
	copy(out[0:4], []byte(Magic))
	binary.BigEndian.PutUint64(out[4:12], req.Nonce)
	binary.BigEndian.PutUint64(out[12:20], uint64(req.T1))
	binary.BigEndian.PutUint64(out[20:28], uint64(t2))
	binary.BigEndian.PutUint64(out[28:36], uint64(t3))
	return out
}

// Client

func ParseResponse(buf []byte) (Response, bool) {
	var r Response
	if len(buf) != ResponseSize {
		return r, false
	}
	if string(buf[0:4]) != Magic {
		return r, false
	}
	r.Nonce = binary.BigEndian.Uint64(buf[4:12])
	r.T1 = int64(binary.BigEndian.Uint64(buf[12:20]))
	r.T2 = int64(binary.BigEndian.Uint64(buf[20:28]))
	r.T3 = int64(binary.BigEndian.Uint64(buf[28:36]))
	return r, true
}

func CreateReq(nonce uint64, t1 int64) []byte {
	buf := make([]byte, RequestSize)
	copy(buf[0:4], []byte(Magic))
	binary.BigEndian.PutUint64(buf[4:12], nonce)
	binary.BigEndian.PutUint64(buf[12:20], uint64(t1))
	return buf
}
