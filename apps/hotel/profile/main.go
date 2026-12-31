package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type HotelProfile struct {
	HotelId string `json:"hotel_id"`
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Info    string `json:"info"`
}

type StoreProfileRequest struct {
	Profile HotelProfile `json:"profile"`
}

type StoreProfileResponse struct {
	HotelId string `json:"hotel_id"`
}

type StoreProfilesRequest struct {
	Profiles []HotelProfile `json:"profiles"`
}

type StoreProfilesResponse struct {
	Ok bool `json:"ok"`
}

type GetProfilesRequest struct {
	HotelIds []string `json:"hotel_ids"`
}

type GetProfilesResponse struct {
	Profiles []HotelProfile `json:"profiles"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/store_profile", rpc.Handle(func(req *StoreProfileRequest) *StoreProfileResponse {
		store.Set(req.Profile.HotelId, req.Profile)
		return &StoreProfileResponse{HotelId: req.Profile.HotelId}
	}))
	mux.HandleFunc("/store_profiles", rpc.Handle(func(req *StoreProfilesRequest) *StoreProfilesResponse {
		kvs := make(map[string]any, len(req.Profiles))
		for _, profile := range req.Profiles {
			kvs[profile.HotelId] = profile
		}
		if len(kvs) > 0 {
			store.SetBulk(kvs)
		}
		return &StoreProfilesResponse{Ok: true}
	}))
	mux.HandleFunc("/ro_get_profiles", rpc.Handle(func(req *GetProfilesRequest) *GetProfilesResponse {
		profiles := []HotelProfile{}
		if len(req.HotelIds) > 0 {
			profiles = store.GetBulkDefault[HotelProfile](req.HotelIds, HotelProfile{})
		}
		return &GetProfilesResponse{Profiles: profiles}
	}))
	rpc.Listen(mux)
}
