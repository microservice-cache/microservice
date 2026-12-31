package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"microservice/pkg/rpc"
)

type Review struct {
	ReviewId  string `json:"review_id"`
	UserId    string `json:"user_id"`
	ReqId     string `json:"req_id"`
	Text      string `json:"text"`
	MovieId   string `json:"movie_id"`
	Rating    int    `json:"rating"`
	Timestamp int64  `json:"timestamp"`
}

type ComposeRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Title    string `json:"title"`
	Rating   int    `json:"rating"`
	Text     string `json:"text"`
}

type ComposeResponse struct {
	Ok bool `json:"ok"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type GetUniqueIdRequest struct {
	ReqId string `json:"req_id"`
}

type GetUniqueIdResponse struct {
	ReviewId string `json:"review_id"`
}

type GetUserIdRequest struct {
	Username string `json:"username"`
}

type GetUserIdResponse struct {
	UserId string `json:"user_id"`
}

type GetMovieIdRequest struct {
	Title string `json:"title"`
}

type GetMovieIdResponse struct {
	MovieId string `json:"movie_id"`
}

type ComposeReviewRequest struct {
	Review Review `json:"review"`
}

type ComposeReviewResponse struct {
	Ok string `json:"ok"`
}

func newID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf[:])
}

func compose(req ComposeRequest) bool {
	token := rpc.Invoke[LoginResponse]("user", "login", LoginRequest{Username: req.Username, Password: req.Password})
	if token.Token != "OK" {
		return false
	}
	reqId := newID()
	reviewId := rpc.Invoke[GetUniqueIdResponse]("uniqueid", "get_unique_id", GetUniqueIdRequest{ReqId: reqId}).ReviewId
	userId := rpc.Invoke[GetUserIdResponse]("user", "ro_get_user_id", GetUserIdRequest{Username: req.Username}).UserId
	movieId := rpc.Invoke[GetMovieIdResponse]("movieid", "ro_get_movie_id", GetMovieIdRequest{Title: req.Title}).MovieId
	review := Review{
		ReviewId:  reviewId,
		UserId:    userId,
		ReqId:     reqId,
		Text:      req.Text,
		MovieId:   movieId,
		Rating:    req.Rating,
		Timestamp: time.Now().Unix(),
	}
	rpc.Invoke[ComposeReviewResponse]("composereview", "compose_review", ComposeReviewRequest{Review: review})
	return true
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/compose", rpc.Handle(func(req *ComposeRequest) *ComposeResponse {
		return &ComposeResponse{Ok: compose(*req)}
	}))
	rpc.Listen(mux)
}
