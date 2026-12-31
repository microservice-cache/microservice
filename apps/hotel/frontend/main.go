package main

import (
	"net/http"

	"microservice/pkg/rpc"
)

type HotelProfile struct {
	HotelId string `json:"hotel_id"`
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Info    string `json:"info"`
}

type Rate struct {
	HotelId string `json:"hotelid"`
	Price   int    `json:"price"`
}

type SearchHotelsRequest struct {
	InDate   string `json:"in_date"`
	OutDate  string `json:"out_date"`
	Location string `json:"location"`
}

type SearchHotelsResponse struct {
	Profiles []HotelProfile `json:"profiles"`
}

type StoreHotelRequest struct {
	HotelId  string `json:"hotel_id"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Location string `json:"location"`
	Rate     int    `json:"rate"`
	Capacity int    `json:"capacity"`
	Info     string `json:"info"`
}

type StoreHotelResponse struct {
	HotelId string `json:"hotel_id"`
}

type StoreHotelsRequest struct {
	Hotels []StoreHotelRequest `json:"hotels"`
}

type StoreHotelsResponse struct {
	Ok bool `json:"ok"`
}

type FrontendReservationRequest struct {
	HotelId  string `json:"hotel_id"`
	InDate   string `json:"in_date"`
	OutDate  string `json:"out_date"`
	Rooms    int    `json:"rooms"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type FrontendReservationResponse struct {
	Success bool `json:"success"`
}

type NearbyRequest struct {
	InDate   string `json:"inDate"`
	OutDate  string `json:"outDate"`
	Location string `json:"location"`
}

type NearbyResponse struct {
	Rates []Rate `json:"rates"`
}

type CheckAvailabilityRequest struct {
	CustomerName string   `json:"customer_name"`
	HotelIds     []string `json:"hotel_ids"`
	InDate       string   `json:"in_date"`
	OutDate      string   `json:"out_date"`
	RoomNumber   int      `json:"room_number"`
}

type CheckAvailabilityResponse struct {
	HotelIds []string `json:"hotel_ids"`
}

type GetProfilesRequest struct {
	HotelIds []string `json:"hotel_ids"`
}

type GetProfilesResponse struct {
	Profiles []HotelProfile `json:"profiles"`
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

type AddHotelAvailabilityRequest struct {
	HotelId  string `json:"hotel_id"`
	Capacity int    `json:"capacity"`
}

type AddHotelAvailabilityResponse struct {
	Hotelid string `json:"hotelid"`
}

type AddHotelAvailabilitiesRequest struct {
	Hotels []AddHotelAvailabilityRequest `json:"hotels"`
}

type AddHotelAvailabilitiesResponse struct {
	Ok bool `json:"ok"`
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

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type MakeReservationRequest struct {
	CustomerName string `json:"customer_name"`
	HotelId      string `json:"hotel_id"`
	InDate       string `json:"in_date"`
	OutDate      string `json:"out_date"`
	RoomNumber   int    `json:"room_number"`
}

type MakeReservationResponse struct {
	Success bool `json:"success"`
}

func searchHotels(req SearchHotelsRequest) []HotelProfile {
	rates := rpc.Invoke[NearbyResponse]("search", "ro_nearby", NearbyRequest{
		InDate: req.InDate, OutDate: req.OutDate, Location: req.Location,
	}).Rates
	hotelIds := make([]string, len(rates))
	for i, rate := range rates {
		hotelIds[i] = rate.HotelId
	}
	available := rpc.Invoke[CheckAvailabilityResponse]("reservation", "ro_check_availability", CheckAvailabilityRequest{
		HotelIds: hotelIds, InDate: req.InDate, OutDate: req.OutDate, RoomNumber: 1,
	})
	return rpc.Invoke[GetProfilesResponse]("profile", "ro_get_profiles", GetProfilesRequest{HotelIds: available.HotelIds}).Profiles
}

func storeHotel(req StoreHotelRequest) string {
	rpc.Invoke[StoreHotelLocationResponse]("search", "store_hotel_location", StoreHotelLocationRequest{
		HotelId: req.HotelId, Location: req.Location,
	})
	rpc.Invoke[StoreRateResponse]("rate", "store_rate", StoreRateRequest{Rate: Rate{HotelId: req.HotelId, Price: req.Rate}})
	rpc.Invoke[AddHotelAvailabilityResponse]("reservation", "add_hotel_availability", AddHotelAvailabilityRequest{
		HotelId: req.HotelId, Capacity: req.Capacity,
	})
	rpc.Invoke[StoreProfileResponse]("profile", "store_profile", StoreProfileRequest{Profile: HotelProfile{
		HotelId: req.HotelId, Name: req.Name, Phone: req.Phone, Info: req.Info,
	}})
	return req.HotelId
}

func storeHotels(hotels []StoreHotelRequest) {
	locations := make([]StoreHotelLocationRequest, len(hotels))
	rates := make([]Rate, len(hotels))
	avails := make([]AddHotelAvailabilityRequest, len(hotels))
	profiles := make([]HotelProfile, len(hotels))
	for i, hotel := range hotels {
		locations[i] = StoreHotelLocationRequest{HotelId: hotel.HotelId, Location: hotel.Location}
		rates[i] = Rate{HotelId: hotel.HotelId, Price: hotel.Rate}
		avails[i] = AddHotelAvailabilityRequest{HotelId: hotel.HotelId, Capacity: hotel.Capacity}
		profiles[i] = HotelProfile{HotelId: hotel.HotelId, Name: hotel.Name, Phone: hotel.Phone, Info: hotel.Info}
	}
	rpc.Invoke[StoreHotelLocationsResponse]("search", "store_hotel_locations", StoreHotelLocationsRequest{Hotels: locations})
	rpc.Invoke[StoreRatesResponse]("rate", "store_rates", StoreRatesRequest{Rates: rates})
	rpc.Invoke[AddHotelAvailabilitiesResponse]("reservation", "add_hotel_availabilities", AddHotelAvailabilitiesRequest{Hotels: avails})
	rpc.Invoke[StoreProfilesResponse]("profile", "store_profiles", StoreProfilesRequest{Profiles: profiles})
}

func reserve(req FrontendReservationRequest) bool {
	token := rpc.Invoke[LoginResponse]("user", "login", LoginRequest{Username: req.Username, Password: req.Password})
	if token.Token != "OK" {
		return false
	}
	return rpc.Invoke[MakeReservationResponse]("reservation", "make_reservation", MakeReservationRequest{
		CustomerName: req.Username,
		HotelId:      req.HotelId,
		InDate:       req.InDate,
		OutDate:      req.OutDate,
		RoomNumber:   req.Rooms,
	}).Success
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/ro_search_hotels", rpc.Handle(func(req *SearchHotelsRequest) *SearchHotelsResponse {
		return &SearchHotelsResponse{Profiles: searchHotels(*req)}
	}))
	mux.HandleFunc("/store_hotel", rpc.Handle(func(req *StoreHotelRequest) *StoreHotelResponse {
		return &StoreHotelResponse{HotelId: storeHotel(*req)}
	}))
	mux.HandleFunc("/store_hotels", rpc.Handle(func(req *StoreHotelsRequest) *StoreHotelsResponse {
		storeHotels(req.Hotels)
		return &StoreHotelsResponse{Ok: true}
	}))
	mux.HandleFunc("/reservation", rpc.Handle(func(req *FrontendReservationRequest) *FrontendReservationResponse {
		return &FrontendReservationResponse{Success: reserve(*req)}
	}))
	rpc.Listen(mux)
}
