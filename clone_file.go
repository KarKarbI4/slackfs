package main

import (
	"context"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

// CloneFunc is called when a clone file is opened, with the generated ID.
type CloneFunc func(ctx context.Context, id string)

// CloneFile generates a new random ID on every open and calls onClone
// to create a corresponding request context directory.
type CloneFile struct {
	fs.Inode
	onClone CloneFunc
}

var _ = (fs.NodeOpener)((*CloneFile)(nil))
var _ = (fs.NodeGetattrer)((*CloneFile)(nil))

func (f *CloneFile) Open(ctx context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {
	id := randomID()
	if f.onClone != nil {
		f.onClone(ctx, id)
	}
	return &cloneHandle{id: id}, fuse.FOPEN_DIRECT_IO, 0
}

func (f *CloneFile) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0444
	out.Size = 9 // 8 char ID + newline
	setOwner(out)
	return 0
}

type cloneHandle struct {
	id string
}

var _ = (fs.FileReader)((*cloneHandle)(nil))

func (h *cloneHandle) Read(ctx context.Context, dest []byte, off int64) (fuse.ReadResult, syscall.Errno) {
	content := []byte(h.id + "\n")
	if off >= int64(len(content)) {
		return fuse.ReadResultData(nil), 0
	}
	return fuse.ReadResultData(content[off:]), 0
}
