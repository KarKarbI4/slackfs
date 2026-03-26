package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/slack-go/slack"
)

type SearchRequest struct {
	Query         string `json:"query"`
	Sort          string `json:"sort"`
	SortDirection string `json:"sort_direction"`
	Count         int    `json:"count"`
	Page          int    `json:"page"`
}

type SearchResultEntry struct {
	Name    string
	Message *slack.SearchMessage `sf:"message.json"`
}

func searchResource() Resource {
	return DeclareResource(ResourceDef[slack.SearchMessage, SearchRequest, SearchResultEntry]{
		Name:        "search",
		Description: "message search (requires xoxp- user token)",
		Fetch: func(ctx context.Context, client *SlackClient, req *SearchRequest) ([]slack.SearchMessage, pagination, error) {
			if req.Query == "" {
				return nil, pagination{}, fmt.Errorf("query is required")
			}
			count := req.Count
			if count == 0 {
				count = 20
			}
			page := req.Page
			if page == 0 {
				page = 1
			}

			params := slack.SearchParameters{
				Sort:          req.Sort,
				SortDirection: req.SortDirection,
				Count:         count,
				Page:          page,
			}

			logRequest("SearchMessages", map[string]any{"query": req.Query, "params": params})
			resp, err := client.api.SearchMessagesContext(ctx, req.Query, params)
			if err != nil {
				return nil, pagination{}, err
			}
			logResponse("SearchMessages", fmt.Sprintf("%d matches", len(resp.Matches)))

			pag := pagination{}
			if resp.Paging.Page < resp.Paging.Pages {
				pag.next = strconv.Itoa(resp.Paging.Page + 1)
			}

			return resp.Matches, pag, nil
		},
		Entry: func(msg slack.SearchMessage, client *SlackClient) SearchResultEntry {
			name := msg.Timestamp
			if msg.Channel.Name != "" {
				name = msg.Channel.Name + "_" + msg.Timestamp
			}
			return SearchResultEntry{
				Name:    name,
				Message: &msg,
			}
		},
	})
}
