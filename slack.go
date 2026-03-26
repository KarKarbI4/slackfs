package main

import (
	"encoding/json"
	"log"

	"github.com/slack-go/slack"
)

type SlackClient struct {
	api *slack.Client
}

func NewSlackClient(cfg *AuthConfig) *SlackClient {
	return &SlackClient{
		api: slack.New(cfg.Token),
	}
}

func logRequest(name string, req any) {
	if data, err := json.Marshal(req); err == nil {
		log.Printf("> %s %s", name, data)
	}
}

func logResponse(name string, summary string) {
	log.Printf("< %s %s", name, summary)
}
