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

type UserReview struct {
	ReviewId  string `json:"review_id"`
	Timestamp int64  `json:"timestamp"`
}

type UploadUserReviewRequest struct {
	UserId    string `json:"user_id"`
	ReviewId  string `json:"review_id"`
	Timestamp int64  `json:"timestamp"`
}

type UploadUserReviewResponse struct {
	ReviewId string `json:"review_id"`
}

type ReadUserReviewsRequest struct {
	UserId string `json:"user_id"`
}

type ReadUserReviewsResponse struct {
	Reviews []Review `json:"reviews"`
}

type ReadReviewsRequest struct {
	ReviewIds []string `json:"review_ids"`
}

type ReadReviewsResponse struct {
	Reviews []Review `json:"reviews"`
}

func getUserReviews(userId string) []UserReview {
	reviews, err := store.Get[[]UserReview](userId)
	if err != nil {
		return []UserReview{}
	}
	return reviews
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/upload_user_review", rpc.Handle(func(req *UploadUserReviewRequest) *UploadUserReviewResponse {
		reviews := getUserReviews(req.UserId)
		if len(reviews) >= 10 {
			reviews = reviews[1:]
		}
		reviews = append(reviews, UserReview{ReviewId: req.ReviewId, Timestamp: req.Timestamp})
		store.Set(req.UserId, reviews)
		return &UploadUserReviewResponse{ReviewId: req.ReviewId}
	}))
	mux.HandleFunc("/ro_read_user_reviews", rpc.Handle(func(req *ReadUserReviewsRequest) *ReadUserReviewsResponse {
		userReviews := getUserReviews(req.UserId)
		reviewIds := make([]string, len(userReviews))
		for i, userReview := range userReviews {
			reviewIds[i] = userReview.ReviewId
		}
		resp := rpc.Invoke[ReadReviewsResponse]("reviewstorage", "ro_read_reviews", ReadReviewsRequest{ReviewIds: reviewIds})
		return &ReadUserReviewsResponse{Reviews: resp.Reviews}
	}))
	rpc.Listen(mux)
}
