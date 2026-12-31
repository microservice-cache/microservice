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

type NearbyRequest struct {
	InDate   string `json:"inDate"`
	OutDate  string `json:"outDate"`
	Location string `json:"location"`
}

type NearbyResponse struct {
	Rates []Rate `json:"rates"`
}

type StoreHotelLocationRequest struct {
	HotelId  string `json:"hotel_id"`
	Location string `json:"location"`
}

type StoreHotelLocationResponse struct {
	HotelId string `json:"hotel_id"`
}

type StoreHotelLocationsRequest struct {
	Hotels []StoreHotelLocationRequest `json:"hotels"`
}

type StoreHotelLocationsResponse struct {
	Ok bool `json:"ok"`
}

type GetRatesRequest struct {
	HotelIds []string `json:"hotel_ids"`
}

type GetRatesResponse struct {
	Rates []Rate `json:"rates"`
}

func hotelIdsForLocation(location string) []string {
	hotelIds, err := store.Get[[]string](location)
	if err != nil {
		return []string{}
	}
	return hotelIds
}

func appendHotel(hotelIds []string, hotelId string) []string {
	if len(hotelIds) >= 10 {
		hotelIds = hotelIds[1:]
	}
	return append(hotelIds, hotelId)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/store_hotel_location", rpc.Handle(func(req *StoreHotelLocationRequest) *StoreHotelLocationResponse {
		hotelIds := appendHotel(hotelIdsForLocation(req.Location), req.HotelId)
		store.Set(req.Location, hotelIds)
		return &StoreHotelLocationResponse{HotelId: req.HotelId}
	}))
	mux.HandleFunc("/store_hotel_locations", rpc.Handle(func(req *StoreHotelLocationsRequest) *StoreHotelLocationsResponse {
		locations := make([]string, 0)
		seen := make(map[string]struct{})
		for _, hotel := range req.Hotels {
			if _, ok := seen[hotel.Location]; ok {
				continue
			}
			seen[hotel.Location] = struct{}{}
			locations = append(locations, hotel.Location)
		}
		current := map[string][]string{}
		if len(locations) > 0 {
			values := store.GetBulkDefault[[]string](locations, []string{})
			for i, location := range locations {
				current[location] = values[i]
			}
		}
		for _, hotel := range req.Hotels {
			current[hotel.Location] = appendHotel(current[hotel.Location], hotel.HotelId)
		}
		kvs := make(map[string]any, len(current))
		for location, hotelIds := range current {
			kvs[location] = hotelIds
		}
		if len(kvs) > 0 {
			store.SetBulk(kvs)
		}
		return &StoreHotelLocationsResponse{Ok: true}
	}))
	mux.HandleFunc("/ro_nearby", rpc.Handle(func(req *NearbyRequest) *NearbyResponse {
		hotelIds := hotelIdsForLocation(req.Location)
		rates := rpc.Invoke[GetRatesResponse]("rate", "ro_get_rates", GetRatesRequest{HotelIds: hotelIds})
		return &NearbyResponse{Rates: rates.Rates}
	}))
	rpc.Listen(mux)
}
