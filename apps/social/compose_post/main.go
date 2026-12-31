package main

import (
	"net/http"

	"microservice/pkg/rpc"
)

type ComposePostRequest struct {
	CreatorId string `json:"creator_id"`
	Text      string `json:"text"`
}

type ComposePostMultiRequest struct {
	CreatorId string `json:"creator_id"`
	Text      string `json:"text"`
	Number    int    `json:"number"`
}

type StorePostRequest struct {
	CreatorId string `json:"creator_id"`
	Text      string `json:"text"`
}

type StorePostResponse struct {
	PostId string `json:"post_id"`
}

type StorePostMultiRequest struct {
	CreatorId string `json:"creator_id"`
	Text      string `json:"text"`
	Number    int    `json:"number"`
}

type StorePostMultiResponse struct {
	PostIds []string `json:"post_ids"`
}

type WriteUserTimelineRequest struct {
	UserId  string   `json:"user_id"`
	PostIds []string `json:"post_ids"`
}

type WriteHomeTimelineRequest struct {
	UserId  string   `json:"user_id"`
	PostIds []string `json:"post_ids"`
}

func composePost(creatorId, text string) {
	resp := rpc.Invoke[StorePostResponse]("poststorage", "store_post", StorePostRequest{
		CreatorId: creatorId,
		Text:      text,
	})
	rpc.Invoke[string]("usertimeline", "write_user_timeline", WriteUserTimelineRequest{
		UserId:  creatorId,
		PostIds: []string{resp.PostId},
	})
	rpc.Invoke[string]("hometimeline", "write_home_timeline", WriteHomeTimelineRequest{
		UserId:  creatorId,
		PostIds: []string{resp.PostId},
	})
}

func composeMulti(creatorId, text string, number int) {
	resp := rpc.Invoke[StorePostMultiResponse]("poststorage", "store_post_multi", StorePostMultiRequest{
		CreatorId: creatorId,
		Text:      text,
		Number:    number,
	})
	rpc.Invoke[string]("usertimeline", "write_user_timeline", WriteUserTimelineRequest{
		UserId:  creatorId,
		PostIds: resp.PostIds,
	})
	rpc.Invoke[string]("hometimeline", "write_home_timeline", WriteHomeTimelineRequest{
		UserId:  creatorId,
		PostIds: resp.PostIds,
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/compose_post", rpc.Handle(func(req *ComposePostRequest) *string {
		composePost(req.CreatorId, req.Text)
		resp := "OK"
		return &resp
	}))
	mux.HandleFunc("/compose_post_multi", rpc.Handle(func(req *ComposePostMultiRequest) *string {
		composeMulti(req.CreatorId, req.Text, req.Number)
		resp := "OK"
		return &resp
	}))
	rpc.Listen(mux)
}
