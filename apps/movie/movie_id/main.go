package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type RegisterMovieIdRequest struct {
	Title   string `json:"title"`
	MovieId string `json:"movie_id"`
}

type RegisterMovieIdResponse struct {
	Ok string `json:"ok"`
}

type RegisterMovieIdsRequest struct {
	Movies []RegisterMovieIdRequest `json:"movies"`
}

type RegisterMovieIdsResponse struct {
	Ok bool `json:"ok"`
}

type GetMovieIdRequest struct {
	Title string `json:"title"`
}

type GetMovieIdResponse struct {
	MovieId string `json:"movie_id"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/register_movie_id", rpc.Handle(func(req *RegisterMovieIdRequest) *RegisterMovieIdResponse {
		store.Set(req.Title, req.MovieId)
		return &RegisterMovieIdResponse{Ok: "OK"}
	}))
	mux.HandleFunc("/register_movie_ids", rpc.Handle(func(req *RegisterMovieIdsRequest) *RegisterMovieIdsResponse {
		kvs := make(map[string]any, len(req.Movies))
		for _, movie := range req.Movies {
			kvs[movie.Title] = movie.MovieId
		}
		if len(kvs) > 0 {
			store.SetBulk(kvs)
		}
		return &RegisterMovieIdsResponse{Ok: true}
	}))
	mux.HandleFunc("/ro_get_movie_id", rpc.Handle(func(req *GetMovieIdRequest) *GetMovieIdResponse {
		movieId, err := store.Get[string](req.Title)
		if err != nil {
			panic(err)
		}
		return &GetMovieIdResponse{MovieId: movieId}
	}))
	rpc.Listen(mux)
}
