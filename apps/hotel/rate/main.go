package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type Rate struct {
	HotelId string `json:"hotelid"`
	Price   int    `json:"price"`
}

type StoreRateRequest struct {
	Rate Rate `json:"rate"`
}

type StoreRateResponse struct {
	HotelId string `json:"hotel_id"`
}

type StoreRatesRequest struct {
	Rates []Rate `json:"rates"`
}

type StoreRatesResponse struct {
	Ok bool `json:"ok"`
}

type GetRatesRequest struct {
	HotelIds []string `json:"hotel_ids"`
}

type GetRatesResponse struct {
	Rates []Rate `json:"rates"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/store_rate", rpc.Handle(func(req *StoreRateRequest) *StoreRateResponse {
		store.Set(req.Rate.HotelId, req.Rate)
		return &StoreRateResponse{HotelId: req.Rate.HotelId}
	}))
	mux.HandleFunc("/store_rates", rpc.Handle(func(req *StoreRatesRequest) *StoreRatesResponse {
		kvs := make(map[string]any, len(req.Rates))
		for _, rate := range req.Rates {
			kvs[rate.HotelId] = rate
		}
		if len(kvs) > 0 {
			store.SetBulk(kvs)
		}
		return &StoreRatesResponse{Ok: true}
	}))
	mux.HandleFunc("/ro_get_rates", rpc.Handle(func(req *GetRatesRequest) *GetRatesResponse {
		rates := []Rate{}
		if len(req.HotelIds) > 0 {
			rates = store.GetBulkDefault[Rate](req.HotelIds, Rate{})
		}
		return &GetRatesResponse{Rates: rates}
	}))
	rpc.Listen(mux)
}
