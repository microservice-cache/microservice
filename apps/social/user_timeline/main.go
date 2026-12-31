package main

import (
	"net/http"

	"microservice/pkg/rpc"
	"microservice/pkg/store"
)

type Post struct {
	PostId    string `json:"post_id,omitempty"`
	Timestamp int64  `json:"timestamp,omitempty"`
	Text      string `json:"text"`
	CreatorId string `json:"creator_id"`
}

type ReadUserTimelineRequest struct {
	UserId string `json:"user_id"`
}

type ReadUserTimelineResponse struct {
	Posts []Post `json:"posts"`
}

type WriteUserTimelineRequest struct {
	UserId  string   `json:"user_id"`
	PostIds []string `json:"post_ids"`
}

type ReadPostsRequest struct {
	PostIds []string `json:"post_ids"`
}

type ReadPostsResponse struct {
	Posts []Post `json:"posts"`
}

func readUserTimeline(userId string) []Post {
	postIds, err := store.Get[[]string](userId)
	if err != nil {
		return []Post{}
	}
	resp := rpc.Invoke[ReadPostsResponse]("poststorage", "ro_read_posts", ReadPostsRequest{PostIds: postIds})
	return resp.Posts
}

func writeUserTimeline(userId string, newPostIds []string) {
	postIds, err := store.Get[[]string](userId)
	if err != nil {
		postIds = []string{}
	}
	if len(postIds) >= 10 {
		postIds = postIds[1:]
	}
	postIds = append(postIds, newPostIds...)
	store.Set(userId, postIds)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/ro_read_user_timeline", rpc.Handle(func(req *ReadUserTimelineRequest) *ReadUserTimelineResponse {
		return &ReadUserTimelineResponse{Posts: readUserTimeline(req.UserId)}
	}))
	mux.HandleFunc("/write_user_timeline", rpc.Handle(func(req *WriteUserTimelineRequest) *string {
		writeUserTimeline(req.UserId, req.PostIds)
		resp := "OK"
		return &resp
	}))
	rpc.Listen(mux)
}
