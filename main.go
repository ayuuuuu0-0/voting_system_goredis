package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

var rdb * redis.Client
var ctx = context.Background()
// context package is a part of Go for managing request scoped values , cancellation and timeout. every redis command requires a context parameter for handling cancellation and timeouts 
// background is used as a starting point for context




func initRedis(){
	// initializing new redis client
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	// REDIS CONNECTION TEST BLOCK
pong, err := rdb.Ping(ctx).Result()
if err != nil {
	log.Fatal("Redis connection faild:", err)
}
log.Println("Connected to redis:", pong)
}

// STRUCT FOR THE POLL

type Poll struct {
	ID        string         `json:"id"`
	Title     string         `json:"title"`
	Options   []string       `json:"options"`
	//here []string was used because multiple options for are needed to be stored with options
}

type VoteRequest struct {
	Option string  `json:"option"`
	UserID string  `json:"user_id"`
}


func main() {
	initRedis()

	r := mux.NewRouter()

	r.HandleFunc("/poll", createPollHandler).Methods("POST")
	// r.HandleFunc("/poll/{id}/vote", voteHandler).Methods("POST")
	// r.HandleFunc("/poll/{uid}/results", getResultHandler).Methods("GET")


	log.Printf("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))

}


func createPollHandler(w http.ResponseWriter, r *http.Request){
	var poll Poll
	// If JSON is invalid, send error response
	if err := json.NewDecoder(r.Body).Decode(&poll); err !=nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return 
	}

	poll.ID = uuid.New().String()
// Hset is the redis Hash set that stores value in the key value pair
// poll:poll.ID is the redis Key name
// go map it represents hash fields and values
	err := rdb.HSet(ctx, "poll:"+poll.ID, map[string]interface{}{
		"title": poll.Title,
		"options": strings.Join(poll.Options, ","),
	}).Err()

	if err != nil{
		http.Error(w, "Failed to create poll", http.StatusInternalServerError)
		return
	}

	// For Initializing the vote counts to 0 for each option

	for _, option := range poll.Options {
		rdb.HSet(ctx, "poll:"+poll.ID+":votes", option, 0)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(poll)


}