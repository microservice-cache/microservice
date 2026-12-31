package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"microservice/pkg/rpc"
)

type GetUniqueIdRequest struct {
	ReqId string `json:"req_id"`
}

type GetUniqueIdResponse struct {
	ReviewId string `json:"review_id"`
}

func newID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf[:])
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/get_unique_id", rpc.Handle(func(_ *GetUniqueIdRequest) *GetUniqueIdResponse {
		return &GetUniqueIdResponse{ReviewId: newID()}
	}))
	rpc.Listen(mux)
}
