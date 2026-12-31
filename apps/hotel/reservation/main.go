package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type Reservation struct {
	CustomerName string `json:"customer_name"`
	InDate       string `json:"in_date"`
	OutDate      string `json:"out_date"`
	RoomNumber   int    `json:"room_number"`
}

type HotelAvailability struct {
	Capacity     int           `json:"capacity"`
	Reservations []Reservation `json:"reservations"`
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

func datesIntersect(inDate1, outDate1, inDate2, outDate2 string) bool {
	return !(inDate2 > outDate1 || inDate1 > outDate2)
}

func checkAvailability(availability HotelAvailability, inDate, outDate string, numberOfRooms int) bool {
	reservationsTheseDays := 0
	for _, reservation := range availability.Reservations {
		if datesIntersect(inDate, outDate, reservation.InDate, reservation.OutDate) {
			reservationsTheseDays++
		}
	}
	return reservationsTheseDays+numberOfRooms <= availability.Capacity
}

func getAvailability(hotelId string) HotelAvailability {
	availability, err := store.Get[HotelAvailability](hotelId)
	if err != nil {
		panic(err)
	}
	if availability.Reservations == nil {
		availability.Reservations = []Reservation{}
	}
	return availability
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/add_hotel_availability", rpc.Handle(func(req *AddHotelAvailabilityRequest) *AddHotelAvailabilityResponse {
		store.Set(req.HotelId, HotelAvailability{Capacity: req.Capacity, Reservations: []Reservation{}})
		return &AddHotelAvailabilityResponse{Hotelid: req.HotelId}
	}))
	mux.HandleFunc("/add_hotel_availabilities", rpc.Handle(func(req *AddHotelAvailabilitiesRequest) *AddHotelAvailabilitiesResponse {
		kvs := make(map[string]any, len(req.Hotels))
		for _, hotel := range req.Hotels {
			kvs[hotel.HotelId] = HotelAvailability{Capacity: hotel.Capacity, Reservations: []Reservation{}}
		}
		if len(kvs) > 0 {
			store.SetBulk(kvs)
		}
		return &AddHotelAvailabilitiesResponse{Ok: true}
	}))
	mux.HandleFunc("/ro_check_availability", rpc.Handle(func(req *CheckAvailabilityRequest) *CheckAvailabilityResponse {
		available := make([]string, 0, len(req.HotelIds))
		if len(req.HotelIds) == 0 {
			return &CheckAvailabilityResponse{HotelIds: available}
		}
		avs := store.GetBulkDefault[HotelAvailability](req.HotelIds, HotelAvailability{})
		for i, hotelId := range req.HotelIds {
			if checkAvailability(avs[i], req.InDate, req.OutDate, req.RoomNumber) {
				available = append(available, hotelId)
			}
		}
		return &CheckAvailabilityResponse{HotelIds: available}
	}))
	mux.HandleFunc("/make_reservation", rpc.Handle(func(req *MakeReservationRequest) *MakeReservationResponse {
		availability := getAvailability(req.HotelId)
		if !checkAvailability(availability, req.InDate, req.OutDate, req.RoomNumber) {
			return &MakeReservationResponse{Success: false}
		}
		if len(availability.Reservations) >= 10 {
			availability.Reservations = availability.Reservations[1:]
		}
		availability.Reservations = append(availability.Reservations, Reservation{
			CustomerName: req.CustomerName,
			InDate:       req.InDate,
			OutDate:      req.OutDate,
			RoomNumber:   req.RoomNumber,
		})
		store.Set(req.HotelId, availability)
		return &MakeReservationResponse{Success: true}
	}))
	rpc.Listen(mux)
}
