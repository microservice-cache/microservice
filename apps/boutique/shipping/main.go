package main

import (
	"fmt"
	"math"
	"math/rand"
	"net/http"

	"microservice/pkg/rpc"
)

type Money struct {
	Currency string `json:"currencyCode"`
	Units    int32  `json:"units"`
	Nanos    int64  `json:"nanos"`
}

type Address struct {
	StreetAddress string `json:"street_address"`
	City          string `json:"city"`
	State         string `json:"state"`
	Country       string `json:"country"`
	ZipCode       int32  `json:"zip_code"`
}

type CartItem struct {
	ProductId string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

type GetQuoteRequest struct {
	Items []CartItem `json:"items"`
}

type GetQuoteResponse struct {
	CostUsd Money `json:"cost_usd"`
}

type ShipOrderRequest struct {
	Address Address    `json:"address"`
	Items   []CartItem `json:"items"`
}

type ShipOrderResponse struct {
	TrackingId string `json:"tracking_id"`
}

func quote(items []CartItem) Money {
	value := 8.99 * float64(len(items))
	units, fraction := math.Modf(value)
	return Money{Currency: "USD", Units: int32(units), Nanos: int64(math.Trunc(fraction*100)) * 10000000}
}

func trackingID(address Address) string {
	salt := fmt.Sprintf("%s, %s, %s", address.StreetAddress, address.City, address.State)
	return fmt.Sprintf("%c%c-%d%s-%d%s",
		65+rand.Intn(25),
		65+rand.Intn(25),
		len(salt),
		randomDigits(3),
		len(salt)/2,
		randomDigits(7),
	)
}

func randomDigits(n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += fmt.Sprintf("%d", rand.Intn(10))
	}
	return out
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/ro_get_quote", rpc.Handle(func(req *GetQuoteRequest) *GetQuoteResponse {
		return &GetQuoteResponse{CostUsd: quote(req.Items)}
	}))
	mux.HandleFunc("/ship_order", rpc.Handle(func(req *ShipOrderRequest) *ShipOrderResponse {
		return &ShipOrderResponse{TrackingId: trackingID(req.Address)}
	}))
	rpc.Listen(mux)
}
