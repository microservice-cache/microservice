package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type SGVertex struct {
	UserId    string   `json:"userId"`
	Followers []string `json:"followers"`
	Followees []string `json:"followed"`
}

type InsertUserRequest struct {
	UserId string `json:"user_id"`
}

type GetFollowersRequest struct {
	UserId string `json:"user_id"`
}

type GetFollowersResponse struct {
	Followers []string `json:"followers"`
}

type GetFolloweesRequest struct {
	UserId string `json:"user_id"`
}

type GetFolloweesResponse struct {
	Followees []string `json:"followees"`
}

type FollowRequest struct {
	FollowerId string `json:"follower_id"`
	FolloweeId string `json:"followee_id"`
}

type FollowManyRequest struct {
	UserId      string   `json:"user_id"`
	FollowerIds []string `json:"follower_ids"`
	FolloweeIds []string `json:"followee_ids"`
}

func getVertex(userId string) (SGVertex, error) {
	return store.Get[SGVertex](userId)
}

func getFollowers(userId string) []string {
	sg, err := getVertex(userId)
	if err != nil {
		panic(err)
	}
	return sg.Followers
}

func getFollowees(userId string) []string {
	sg, err := getVertex(userId)
	if err != nil {
		panic(err)
	}
	return sg.Followees
}

func follow(followerId, followeeId string) {
	sg, err := getVertex(followerId)
	if err != nil {
		sg = SGVertex{UserId: followerId, Followers: []string{}, Followees: []string{}}
	}
	sg.Followees = append(sg.Followees, followeeId)
	store.Set(followerId, sg)

	sg, err = getVertex(followeeId)
	if err != nil {
		sg = SGVertex{UserId: followeeId, Followers: []string{}, Followees: []string{}}
	}
	sg.Followers = append(sg.Followers, followerId)
	store.Set(followeeId, sg)
}

func followMulti(userId string, followerIds, followeeIds []string) {
	sg := SGVertex{UserId: userId, Followers: followerIds, Followees: followeeIds}
	if len(sg.Followers) >= 10 {
		sg.Followers = sg.Followers[:10]
	}
	if len(sg.Followees) >= 10 {
		sg.Followees = sg.Followees[:10]
	}
	store.Set(userId, sg)
}

func insertUser(userId string) {
	store.Set(userId, SGVertex{Followers: []string{}, Followees: []string{}})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/insert_user", rpc.Handle(func(req *InsertUserRequest) *string {
		insertUser(req.UserId)
		resp := "OK"
		return &resp
	}))
	mux.HandleFunc("/ro_get_followers", rpc.Handle(func(req *GetFollowersRequest) *GetFollowersResponse {
		return &GetFollowersResponse{Followers: getFollowers(req.UserId)}
	}))
	mux.HandleFunc("/ro_get_followees", rpc.Handle(func(req *GetFolloweesRequest) *GetFolloweesResponse {
		return &GetFolloweesResponse{Followees: getFollowees(req.UserId)}
	}))
	mux.HandleFunc("/follow", rpc.Handle(func(req *FollowRequest) *string {
		follow(req.FollowerId, req.FolloweeId)
		resp := "OK"
		return &resp
	}))
	mux.HandleFunc("/follow_multi", rpc.Handle(func(req *FollowManyRequest) *string {
		followMulti(req.UserId, req.FollowerIds, req.FolloweeIds)
		resp := "OK"
		return &resp
	}))
	rpc.Listen(mux)
}
