package main

import (
	"net/http"

	"microservice/pkg/rpc"
)

type SendOrderConfirmationRequest struct {
	Email string `json:"email"`
}

type SendOrderConfirmationResponse struct {
	Ok bool `json:"ok"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/ro_send_email", rpc.Handle(func(_ *SendOrderConfirmationRequest) *SendOrderConfirmationResponse {
		return &SendOrderConfirmationResponse{Ok: true}
	}))
	rpc.Listen(mux)
}
