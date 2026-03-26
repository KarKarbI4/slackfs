package main

import (
	"context"
	"fmt"

	"github.com/slack-go/slack"
)

type UsersRequest struct {
	User   string `json:"user"`
	Limit  int    `json:"limit"`
	Cursor string `json:"cursor"`
}

type UserEntry struct {
	Name string
	User *slack.User `sf:"user.json"`
}

func usersResource() Resource {
	return DeclareResource(ResourceDef[slack.User, UsersRequest, UserEntry]{
		Name:        "users",
		Description: "workspace members",
		Fetch: func(ctx context.Context, client *SlackClient, req *UsersRequest) ([]slack.User, pagination, error) {
			if req.User != "" {
				logRequest("GetUserInfo", map[string]string{"user": req.User})
				user, err := client.api.GetUserInfoContext(ctx, req.User)
				if err != nil {
					return nil, pagination{}, err
				}
				logResponse("GetUserInfo", user.Name)
				return []slack.User{*user}, pagination{}, nil
			}

			limit := req.Limit
			if limit == 0 {
				limit = 100
			}

			var opts []slack.GetUsersOption
			opts = append(opts, slack.GetUsersOptionLimit(limit))
			if req.Cursor != "" {
				opts = append(opts, slack.GetUsersOptionCursor(req.Cursor))
			}

			logRequest("GetUsers", map[string]any{"limit": limit, "cursor": req.Cursor})
			p := client.api.GetUsersPaginated(opts...)
			p, err := p.Next(ctx)
			if err != nil {
				return nil, pagination{}, err
			}
			logResponse("GetUsers", fmt.Sprintf("%d users", len(p.Users)))

			pag := pagination{}
			if p.Cursor != "" {
				pag.next = p.Cursor
			}

			return p.Users, pag, nil
		},
		Entry: func(user slack.User, client *SlackClient) UserEntry {
			name := user.Name
			if name == "" {
				name = user.ID
			}
			return UserEntry{
				Name: name,
				User: &user,
			}
		},
	})
}
