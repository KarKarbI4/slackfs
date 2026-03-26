package main

import (
	"context"
	"fmt"

	"github.com/slack-go/slack"
)

type ChannelsRequest struct {
	Channel         string `json:"channel"`
	Limit           int    `json:"limit"`
	Types           string `json:"types"`
	ExcludeArchived bool   `json:"exclude_archived"`
	Cursor          string `json:"cursor"`
}

type ChannelEntry struct {
	Name     string
	Channel  *slack.Channel `sf:"channel.json"`
	Messages *Resource      `sf:"messages"`
}

func channelsResource() Resource {
	return DeclareResource(ResourceDef[slack.Channel, ChannelsRequest, ChannelEntry]{
		Name:        "channels",
		Description: "Slack conversations (channels, DMs, groups)",
		Fetch: func(ctx context.Context, client *SlackClient, req *ChannelsRequest) ([]slack.Channel, pagination, error) {
			// Direct lookup by ID or search by name
			if req.Channel != "" {
				if looksLikeID(req.Channel) {
					return fetchChannelByID(ctx, client, req.Channel)
				}
				return fetchChannelByName(ctx, client, req.Channel)
			}

			types := req.Types
			if types == "" {
				types = "public_channel,private_channel"
			}
			limit := req.Limit
			if limit == 0 {
				limit = 100
			}

			params := &slack.GetConversationsParameters{
				Types:           splitTypes(types),
				Limit:           limit,
				ExcludeArchived: req.ExcludeArchived,
				Cursor:          req.Cursor,
			}

			logRequest("GetConversations", params)
			channels, nextCursor, err := client.api.GetConversationsContext(ctx, params)
			if err != nil {
				return nil, pagination{}, err
			}
			logResponse("GetConversations", fmt.Sprintf("%d channels", len(channels)))

			return channels, pagination{next: nextCursor}, nil
		},
		Entry: func(ch slack.Channel, client *SlackClient) ChannelEntry {
			name := ch.Name
			if name == "" {
				name = ch.ID
			}
			msgs := messagesResource(ch.ID)
			return ChannelEntry{
				Name:     name,
				Channel:  &ch,
				Messages: &msgs,
			}
		},
	})
}

func looksLikeID(s string) bool {
	return len(s) > 1 && (s[0] == 'C' || s[0] == 'G' || s[0] == 'D') && s[1] >= '0' && s[1] <= '9'
}

func fetchChannelByID(ctx context.Context, client *SlackClient, channel string) ([]slack.Channel, pagination, error) {
	logRequest("GetConversationInfo", map[string]string{"channel": channel})
	ch, err := client.api.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{
		ChannelID: channel,
	})
	if err != nil {
		return nil, pagination{}, err
	}
	logResponse("GetConversationInfo", ch.Name)
	return []slack.Channel{*ch}, pagination{}, nil
}

func fetchChannelByName(ctx context.Context, client *SlackClient, name string) ([]slack.Channel, pagination, error) {
	logRequest("FindChannelByName", map[string]string{"name": name})
	cursor := ""
	for {
		params := &slack.GetConversationsParameters{
			Types:  []string{"public_channel", "private_channel"},
			Limit:  200,
			Cursor: cursor,
		}
		channels, nextCursor, err := client.api.GetConversationsContext(ctx, params)
		if err != nil {
			return nil, pagination{}, err
		}
		for _, ch := range channels {
			if ch.Name == name {
				logResponse("FindChannelByName", fmt.Sprintf("found %s (%s)", ch.Name, ch.ID))
				return []slack.Channel{ch}, pagination{}, nil
			}
		}
		if nextCursor == "" {
			break
		}
		cursor = nextCursor
	}
	return nil, pagination{}, fmt.Errorf("channel %q not found", name)
}

func splitTypes(s string) []string {
	var types []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			if i > start {
				types = append(types, s[start:i])
			}
			start = i + 1
		}
	}
	return types
}
