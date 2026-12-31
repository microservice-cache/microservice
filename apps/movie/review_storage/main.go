package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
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

type StoreReviewRequest struct {
	Review Review `json:"review"`
}

type StoreReviewResponse struct {
	ReviewId string `json:"review_id"`
}

type ReadReviewsRequest struct {
	ReviewIds []string `json:"review_ids"`
}

type ReadReviewsResponse struct {
	Reviews []Review `json:"reviews"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/store_review", rpc.Handle(func(req *StoreReviewRequest) *StoreReviewResponse {
		store.Set(req.Review.ReviewId, req.Review)
		return &StoreReviewResponse{ReviewId: req.Review.ReviewId}
	}))
	mux.HandleFunc("/ro_read_reviews", rpc.Handle(func(req *ReadReviewsRequest) *ReadReviewsResponse {
		reviews := []Review{}
		if len(req.ReviewIds) > 0 {
			reviews = store.GetBulkDefault[Review](req.ReviewIds, Review{})
		}
		return &ReadReviewsResponse{Reviews: reviews}
	}))
	rpc.Listen(mux)
}
