package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"microservice/pkg/rpc"
)

const nanosMod = 1000000000

type Money struct {
	Currency string `json:"currencyCode"`
	Units    int32  `json:"units"`
	Nanos    int64  `json:"nanos"`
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
	Id       string `json:"id"`
	PriceUsd *Money `json:"priceUSD"`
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

type GetProductRequest struct {
	ProductId string `json:"id"`
}

type GetProductResponse struct {
	Product Product `json:"product"`
}

type ConvertCurrencyRequest struct {
	Amount     Money  `json:"amount"`
	ToCurrency string `json:"to_currency"`
}

type ConvertCurrencyResponse struct {
	Amount Money `json:"amount"`
}

type GetQuoteRequest struct {
	Items []CartItem `json:"items"`
}

type GetQuoteResponse struct {
	CostUsd Money `json:"cost_usd"`
}

type ChargeRequest struct {
	Amount     Money      `json:"amount"`
	CreditCard CreditCard `json:"credit_cart"`
}

type ChargeResponse struct {
	Uuid  string `json:"uuid"`
	Error string `json:"error"`
}

type ShipOrderRequest struct {
	Address Address    `json:"address"`
	Items   []CartItem `json:"items"`
}

type ShipOrderResponse struct {
	TrackingId string `json:"tracking_id"`
}

func newID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf[:])
}

func sum(l, r Money) Money {
	units := l.Units + r.Units
	nanos := l.Nanos + r.Nanos
	if (units == 0 && nanos == 0) || (units > 0 && nanos >= 0) || (units < 0 && nanos <= 0) {
		units += int32(nanos / nanosMod)
		nanos = nanos % nanosMod
	} else if units > 0 {
		units--
		nanos += nanosMod
	} else {
		units++
		nanos -= nanosMod
	}
	return Money{Units: units, Nanos: nanos, Currency: l.Currency}
}

func multiply(m Money, n uint32) Money {
	out := m
	for n > 1 {
		out = sum(out, m)
		n--
	}
	return out
}

func placeOrder(req PlaceOrderRequest) OrderResult {
	cart := rpc.Invoke[GetCartResponse]("cart", "ro_get_cart", GetCartRequest{UserId: req.UserId}).Cart
	orderItems := make([]OrderItem, len(cart.Items))
	for i, item := range cart.Items {
		product := rpc.Invoke[GetProductResponse]("productcatalog", "ro_get_product", GetProductRequest{ProductId: item.ProductId})
		price := rpc.Invoke[ConvertCurrencyResponse]("currency", "ro_convert_currency", ConvertCurrencyRequest{
			Amount: *product.Product.PriceUsd, ToCurrency: req.UserCurrency,
		})
		itemCopy := item
		cost := price.Amount
		orderItems[i] = OrderItem{Item: &itemCopy, Cost: &cost}
	}

	shippingUSD := rpc.Invoke[GetQuoteResponse]("shipping", "ro_get_quote", GetQuoteRequest{Items: cart.Items}).CostUsd
	shipping := rpc.Invoke[ConvertCurrencyResponse]("currency", "ro_convert_currency", ConvertCurrencyRequest{
		Amount: shippingUSD, ToCurrency: req.UserCurrency,
	}).Amount

	total := Money{Currency: req.UserCurrency}
	total = sum(total, shipping)
	for _, item := range orderItems {
		total = sum(total, multiply(*item.Cost, uint32(item.Item.Quantity)))
	}

	charge := rpc.Invoke[ChargeResponse]("payment", "charge", ChargeRequest{Amount: total, CreditCard: req.CreditCard})
	if charge.Error != "" {
		panic(charge.Error)
	}
	tracking := rpc.Invoke[ShipOrderResponse]("shipping", "ship_order", ShipOrderRequest{Address: req.Address, Items: cart.Items})
	rpc.Invoke[EmptyCartResponse]("cart", "empty_cart", EmptyCartRequest{UserId: req.UserId})

	return OrderResult{
		OrderId:            newID(),
		ShippingTrackingId: tracking.TrackingId,
		ShippingCost:       &shipping,
		ShippingAddress:    req.Address,
		Items:              orderItems,
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/place_order", rpc.Handle(func(req *PlaceOrderRequest) *PlaceOrderResponse {
		return &PlaceOrderResponse{Order: placeOrder(*req)}
	}))
	rpc.Listen(mux)
}
