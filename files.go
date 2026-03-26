package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/slack-go/slack"
)

type FilesRequest struct {
	Count   int    `json:"count"`
	Page    int    `json:"page"`
	User    string `json:"user"`
	Channel string `json:"channel"`
	Types   string `json:"types"`
}

type FileEntry struct {
	Name string
	File *slack.File `sf:"file.json"`
}

func filesResource() Resource {
	return DeclareResource(ResourceDef[slack.File, FilesRequest, FileEntry]{
		Name:        "files",
		Description: "shared files",
		Fetch: func(ctx context.Context, client *SlackClient, req *FilesRequest) ([]slack.File, pagination, error) {
			count := req.Count
			if count == 0 {
				count = 20
			}
			page := req.Page
			if page == 0 {
				page = 1
			}

			params := slack.GetFilesParameters{
				User:    req.User,
				Channel: req.Channel,
				Types:   req.Types,
				Count:   count,
				Page:    page,
			}

			logRequest("GetFiles", params)
			files, paging, err := client.api.GetFilesContext(ctx, params)
			if err != nil {
				return nil, pagination{}, err
			}
			logResponse("GetFiles", fmt.Sprintf("%d files", len(files)))

			pag := pagination{}
			if paging != nil && paging.Page < paging.Pages {
				pag.next = strconv.Itoa(paging.Page + 1)
			}

			return files, pag, nil
		},
		Entry: func(f slack.File, client *SlackClient) FileEntry {
			name := f.Name
			if name == "" {
				name = f.ID
			}
			return FileEntry{
				Name: name,
				File: &f,
			}
		},
	})
}
