package main

import (
	"math"
	"net/http"
	"strconv"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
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

type SetCurrencySupportRequest struct {
	Currency Currency `json:"currency"`
}

type SetCurrencySupportResponse struct {
	Ok bool `json:"ok"`
}

type ConvertCurrencyRequest struct {
	Amount     Money  `json:"amount"`
	ToCurrency string `json:"to_currency"`
}

type ConvertCurrencyResponse struct {
	Amount Money `json:"amount"`
}

type GetSupportedCurrenciesRequest struct{}

type GetSupportedCurrenciesResponse struct {
	Currencies []Currency `json:"currencies"`
}

type InitCurrencyRequest struct {
	Currencies []Currency `json:"currencies"`
}

type InitCurrencyResponse struct {
	Ok string `json:"ok"`
}

func carry(units, nanos float64) (float64, float64) {
	fractionSize := math.Pow(10, 9)
	nanos += fractionSize
	outUnits := math.Floor(units) + math.Floor(nanos/fractionSize)
	outNanos := float64(int64(math.Round(nanos)) % int64(fractionSize))
	return outUnits, outNanos
}

func setCurrency(currency Currency) bool {
	store.Set(currency.CurrencyCode, currency)
	return true
}

func initCurrencies(currencies []Currency) {
	codes := make([]string, len(currencies))
	for i, currency := range currencies {
		codes[i] = currency.CurrencyCode
		setCurrency(currency)
	}
	store.Set("CURRENCIES", codes)
}

func convertCurrency(amount Money, toCurrency string) Money {
	fromRate, err := store.Get[Currency](amount.Currency)
	if err != nil {
		panic(err)
	}
	fromRate64, err := strconv.ParseFloat(fromRate.Rate, 64)
	if err != nil {
		panic(err)
	}
	eurosUnits, eurosNanos := carry(float64(amount.Units)/fromRate64, float64(amount.Nanos)/fromRate64)
	eurosNanos = math.Round(eurosNanos)

	toRate, err := store.Get[Currency](toCurrency)
	if err != nil {
		panic(err)
	}
	toRate64, err := strconv.ParseFloat(toRate.Rate, 64)
	if err != nil {
		panic(err)
	}
	units, nanos := carry(eurosUnits*toRate64, eurosNanos*toRate64)
	return Money{Currency: toCurrency, Units: int32(math.Floor(units)), Nanos: int64(math.Floor(nanos))}
}

func supportedCurrencies() []Currency {
	keys, err := store.Get[[]string]("CURRENCIES")
	if err != nil {
		panic(err)
	}
	if len(keys) == 0 {
		return []Currency{}
	}
	return store.GetBulkDefault[Currency](keys, Currency{})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/set_currency", rpc.Handle(func(req *SetCurrencySupportRequest) *SetCurrencySupportResponse {
		return &SetCurrencySupportResponse{Ok: setCurrency(req.Currency)}
	}))
	mux.HandleFunc("/init_currencies", rpc.Handle(func(req *InitCurrencyRequest) *InitCurrencyResponse {
		initCurrencies(req.Currencies)
		return &InitCurrencyResponse{Ok: "OK"}
	}))
	mux.HandleFunc("/ro_get_currencies", rpc.Handle(func(_ *GetSupportedCurrenciesRequest) *GetSupportedCurrenciesResponse {
		return &GetSupportedCurrenciesResponse{Currencies: supportedCurrencies()}
	}))
	mux.HandleFunc("/ro_convert_currency", rpc.Handle(func(req *ConvertCurrencyRequest) *ConvertCurrencyResponse {
		return &ConvertCurrencyResponse{Amount: convertCurrency(req.Amount, req.ToCurrency)}
	}))
	rpc.Listen(mux)
}
