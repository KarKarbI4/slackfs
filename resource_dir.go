package main

import (
	"context"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
)

// ResourceDir is a FUSE directory containing a clone file.
// Reading clone creates a new ResourceRequestDir for querying the resource.
type ResourceDir struct {
	fs.Inode
	client   *SlackClient
	resource Resource
}

var _ = (fs.NodeOnAdder)((*ResourceDir)(nil))
var _ = (fs.NodeRmdirer)((*ResourceDir)(nil))

func (d *ResourceDir) OnAdd(ctx context.Context) {
	clone := d.NewPersistentInode(ctx, &CloneFile{onClone: d.createContext}, fs.StableAttr{Mode: syscall.S_IFREG})
	d.AddChild("clone", clone, true)

	if d.resource.DirReadme != "" {
		readme := d.NewPersistentInode(ctx, &StaticFile{content: []byte(d.resource.DirReadme)}, fs.StableAttr{Mode: syscall.S_IFREG})
		d.AddChild("CLAUDE.md", readme, true)
	}
}

func (d *ResourceDir) Rmdir(ctx context.Context, name string) syscall.Errno {
	if name == "clone" || name == "CLAUDE.md" {
		return syscall.EPERM
	}
	child := d.GetChild(name)
	if child == nil {
		return syscall.ENOENT
	}
	child.RmAllChildren()
	d.RmChild(name)
	return 0
}

func (d *ResourceDir) createContext(ctx context.Context, id string) {
	reqDir := &ResourceRequestDir{
		client:   d.client,
		resource: d.resource,
	}
	child := d.NewPersistentInode(ctx, reqDir, fs.StableAttr{Mode: syscall.S_IFDIR})
	d.AddChild(id, child, true)
}
