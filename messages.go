package main

import (
	"context"
	"fmt"

	"github.com/slack-go/slack"
)

type MessagesRequest struct {
	Limit  int    `json:"limit"`
	Latest string `json:"latest"`
	Oldest string `json:"oldest"`
	Cursor string `json:"cursor"`
}

type MessageEntry struct {
	Name    string
	Message *slack.Message `sf:"message.json"`
	Thread  *Resource      `sf:"thread"`
}

func messagesResource(channelID string) Resource {
	return DeclareResource(ResourceDef[slack.Message, MessagesRequest, MessageEntry]{
		Name:        "messages",
		Description: "messages in this channel",
		Fetch: func(ctx context.Context, client *SlackClient, req *MessagesRequest) ([]slack.Message, pagination, error) {
			limit := req.Limit
			if limit == 0 {
				limit = 20
			}

			params := &slack.GetConversationHistoryParameters{
				ChannelID: channelID,
				Limit:     limit,
				Latest:    req.Latest,
				Oldest:    req.Oldest,
				Cursor:    req.Cursor,
			}

			logRequest(fmt.Sprintf("GetConversationHistory %s", channelID), params)
			resp, err := client.api.GetConversationHistoryContext(ctx, params)
			if err != nil {
				return nil, pagination{}, err
			}
			logResponse(fmt.Sprintf("GetConversationHistory %s", channelID), fmt.Sprintf("%d messages", len(resp.Messages)))

			pag := pagination{}
			if resp.HasMore {
				pag.next = resp.ResponseMetaData.NextCursor
			}

			return resp.Messages, pag, nil
		},
		Entry: func(msg slack.Message, client *SlackClient) MessageEntry {
			e := MessageEntry{
				Name:    msg.Timestamp,
				Message: &msg,
			}
			if msg.ReplyCount > 0 {
				t := threadResource(channelID, msg.Timestamp)
				e.Thread = &t
			}
			return e
		},
	})
}
