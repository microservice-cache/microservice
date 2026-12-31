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

type MovieReview struct {
	ReviewId  string `json:"review_id"`
	Timestamp int64  `json:"timestamp"`
}

type UploadMovieReviewRequest struct {
	MovieId   string `json:"movie_id"`
	ReviewId  string `json:"review_id"`
	Timestamp int64  `json:"timestamp"`
}

type UploadMovieReviewResponse struct {
	ReviewId string `json:"review_id"`
}

type ReadMovieReviewsRequest struct {
	MovieId string `json:"movie_id"`
}

type ReadMovieReviewsResponse struct {
	Reviews []Review `json:"reviews"`
}

type ReadReviewsRequest struct {
	ReviewIds []string `json:"review_ids"`
}

type ReadReviewsResponse struct {
	Reviews []Review `json:"reviews"`
}

func getMovieReviews(movieId string) []MovieReview {
	reviews, err := store.Get[[]MovieReview](movieId)
	if err != nil {
		return []MovieReview{}
	}
	return reviews
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/upload_movie_review", rpc.Handle(func(req *UploadMovieReviewRequest) *UploadMovieReviewResponse {
		reviews := getMovieReviews(req.MovieId)
		if len(reviews) >= 10 {
			reviews = reviews[1:]
		}
		reviews = append(reviews, MovieReview{ReviewId: req.ReviewId, Timestamp: req.Timestamp})
		store.Set(req.MovieId, reviews)
		return &UploadMovieReviewResponse{ReviewId: req.ReviewId}
	}))
	mux.HandleFunc("/ro_read_movie_reviews", rpc.Handle(func(req *ReadMovieReviewsRequest) *ReadMovieReviewsResponse {
		movieReviews := getMovieReviews(req.MovieId)
		reviewIds := make([]string, len(movieReviews))
		for i, movieReview := range movieReviews {
			reviewIds[i] = movieReview.ReviewId
		}
		resp := rpc.Invoke[ReadReviewsResponse]("reviewstorage", "ro_read_reviews", ReadReviewsRequest{ReviewIds: reviewIds})
		return &ReadMovieReviewsResponse{Reviews: resp.Reviews}
	}))
	rpc.Listen(mux)
}
