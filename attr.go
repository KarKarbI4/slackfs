package main

import (
	"os"

	"github.com/hanwen/go-fuse/v2/fuse"
)

var uid = uint32(os.Getuid())
var gid = uint32(os.Getgid())

func setOwner(out *fuse.AttrOut) {
	out.Uid = uid
	out.Gid = gid
}
