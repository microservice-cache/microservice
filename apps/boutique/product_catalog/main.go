package main

import (
	"net/http"
	"strings"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

const catalogLimit = 1000

type Money struct {
	Currency string `json:"currencyCode"`
	Units    int32  `json:"units"`
	Nanos    int64  `json:"nanos"`
}

type Product struct {
	Id          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Picture     string   `json:"picture"`
	PriceUsd    *Money   `json:"priceUSD"`
	Categories  []string `json:"categories"`
}

type AddProductRequest struct {
	Product Product `json:"product"`
}

type AddProductResponse struct {
	ProductId string `json:"product_id"`
}

type AddProductsRequest struct {
	Products []Product `json:"products"`
}

type AddProductsResponse struct {
	OK string `json:"ok"`
}

type GetProductRequest struct {
	ProductId string `json:"id"`
}

type GetProductResponse struct {
	Product Product `json:"product"`
}

type SearchProductsRequest struct {
	Query string `json:"name"`
}

type SearchProductsResponse struct {
	Products []Product `json:"products"`
}

type FetchCatalogRequest struct {
	CatalogSize int `json:"catalog_size"`
}

type FetchCatalogResponse struct {
	Catalog []Product `json:"catalog"`
}

func catalogKeys() []string {
	keys, err := store.Get[[]string]("KEYS")
	if err != nil {
		return []string{}
	}
	return keys
}

func addProduct(product Product) string {
	keys := append(catalogKeys(), product.Id)
	store.Set("KEYS", keys)
	store.Set(product.Id, product)
	return product.Id
}

func addProducts(products []Product) {
	keys := catalogKeys()
	if len(keys) < catalogLimit {
		rest := catalogLimit - len(keys)
		if len(products) < rest {
			rest = len(products)
		}
		for i := 0; i < rest; i++ {
			keys = append(keys, products[i].Id)
		}
		store.Set("KEYS", keys)
	}
	productMap := make(map[string]any, len(products))
	for _, product := range products {
		productMap[product.Id] = product
	}
	store.SetBulk(productMap)
}

func getProduct(id string) Product {
	product, err := store.Get[Product](id)
	if err != nil {
		panic(err)
	}
	return product
}

func searchProducts(name string) []Product {
	products := make([]Product, 0)
	query := strings.ToLower(name)
	for _, id := range catalogKeys() {
		product := getProduct(id)
		if strings.Contains(strings.ToLower(product.Name), query) {
			products = append(products, product)
		}
	}
	return products
}

func fetchCatalog(catalogSize int) []Product {
	keys := catalogKeys()
	if catalogSize < len(keys) {
		keys = keys[:catalogSize]
	}
	if len(keys) == 0 {
		return []Product{}
	}
	return store.GetBulkDefault[Product](keys, Product{})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/add_product", rpc.Handle(func(req *AddProductRequest) *AddProductResponse {
		return &AddProductResponse{ProductId: addProduct(req.Product)}
	}))
	mux.HandleFunc("/add_products", rpc.Handle(func(req *AddProductsRequest) *AddProductsResponse {
		addProducts(req.Products)
		return &AddProductsResponse{OK: "OK"}
	}))
	mux.HandleFunc("/ro_get_product", rpc.Handle(func(req *GetProductRequest) *GetProductResponse {
		return &GetProductResponse{Product: getProduct(req.ProductId)}
	}))
	mux.HandleFunc("/ro_search_products", rpc.Handle(func(req *SearchProductsRequest) *SearchProductsResponse {
		return &SearchProductsResponse{Products: searchProducts(req.Query)}
	}))
	mux.HandleFunc("/ro_fetch_catalog", rpc.Handle(func(req *FetchCatalogRequest) *FetchCatalogResponse {
		return &FetchCatalogResponse{Catalog: fetchCatalog(req.CatalogSize)}
	}))
	rpc.Listen(mux)
}
