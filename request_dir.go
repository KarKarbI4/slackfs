package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
)

// ResourceRequestDir is a FUSE request context directory.
// Writing to ctl triggers a query; writing "next" or "prev" to cursor paginates.
type ResourceRequestDir struct {
	fs.Inode
	client   *SlackClient
	resource Resource
	ctlData  []byte
	pag      pagination
}

var _ = (fs.NodeOnAdder)((*ResourceRequestDir)(nil))

func (d *ResourceRequestDir) OnAdd(ctx context.Context) {
	ctl := d.NewPersistentInode(ctx, &CtlFile{onFlush: d.handleCtl}, fs.StableAttr{Mode: syscall.S_IFREG})
	d.AddChild("ctl", ctl, true)

	if d.resource.ReqReadme != "" {
		readme := d.NewPersistentInode(ctx, &StaticFile{content: []byte(d.resource.ReqReadme)}, fs.StableAttr{Mode: syscall.S_IFREG})
		d.AddChild("CLAUDE.md", readme, true)
	}
}

func (d *ResourceRequestDir) handleCtl(ctx context.Context, data []byte) syscall.Errno {
	d.clearEntries()
	d.clearError()
	d.ctlData = append([]byte{}, data...)

	pag, err := d.resource.fetch(ctx, d.client, d, data, "")
	if err != nil {
		log.Printf("fetch: %v", err)
		d.setError(ctx, err)
		return syscall.EIO
	}

	d.pag = pag
	d.ensureCursorFile(ctx)
	return 0
}

func (d *ResourceRequestDir) handleCursor(ctx context.Context, data []byte) syscall.Errno {
	cmd := strings.TrimSpace(string(data))

	var cursor string
	switch cmd {
	case "next":
		if d.pag.next == "" {
			return 0
		}
		cursor = d.pag.next
	case "prev":
		if d.pag.prev == "" {
			return 0
		}
		cursor = d.pag.prev
	default:
		return syscall.EINVAL
	}

	pag, err := d.resource.fetch(ctx, d.client, d, d.ctlData, cursor)
	if err != nil {
		log.Printf("fetch (%s): %v", cmd, err)
		d.setError(ctx, err)
		return syscall.EIO
	}

	d.clearError()
	d.pag = pag
	return 0
}

func (d *ResourceRequestDir) ensureCursorFile(ctx context.Context) {
	if d.GetChild("cursor") != nil {
		return
	}
	cursor := d.NewPersistentInode(ctx, &CtlFile{onFlush: d.handleCursor}, fs.StableAttr{Mode: syscall.S_IFREG})
	d.AddChild("cursor", cursor, true)
}

func (d *ResourceRequestDir) setError(ctx context.Context, err error) {
	d.clearError()
	content := fmt.Sprintf("# Error\n\n%v\n", err)
	errFile := d.NewPersistentInode(ctx, &StaticFile{content: []byte(content)}, fs.StableAttr{Mode: syscall.S_IFREG})
	d.AddChild("ERROR.md", errFile, true)
}

func (d *ResourceRequestDir) clearError() {
	if child := d.GetChild("ERROR.md"); child != nil {
		d.RmChild("ERROR.md")
	}
}

func (d *ResourceRequestDir) clearEntries() {
	for name, child := range d.Children() {
		if !reservedNames[name] {
			d.RmChild(name)
			child.RmAllChildren()
		}
	}
}
