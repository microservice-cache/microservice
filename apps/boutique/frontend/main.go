package main

import (
	"net/http"

	"microservice/pkg/rpc"
)

type Money struct {
	Currency string `json:"currencyCode"`
	Units    int32  `json:"units"`
	Nanos    int64  `json:"nanos"`
}

type Currency struct {
	CurrencyCode string `json:"currencyCode"`
	Rate         string `json:"rate"`
}

type Address struct {
	StreetAddress string `json:"street_address"`
	City          string `json:"city"`
	State         string `json:"state"`
	Country       string `json:"country"`
	ZipCode       int32  `json:"zip_code"`
}

type CartItem struct {
	ProductId string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

type Cart struct {
	UserId string     `json:"user_id"`
	Items  []CartItem `json:"cart"`
}

type Product struct {
	Id          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Picture     string   `json:"picture"`
	PriceUsd    *Money   `json:"priceUSD"`
	Categories  []string `json:"categories"`
}

type CreditCard struct {
	CardNumber      string `json:"card_number"`
	CardType        string `json:"card_type"`
	ExpirationMonth int    `json:"expiration_month"`
	ExpirationYear  int    `json:"expiration_year"`
}

type OrderItem struct {
	Item *CartItem `json:"item"`
	Cost *Money    `json:"cost"`
}

type OrderResult struct {
	OrderId            string      `json:"order_id"`
	ShippingTrackingId string      `json:"shipping_tracking_id"`
	ShippingCost       *Money      `json:"shipping_cost"`
	ShippingAddress    Address     `json:"shipping_address"`
	Items              []OrderItem `json:"items"`
}

type HomeRequest struct {
	Userid      string `json:"user_id"`
	CatalogSize int    `json:"catalog_size"`
}

type HomeResponse struct {
	Products   []Product  `json:"products"`
	UserCart   Cart       `json:"userCart"`
	Currencies []Currency `json:"currencies"`
}

type BrowseProductRequest struct {
	ProductId string `json:"product_id"`
}

type BrowseProductResponse struct {
	Prod Product `json:"prod"`
}

type AddToCartRequest struct {
	UserId    string `json:"user_id"`
	ProductId string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

type AddToCartResponse struct {
	OK bool `json:"ok"`
}

type ViewCartRequest struct {
	UserId string `json:"user_id"`
}

type ViewCartResponse struct {
	C Cart `json:"c"`
}

type CheckoutRequest struct {
	UserId       string     `json:"user_id"`
	UserCurrency string     `json:"user_currency"`
	Address      Address    `json:"address"`
	Email        string     `json:"email"`
	CreditCard   CreditCard `json:"credit_card"`
}

type CheckoutResponse struct {
	Res OrderResult `json:"res"`
}

type GetSupportedCurrenciesRequest struct{}

type GetSupportedCurrenciesResponse struct {
	Currencies []Currency `json:"currencies"`
}

type GetCartRequest struct {
	UserId string `json:"user_id"`
}

type GetCartResponse struct {
	Cart Cart `json:"cart"`
}

type FetchCatalogRequest struct {
	CatalogSize int `json:"catalog_size"`
}

type FetchCatalogResponse struct {
	Catalog []Product `json:"catalog"`
}

type GetProductRequest struct {
	ProductId string `json:"id"`
}

type GetProductResponse struct {
	Product Product `json:"product"`
}

type AddItemRequest struct {
	UserId    string `json:"user_id"`
	ProductId string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

type AddItemResponse struct {
	Ok bool `json:"ok"`
}

type PlaceOrderRequest struct {
	UserId       string     `json:"user_id"`
	UserCurrency string     `json:"user_currency"`
	Address      Address    `json:"address"`
	Email        string     `json:"email"`
	CreditCard   CreditCard `json:"credit_card"`
}

type PlaceOrderResponse struct {
	Order OrderResult `json:"order"`
}

func home(req HomeRequest) HomeResponse {
	currencies := rpc.Invoke[GetSupportedCurrenciesResponse]("currency", "ro_get_currencies", GetSupportedCurrenciesRequest{})
	cart := rpc.Invoke[GetCartResponse]("cart", "ro_get_cart", GetCartRequest{UserId: req.Userid})
	catalog := rpc.Invoke[FetchCatalogResponse]("productcatalog", "ro_fetch_catalog", FetchCatalogRequest{CatalogSize: req.CatalogSize})
	return HomeResponse{Products: catalog.Catalog, UserCart: cart.Cart, Currencies: currencies.Currencies}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/ro_home", rpc.Handle(func(req *HomeRequest) *HomeResponse {
		resp := home(*req)
		return &resp
	}))
	mux.HandleFunc("/ro_browse_product", rpc.Handle(func(req *BrowseProductRequest) *BrowseProductResponse {
		res := rpc.Invoke[GetProductResponse]("productcatalog", "ro_get_product", GetProductRequest{ProductId: req.ProductId})
		return &BrowseProductResponse{Prod: res.Product}
	}))
	mux.HandleFunc("/add_to_cart", rpc.Handle(func(req *AddToCartRequest) *AddToCartResponse {
		res := rpc.Invoke[AddItemResponse]("cart", "add_item", AddItemRequest{
			UserId: req.UserId, ProductId: req.ProductId, Quantity: req.Quantity,
		})
		return &AddToCartResponse{OK: res.Ok}
	}))
	mux.HandleFunc("/ro_view_cart", rpc.Handle(func(req *ViewCartRequest) *ViewCartResponse {
		res := rpc.Invoke[GetCartResponse]("cart", "ro_get_cart", GetCartRequest{UserId: req.UserId})
		return &ViewCartResponse{C: res.Cart}
	}))
	mux.HandleFunc("/checkout", rpc.Handle(func(req *CheckoutRequest) *CheckoutResponse {
		res := rpc.Invoke[PlaceOrderResponse]("checkout", "place_order", PlaceOrderRequest{
			UserId: req.UserId, UserCurrency: req.UserCurrency, Address: req.Address, Email: req.Email, CreditCard: req.CreditCard,
		})
		return &CheckoutResponse{Res: res.Order}
	}))
	rpc.Listen(mux)
}
