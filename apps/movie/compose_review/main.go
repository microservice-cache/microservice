package main

import (
	"net/http"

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

type ComposeReviewRequest struct {
	Review Review `json:"review"`
}

type ComposeReviewResponse struct {
	Ok string `json:"ok"`
}

type StoreReviewRequest struct {
	Review Review `json:"review"`
}

type StoreReviewResponse struct {
	ReviewId string `json:"review_id"`
}

type UploadMovieReviewRequest struct {
	MovieId   string `json:"movie_id"`
	ReviewId  string `json:"review_id"`
	Timestamp int64  `json:"timestamp"`
}

type UploadMovieReviewResponse struct {
	ReviewId string `json:"review_id"`
}

type UploadUserReviewRequest struct {
	UserId    string `json:"user_id"`
	ReviewId  string `json:"review_id"`
	Timestamp int64  `json:"timestamp"`
}

type UploadUserReviewResponse struct {
	ReviewId string `json:"review_id"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/compose_review", rpc.Handle(func(req *ComposeReviewRequest) *ComposeReviewResponse {
		rpc.Invoke[StoreReviewResponse]("reviewstorage", "store_review", StoreReviewRequest{Review: req.Review})
		rpc.Invoke[UploadMovieReviewResponse]("moviereviews", "upload_movie_review", UploadMovieReviewRequest{
			MovieId:   req.Review.MovieId,
			ReviewId:  req.Review.ReviewId,
			Timestamp: req.Review.Timestamp,
		})
		rpc.Invoke[UploadUserReviewResponse]("userreviews", "upload_user_review", UploadUserReviewRequest{
			UserId:    req.Review.UserId,
			ReviewId:  req.Review.ReviewId,
			Timestamp: req.Review.Timestamp,
		})
		return &ComposeReviewResponse{Ok: "OK"}
	}))
	rpc.Listen(mux)
}
