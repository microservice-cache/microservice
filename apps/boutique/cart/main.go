package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type CartItem struct {
	ProductId string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

type Cart struct {
	UserId string     `json:"user_id"`
	Items  []CartItem `json:"cart"`
}

type AddItemRequest struct {
	UserId    string `json:"user_id"`
	ProductId string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
}

type AddItemResponse struct {
	Ok bool `json:"ok"`
}

type GetCartRequest struct {
	UserId string `json:"user_id"`
}

type GetCartResponse struct {
	Cart Cart `json:"cart"`
}

type EmptyCartRequest struct {
	UserId string `json:"user_id"`
}

type EmptyCartResponse struct {
	Ok bool `json:"ok"`
}

func getCart(userId string) Cart {
	cart, err := store.Get[Cart](userId)
	if err != nil {
		return Cart{UserId: userId, Items: []CartItem{}}
	}
	return cart
}

func addItem(userId, productId string, quantity int32) bool {
	cart := getCart(userId)
	if len(cart.Items) >= 10 {
		cart.Items = cart.Items[1:]
	}
	cart.Items = append(cart.Items, CartItem{ProductId: productId, Quantity: quantity})
	store.Set(userId, cart)
	return true
}

func emptyCart(userId string) bool {
	cart := getCart(userId)
	cart.Items = []CartItem{}
	store.Set(userId, cart)
	return true
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/add_item", rpc.Handle(func(req *AddItemRequest) *AddItemResponse {
		return &AddItemResponse{Ok: addItem(req.UserId, req.ProductId, req.Quantity)}
	}))
	mux.HandleFunc("/ro_get_cart", rpc.Handle(func(req *GetCartRequest) *GetCartResponse {
		return &GetCartResponse{Cart: getCart(req.UserId)}
	}))
	mux.HandleFunc("/empty_cart", rpc.Handle(func(req *EmptyCartRequest) *EmptyCartResponse {
		return &EmptyCartResponse{Ok: emptyCart(req.UserId)}
	}))
	rpc.Listen(mux)
}
