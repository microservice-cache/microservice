package main

import (
	"math/rand"
	"net/http"

	"microservice/pkg/rpc"
)

type Product struct {
	Id string `json:"id"`
}

type GetRecommendationsRequest struct {
	ProductIds []string `json:"product_ids"`
}

type GetRecommendationsResponse struct {
	ProductIds []string `json:"product_ids"`
}

type FetchCatalogRequest struct {
	CatalogSize int `json:"catalog_size"`
}

type FetchCatalogResponse struct {
	Catalog []Product `json:"catalog"`
}

func contains(ids []string, target string) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}

func recommendations(productIds []string) []string {
	catalog := rpc.Invoke[FetchCatalogResponse]("productcatalog", "ro_fetch_catalog", FetchCatalogRequest{})
	filtered := make([]string, 0, len(catalog.Catalog))
	for _, product := range catalog.Catalog {
		if !contains(productIds, product.Id) {
			filtered = append(filtered, product.Id)
		}
	}
	n := 5
	if len(filtered) < n {
		n = len(filtered)
	}
	if n == 0 {
		return []string{}
	}
	indices := rand.Perm(len(filtered))[:n]
	out := make([]string, n)
	for i, idx := range indices {
		out[i] = filtered[idx]
	}
	return out
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/ro_get_recommendations", rpc.Handle(func(req *GetRecommendationsRequest) *GetRecommendationsResponse {
		return &GetRecommendationsResponse{ProductIds: recommendations(req.ProductIds)}
	}))
	rpc.Listen(mux)
}
