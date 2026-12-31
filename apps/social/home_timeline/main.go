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

type ReadHomeTimelineRequest struct {
	UserId string `json:"user_id"`
}

type ReadHomeTimelineResponse struct {
	Posts []Post `json:"posts"`
}

type WriteHomeTimelineRequest struct {
	UserId  string   `json:"user_id"`
	PostIds []string `json:"post_ids"`
}

type ReadPostsRequest struct {
	PostIds []string `json:"post_ids"`
}

type ReadPostsResponse struct {
	Posts []Post `json:"posts"`
}

type GetFollowersRequest struct {
	UserId string `json:"user_id"`
}

type GetFollowersResponse struct {
	Followers []string `json:"followers"`
}

func readHomeTimeline(userId string) []Post {
	postIds, err := store.Get[[]string](userId)
	if err != nil {
		return []Post{}
	}
	resp := rpc.Invoke[ReadPostsResponse]("poststorage", "ro_read_posts", ReadPostsRequest{PostIds: postIds})
	return resp.Posts
}

func writeHomeTimeline(creatorId string, newPostIds []string) {
	resp := rpc.Invoke[GetFollowersResponse]("socialgraph", "ro_get_followers", GetFollowersRequest{UserId: creatorId})
	for _, follower := range resp.Followers {
		postIds, err := store.Get[[]string](follower)
		if err != nil {
			postIds = []string{}
		}
		if len(postIds) >= 10 {
			postIds = postIds[1:]
		}
		postIds = append(postIds, newPostIds...)
		store.Set(follower, postIds)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/heartbeat", rpc.Heartbeat)
	mux.HandleFunc("/ro_read_home_timeline", rpc.Handle(func(req *ReadHomeTimelineRequest) *ReadHomeTimelineResponse {
		return &ReadHomeTimelineResponse{Posts: readHomeTimeline(req.UserId)}
	}))
	mux.HandleFunc("/write_home_timeline", rpc.Handle(func(req *WriteHomeTimelineRequest) *string {
		writeHomeTimeline(req.UserId, req.PostIds)
		resp := "OK"
		return &resp
	}))
	rpc.Listen(mux)
}
