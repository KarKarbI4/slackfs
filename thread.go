package main

import (
	"context"
	"fmt"

	"github.com/slack-go/slack"
)

type ThreadRequest struct {
	Limit  int    `json:"limit"`
	Cursor string `json:"cursor"`
}

type ThreadReplyEntry struct {
	Name    string
	Message *slack.Message `sf:"message.json"`
}

func threadResource(channelID, threadTS string) Resource {
	return DeclareResource(ResourceDef[slack.Message, ThreadRequest, ThreadReplyEntry]{
		Name:        "thread",
		Description: "thread replies",
		Fetch: func(ctx context.Context, client *SlackClient, req *ThreadRequest) ([]slack.Message, pagination, error) {
			limit := req.Limit
			if limit == 0 {
				limit = 50
			}

			params := &slack.GetConversationRepliesParameters{
				ChannelID: channelID,
				Timestamp: threadTS,
				Limit:     limit,
				Cursor:    req.Cursor,
			}

			logRequest(fmt.Sprintf("GetConversationReplies %s/%s", channelID, threadTS), params)
			msgs, hasMore, nextCursor, err := client.api.GetConversationRepliesContext(ctx, params)
			if err != nil {
				return nil, pagination{}, err
			}
			logResponse(fmt.Sprintf("GetConversationReplies %s/%s", channelID, threadTS), fmt.Sprintf("%d replies", len(msgs)))

			pag := pagination{}
			if hasMore {
				pag.next = nextCursor
			}

			return msgs, pag, nil
		},
		Entry: func(msg slack.Message, client *SlackClient) ThreadReplyEntry {
			return ThreadReplyEntry{
				Name:    msg.Timestamp,
				Message: &msg,
			}
		},
	})
}
