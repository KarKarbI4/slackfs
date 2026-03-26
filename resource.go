package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	"syscall"

	"github.com/go-viper/mapstructure/v2"
	"github.com/hanwen/go-fuse/v2/fs"
	"gopkg.in/ini.v1"
)

// Resource describes a queryable API entity that maps to a filesystem directory.
type Resource struct {
	DirReadme string
	ReqReadme string
	fetch     func(ctx context.Context, client *SlackClient, dir *ResourceRequestDir, ctlData []byte, cursor string) (pagination, error)
}

// ResourceDef is the typed definition for a resource.
// E is the entry (response) type, R is the SDK request type, D is the entry definition struct.
//
// Entry definition structs use `sf:"filename"` tags:
//   - On struct pointers: creates a JSON file (nil = skip).
//   - On *Resource: creates a nested resource directory (nil = skip).
//   - Name string field (no tag): used as the entry directory name.
type ResourceDef[E any, R any, D any] struct {
	Name        string // e.g. "channels"
	Description string // e.g. "Slack channels"
	Fetch       func(ctx context.Context, client *SlackClient, req *R) ([]E, pagination, error)
	Entry       func(entry E, client *SlackClient) D
}

// DeclareResource wraps a typed ResourceDef into a Resource.
// Readme content is auto-generated from R (request params) and D (entry structure).
func DeclareResource[E any, R any, D any](def ResourceDef[E, R, D]) Resource {
	return Resource{
		DirReadme: dirReadme(def.Name, def.Description),
		ReqReadme: reqReadme(def.Name, def.Description) + "\n" + requestReadme[R]() + "\n" + entryReadme[D](),
		fetch: func(ctx context.Context, client *SlackClient, dir *ResourceRequestDir, ctlData []byte, cursor string) (pagination, error) {
			req, err := parseCtlInto[R](ctlData)
			if err != nil {
				return pagination{}, err
			}
			if cursor != "" {
				setCursor(req, cursor)
			}
			entries, pag, err := def.Fetch(ctx, client, req)
			if err != nil {
				return pagination{}, err
			}
			for _, entry := range entries {
				d := def.Entry(entry, client)
				name, files, children := processEntry(d)
				if name == "" || dir.GetChild(name) != nil {
					continue
				}
				entryDir := dir.NewPersistentInode(ctx, &fs.Inode{}, fs.StableAttr{Mode: syscall.S_IFDIR})
				for _, f := range files {
					addJSON(entryDir, f.name, f.data)
				}
				for _, c := range children {
					addResourceDir(entryDir, c.name, client, c.resource)
				}
				dir.AddChild(name, entryDir, true)
			}
			return pag, nil
		},
	}
}

// --- Private types ---

type pagination struct {
	next string
	prev string
}

type fileEntry struct {
	name string
	data any
}

type childEntry struct {
	name     string
	resource Resource
}

var resourceType = reflect.TypeFor[Resource]()

var reservedNames = map[string]bool{
	"ctl": true, "cursor": true, "CLAUDE.md": true, "ERROR.md": true,
}

// --- Entry processing ---

// processEntry reflects on an entry definition struct to extract name, files, and children.
func processEntry(d any) (name string, files []fileEntry, children []childEntry) {
	v := reflect.ValueOf(d)
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		fv := v.Field(i)

		if f.Name == "Name" && f.Type.Kind() == reflect.String {
			name = fv.String()
			continue
		}

		tag := f.Tag.Get("sf")
		if tag == "" {
			continue
		}

		if fv.Kind() == reflect.Pointer && fv.IsNil() {
			continue
		}

		if f.Type == reflect.PointerTo(resourceType) {
			children = append(children, childEntry{name: tag, resource: *fv.Interface().(*Resource)})
		} else {
			files = append(files, fileEntry{name: tag, data: fv.Interface()})
		}
	}
	return
}

// --- ctl parsing ---

// parseCtlInto parses ini data into *R via mapstructure.
func parseCtlInto[R any](data []byte) (*R, error) {
	m, err := ctlToMap(data)
	if err != nil {
		return nil, err
	}

	var req R
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		TagName:          detectTagName[R](),
		Result:           &req,
		ErrorUnused:      true,
		WeaklyTypedInput: true,
	})
	if err != nil {
		return nil, fmt.Errorf("create decoder: %w", err)
	}
	if err := decoder.Decode(m); err != nil {
		return nil, fmt.Errorf("decode ctl: %w", err)
	}

	return &req, nil
}

func ctlToMap(data []byte) (map[string]any, error) {
	cfg, err := ini.Load(data)
	if err != nil {
		return nil, err
	}

	m := map[string]any{}

	for _, key := range cfg.Section("").Keys() {
		m[key.Name()] = key.Value()
	}

	for _, sec := range cfg.Sections() {
		if sec.Name() != "DEFAULT" {
			return nil, fmt.Errorf("unknown section: [%s]", sec.Name())
		}
	}

	return m, nil
}

// --- Cursor handling ---

// setCursor sets the pagination cursor on req by finding the appropriate
// field (cursor or page) via reflect.
func setCursor(req any, cursor string) {
	v := reflect.ValueOf(req).Elem()
	t := v.Type()
	for f := range t.Fields() {
		tag := fieldTag(f)
		switch tag {
		case "cursor":
			v.FieldByIndex(f.Index).SetString(cursor)
			return
		case "page":
			page, _ := strconv.Atoi(cursor)
			v.FieldByIndex(f.Index).SetInt(int64(page))
			return
		}
	}
}

// --- Reflect helpers ---

func fieldTag(f reflect.StructField) string {
	for _, tag := range []string{"json", "query"} {
		v := f.Tag.Get(tag)
		if v == "" || v == "-" {
			continue
		}
		name, _, _ := strings.Cut(v, ",")
		if name != "" && name != "-" {
			return name
		}
	}
	return ""
}

func detectTagName[R any]() string {
	t := reflect.TypeFor[R]()
	for f := range t.Fields() {
		if v := f.Tag.Get("json"); v != "" && v != "-" {
			return "json"
		}
		if v := f.Tag.Get("query"); v != "" && v != "-" {
			return "query"
		}
	}
	return "json"
}

// --- FUSE helpers ---

func addJSON(parent *fs.Inode, name string, v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Printf("marshal %s: %v", name, err)
		return
	}
	child := parent.NewPersistentInode(context.Background(), &StaticFile{content: data}, fs.StableAttr{Mode: syscall.S_IFREG})
	parent.AddChild(name, child, true)
}

func addResourceDir(parent *fs.Inode, name string, client *SlackClient, resource Resource) {
	child := parent.NewPersistentInode(context.Background(), &ResourceDir{
		client:   client,
		resource: resource,
	}, fs.StableAttr{Mode: syscall.S_IFDIR})
	parent.AddChild(name, child, true)
}
