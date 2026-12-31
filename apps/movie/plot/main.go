package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type WritePlotRequest struct {
	PlotId string `json:"plot_id"`
	Plot   string `json:"plot"`
}

type WritePlotResponse struct {
	PlotId string `json:"plot_id"`
}

type WritePlotsRequest struct {
	Plots []WritePlotRequest `json:"plots"`
}

type WritePlotsResponse struct {
	Ok bool `json:"ok"`
}

type ReadPlotRequest struct {
	PlotId string `json:"plot_id"`
}

type ReadPlotResponse struct {
	Plot string `json:"plot"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/write_plot", rpc.Handle(func(req *WritePlotRequest) *WritePlotResponse {
		store.Set(req.PlotId, req.Plot)
		return &WritePlotResponse{PlotId: req.PlotId}
	}))
	mux.HandleFunc("/write_plots", rpc.Handle(func(req *WritePlotsRequest) *WritePlotsResponse {
		kvs := make(map[string]any, len(req.Plots))
		for _, plot := range req.Plots {
			kvs[plot.PlotId] = plot.Plot
		}
		if len(kvs) > 0 {
			store.SetBulk(kvs)
		}
		return &WritePlotsResponse{Ok: true}
	}))
	mux.HandleFunc("/ro_read_plot", rpc.Handle(func(req *ReadPlotRequest) *ReadPlotResponse {
		plot, err := store.Get[string](req.PlotId)
		if err != nil {
			panic(err)
		}
		return &ReadPlotResponse{Plot: plot}
	}))
	rpc.Listen(mux)
}
