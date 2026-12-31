package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"microservice/pkg/rpc"
)

type Money struct {
	Currency string `json:"currencyCode"`
	Units    int32  `json:"units"`
	Nanos    int64  `json:"nanos"`
}

type CreditCard struct {
	CardNumber      string `json:"card_number"`
	CardType        string `json:"card_type"`
	ExpirationMonth int    `json:"expiration_month"`
	ExpirationYear  int    `json:"expiration_year"`
}

type ChargeRequest struct {
	Amount     Money      `json:"amount"`
	CreditCard CreditCard `json:"credit_cart"`
}

type ChargeResponse struct {
	Uuid  string `json:"uuid"`
	Error string `json:"error"`
}

func newID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf[:])
}

func charge(card CreditCard) (string, string) {
	if card.CardType != "visa" && card.CardType != "mastercard" {
		return "-1", "invalid card type"
	}
	now := time.Now()
	if now.Year()*12+int(now.Month()) > card.ExpirationYear*12+card.ExpirationMonth {
		return "-1", "expired credit card"
	}
	return newID(), ""
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/charge", rpc.Handle(func(req *ChargeRequest) *ChargeResponse {
		uid, err := charge(req.CreditCard)
		return &ChargeResponse{Uuid: uid, Error: err}
	}))
	rpc.Listen(mux)
}
