package main

import (
	"context"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
)

// Root is the root directory of the filesystem.
type Root struct {
	fs.Inode
	client *SlackClient
}

var _ = (fs.NodeOnAdder)((*Root)(nil))

func (r *Root) OnAdd(ctx context.Context) {
	readme := r.NewPersistentInode(ctx, &StaticFile{content: []byte(rootReadme())}, fs.StableAttr{Mode: syscall.S_IFREG})
	r.AddChild("CLAUDE.md", readme, true)

	addResourceDir(&r.Inode, "channels", r.client, channelsResource())
	addResourceDir(&r.Inode, "users", r.client, usersResource())
	addResourceDir(&r.Inode, "search", r.client, searchResource())
	addResourceDir(&r.Inode, "files", r.client, filesResource())
}
