package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type CastInfo struct {
	CastId string `json:"cast_id"`
	Name   string `json:"name"`
	Info   string `json:"info"`
}

type StoreCastInfoRequest struct {
	CastId string `json:"cast_id"`
	Name   string `json:"name"`
	Info   string `json:"info"`
}

type StoreCastInfoResponse struct {
	CastId string `json:"cast_id"`
}

type StoreCastInfosRequest struct {
	Casts []StoreCastInfoRequest `json:"casts"`
}

type StoreCastInfosResponse struct {
	Ok bool `json:"ok"`
}

type ReadCastInfosRequest struct {
	CastIds []string `json:"cast_ids"`
}

type ReadCastInfosResponse struct {
	Infos []CastInfo `json:"cast_infos"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/store_cast_info", rpc.Handle(func(req *StoreCastInfoRequest) *StoreCastInfoResponse {
		store.Set(req.CastId, CastInfo{CastId: req.CastId, Name: req.Name, Info: req.Info})
		return &StoreCastInfoResponse{CastId: req.CastId}
	}))
	mux.HandleFunc("/store_cast_infos", rpc.Handle(func(req *StoreCastInfosRequest) *StoreCastInfosResponse {
		kvs := make(map[string]any, len(req.Casts))
		for _, cast := range req.Casts {
			kvs[cast.CastId] = CastInfo{CastId: cast.CastId, Name: cast.Name, Info: cast.Info}
		}
		if len(kvs) > 0 {
			store.SetBulk(kvs)
		}
		return &StoreCastInfosResponse{Ok: true}
	}))
	mux.HandleFunc("/ro_read_cast_infos", rpc.Handle(func(req *ReadCastInfosRequest) *ReadCastInfosResponse {
		infos := []CastInfo{}
		if len(req.CastIds) > 0 {
			infos = store.GetBulkDefault[CastInfo](req.CastIds, CastInfo{})
		}
		return &ReadCastInfosResponse{Infos: infos}
	}))
	rpc.Listen(mux)
}
