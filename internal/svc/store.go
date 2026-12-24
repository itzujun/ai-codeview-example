package svc

import (
	"errors"
	"sync"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrOrderNotFound   = errors.New("order not found")
	ErrSettingNotFound = errors.New("setting not found")
	ErrAddressNotFound = errors.New("address not found")
)

type Address struct {
	City string
}

type User struct {
	Name    string
	Address *Address
	Cart    map[string]int
}

type Order struct {
	Items        []string
	Installments int64
	Done         chan struct{}
}

// Store is an in-memory data source with fixed demo data.
type Store struct {
	Mu       sync.Mutex
	Users    map[int64]*User
	Orders   map[int64]*Order
	Settings map[string]any
	Sales    map[string][]int64
}

func NewStore() *Store {
	return &Store{
		Users: map[int64]*User{
			1: {Name: "Alice", Address: &Address{City: "Singapore"}, Cart: map[string]int{}},
			2: {Name: "Bob"},
		},
		Orders: map[int64]*Order{
			1: {Items: []string{"sku-1", "sku-2"}, Installments: 3, Done: make(chan struct{})},
			2: {Done: make(chan struct{})},
		},
		Settings: map[string]any{
			"currency": "SGD",
			"pageSize": 20,
		},
		Sales: map[string][]int64{
			"2026-12-22": {100, 250, 400},
		},
	}
}
