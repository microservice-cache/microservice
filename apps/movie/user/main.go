package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type User struct {
	UserId   string `json:"user_id"`
	Username string `json:"username"`
	Password []byte `json:"password"`
	Salt     string `json:"salt"`
}

type RegisterUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterUserResponse struct {
	Ok bool `json:"ok"`
}

type RegisterUsersRequest struct {
	Users []RegisterUserRequest `json:"users"`
}

type RegisterUsersResponse struct {
	Ok bool `json:"ok"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type GetUserIdRequest struct {
	Username string `json:"username"`
}

type GetUserIdResponse struct {
	UserId string `json:"user_id"`
}

func newID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf[:])
}

func hash(str string) []byte {
	sum := sha256.Sum256([]byte(str))
	return sum[:]
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/register_user", rpc.Handle(func(req *RegisterUserRequest) *RegisterUserResponse {
		salt := newID()
		user := User{
			UserId:   newID(),
			Username: req.Username,
			Password: hash(req.Password + salt),
			Salt:     salt,
		}
		store.Set(req.Username, user)
		return &RegisterUserResponse{Ok: true}
	}))
	mux.HandleFunc("/register_users", rpc.Handle(func(req *RegisterUsersRequest) *RegisterUsersResponse {
		kvs := make(map[string]any, len(req.Users))
		for _, item := range req.Users {
			salt := newID()
			kvs[item.Username] = User{
				UserId:   newID(),
				Username: item.Username,
				Password: hash(item.Password + salt),
				Salt:     salt,
			}
		}
		if len(kvs) > 0 {
			store.SetBulk(kvs)
		}
		return &RegisterUsersResponse{Ok: true}
	}))
	mux.HandleFunc("/login", rpc.Handle(func(req *LoginRequest) *LoginResponse {
		user, err := store.Get[User](req.Username)
		if err != nil {
			panic(err)
		}
		token := "NOT-OK"
		if bytes.Equal(hash(req.Password+user.Salt), user.Password) {
			token = "OK"
		}
		return &LoginResponse{Token: token}
	}))
	mux.HandleFunc("/ro_get_user_id", rpc.Handle(func(req *GetUserIdRequest) *GetUserIdResponse {
		user, err := store.Get[User](req.Username)
		if err != nil {
			panic(err)
		}
		return &GetUserIdResponse{UserId: user.UserId}
	}))
	rpc.Listen(mux)
}
