package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type Post struct {
	PostId    string `json:"post_id,omitempty"`
	Timestamp int64  `json:"timestamp,omitempty"`
	Text      string `json:"text"`
	CreatorId string `json:"creator_id"`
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

type ReadPostRequest struct {
	PostId string `json:"post_id"`
}

type ReadPostResponse struct {
	Post Post `json:"post"`
}

type ReadPostsRequest struct {
	PostIds []string `json:"post_ids"`
}

type ReadPostsResponse struct {
	Posts []Post `json:"posts"`
}

func newPostID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf[:])
}

func storePostMulti(creatorId, text string, number int) []string {
	posts := make(map[string]any, number)
	postIds := make([]string, number)
	now := time.Now().Unix()
	for i := 0; i < number; i++ {
		postId := newPostID()
		posts[postId] = Post{
			PostId:    postId,
			CreatorId: creatorId,
			Text:      text,
			Timestamp: now,
		}
		postIds[i] = postId
	}
	store.SetBulk(posts)
	return postIds
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/store_post", rpc.Handle(func(req *StorePostRequest) *StorePostResponse {
		postIds := storePostMulti(req.CreatorId, req.Text, 1)
		return &StorePostResponse{PostId: postIds[0]}
	}))
	mux.HandleFunc("/store_post_multi", rpc.Handle(func(req *StorePostMultiRequest) *StorePostMultiResponse {
		return &StorePostMultiResponse{PostIds: storePostMulti(req.CreatorId, req.Text, req.Number)}
	}))
	mux.HandleFunc("/ro_read_post", rpc.Handle(func(req *ReadPostRequest) *ReadPostResponse {
		post, err := store.Get[Post](req.PostId)
		if err != nil {
			panic(err)
		}
		return &ReadPostResponse{Post: post}
	}))
	mux.HandleFunc("/ro_read_posts", rpc.Handle(func(req *ReadPostsRequest) *ReadPostsResponse {
		posts, err := store.GetBulk[Post](req.PostIds)
		if err != nil {
			panic(err)
		}
		return &ReadPostsResponse{Posts: posts}
	}))
	rpc.Listen(mux)
}
