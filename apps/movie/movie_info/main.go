package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type MovieInfo struct {
	MovieId string   `json:"movie_id"`
	Info    string   `json:"info"`
	CastIds []string `json:"cast_ids"`
	PlotId  string   `json:"plot_id"`
}

type StoreMovieInfoRequest struct {
	MovieId string   `json:"movie_id"`
	Info    string   `json:"movie_info"`
	CastIds []string `json:"cast_ids"`
	PlotId  string   `json:"plot_id"`
}

type StoreMovieInfoResponse struct {
	MovieId string `json:"movie_id"`
}

type StoreMovieInfosRequest struct {
	Movies []StoreMovieInfoRequest `json:"movies"`
}

type StoreMovieInfosResponse struct {
	Ok bool `json:"ok"`
}

type ReadMovieInfoRequest struct {
	MovieId string `json:"movie_id"`
}

type ReadMovieInfoResponse struct {
	Info MovieInfo `json:"movie_info"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/store_movie_info", rpc.Handle(func(req *StoreMovieInfoRequest) *StoreMovieInfoResponse {
		store.Set(req.MovieId, MovieInfo{
			MovieId: req.MovieId,
			Info:    req.Info,
			CastIds: req.CastIds,
			PlotId:  req.PlotId,
		})
		return &StoreMovieInfoResponse{MovieId: req.MovieId}
	}))
	mux.HandleFunc("/store_movie_infos", rpc.Handle(func(req *StoreMovieInfosRequest) *StoreMovieInfosResponse {
		kvs := make(map[string]any, len(req.Movies))
		for _, movie := range req.Movies {
			kvs[movie.MovieId] = MovieInfo{
				MovieId: movie.MovieId,
				Info:    movie.Info,
				CastIds: movie.CastIds,
				PlotId:  movie.PlotId,
			}
		}
		if len(kvs) > 0 {
			store.SetBulk(kvs)
		}
		return &StoreMovieInfosResponse{Ok: true}
	}))
	mux.HandleFunc("/ro_read_movie_info", rpc.Handle(func(req *ReadMovieInfoRequest) *ReadMovieInfoResponse {
		info, err := store.Get[MovieInfo](req.MovieId)
		if err != nil {
			panic(err)
		}
		return &ReadMovieInfoResponse{Info: info}
	}))
	rpc.Listen(mux)
}
