package main

import (
	"net/http"

	"microservice/pkg/rpc"
)

type MovieInfo struct {
	MovieId string   `json:"movie_id"`
	Info    string   `json:"info"`
	CastIds []string `json:"cast_ids"`
	PlotId  string   `json:"plot_id"`
}

type CastInfo struct {
	CastId string `json:"cast_id"`
	Name   string `json:"name"`
	Info   string `json:"info"`
}

type Review struct {
	ReviewId  string `json:"review_id"`
	UserId    string `json:"user_id"`
	ReqId     string `json:"req_id"`
	Text      string `json:"text"`
	MovieId   string `json:"movie_id"`
	Rating    int    `json:"rating"`
	Timestamp int64  `json:"timestamp"`
}

type Page struct {
	MovieInfo MovieInfo  `json:"movie_info"`
	Reviews   []Review   `json:"reviews"`
	CastInfos []CastInfo `json:"cast_infos"`
	Plot      string     `json:"plot"`
}

type ReadPageRequest struct {
	MovieId string `json:"movie_id"`
}

type ReadPageResponse struct {
	Page Page `json:"page"`
}

type ReadMovieInfoRequest struct {
	MovieId string `json:"movie_id"`
}

type ReadMovieInfoResponse struct {
	Info MovieInfo `json:"movie_info"`
}

type ReadCastInfosRequest struct {
	CastIds []string `json:"cast_ids"`
}

type ReadCastInfosResponse struct {
	Infos []CastInfo `json:"cast_infos"`
}

type ReadPlotRequest struct {
	PlotId string `json:"plot_id"`
}

type ReadPlotResponse struct {
	Plot string `json:"plot"`
}

type ReadMovieReviewsRequest struct {
	MovieId string `json:"movie_id"`
}

type ReadMovieReviewsResponse struct {
	Reviews []Review `json:"reviews"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/ro_read_page", rpc.Handle(func(req *ReadPageRequest) *ReadPageResponse {
		movieInfo := rpc.Invoke[ReadMovieInfoResponse]("movieinfo", "ro_read_movie_info", ReadMovieInfoRequest{MovieId: req.MovieId}).Info
		castInfos := rpc.Invoke[ReadCastInfosResponse]("castinfo", "ro_read_cast_infos", ReadCastInfosRequest{CastIds: movieInfo.CastIds}).Infos
		plot := rpc.Invoke[ReadPlotResponse]("plot", "ro_read_plot", ReadPlotRequest{PlotId: movieInfo.PlotId}).Plot
		reviews := rpc.Invoke[ReadMovieReviewsResponse]("moviereviews", "ro_read_movie_reviews", ReadMovieReviewsRequest{MovieId: req.MovieId}).Reviews
		return &ReadPageResponse{Page: Page{
			MovieInfo: movieInfo,
			CastInfos: castInfos,
			Plot:      plot,
			Reviews:   reviews,
		}}
	}))
	rpc.Listen(mux)
}
