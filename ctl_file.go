package main

import (
	"context"
	"sync"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

// CtlFlushFunc is called when a ctl file is closed after being written to.
type CtlFlushFunc func(ctx context.Context, data []byte) syscall.Errno

// CtlFile is a writable control file. Written data is buffered and
// passed to the flush callback when the file handle is closed.
// Reading returns the last successfully written content.
type CtlFile struct {
	fs.Inode
	onFlush CtlFlushFunc

	mu      sync.RWMutex
	content []byte
}

var _ = (fs.NodeOpener)((*CtlFile)(nil))
var _ = (fs.NodeGetattrer)((*CtlFile)(nil))
var _ = (fs.NodeSetattrer)((*CtlFile)(nil))

func (f *CtlFile) Open(ctx context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {
	return &ctlHandle{file: f}, fuse.FOPEN_DIRECT_IO, 0
}

func (f *CtlFile) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0644
	f.mu.RLock()
	out.Size = uint64(len(f.content))
	f.mu.RUnlock()
	setOwner(out)
	return 0
}

func (f *CtlFile) Setattr(ctx context.Context, fh fs.FileHandle, in *fuse.SetAttrIn, out *fuse.AttrOut) syscall.Errno {
	if h, ok := fh.(*ctlHandle); ok {
		if size, ok := in.GetSize(); ok {
			if size == 0 {
				h.buf = h.buf[:0]
			} else if size < uint64(len(h.buf)) {
				h.buf = h.buf[:size]
			}
		}
	}
	out.Mode = 0644
	setOwner(out)
	return 0
}

type ctlHandle struct {
	file  *CtlFile
	buf   []byte
	dirty bool
}

var _ = (fs.FileReader)((*ctlHandle)(nil))
var _ = (fs.FileWriter)((*ctlHandle)(nil))
var _ = (fs.FileFsyncer)((*ctlHandle)(nil))
var _ = (fs.FileFlusher)((*ctlHandle)(nil))

func (h *ctlHandle) Read(ctx context.Context, dest []byte, off int64) (fuse.ReadResult, syscall.Errno) {
	h.file.mu.RLock()
	content := h.file.content
	h.file.mu.RUnlock()
	if off >= int64(len(content)) {
		return fuse.ReadResultData(nil), 0
	}
	return fuse.ReadResultData(content[off:]), 0
}

func (h *ctlHandle) Write(ctx context.Context, data []byte, off int64) (uint32, syscall.Errno) {
	if off == 0 {
		h.buf = append([]byte{}, data...)
	} else {
		if int64(len(h.buf)) < off {
			h.buf = append(h.buf, make([]byte, off-int64(len(h.buf)))...)
		}
		h.buf = append(h.buf[:off], data...)
	}
	h.dirty = true
	return uint32(len(data)), 0
}

func (h *ctlHandle) Fsync(ctx context.Context, flags uint32) syscall.Errno {
	return 0
}

func (h *ctlHandle) Flush(ctx context.Context) syscall.Errno {
	if !h.dirty {
		return 0
	}
	errno := h.file.onFlush(ctx, h.buf)
	if errno == 0 {
		h.file.mu.Lock()
		h.file.content = append([]byte{}, h.buf...)
		h.file.mu.Unlock()
	}
	return errno
}
