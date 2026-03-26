package main

import (
	"fmt"
	"reflect"
	"strings"
)

func rootReadme() string {
	return `# Slack FUSE

Slack API exposed as a filesystem. Each directory represents a
queryable resource using clone/ctl files.

## Quick start

    cd channels           # or users, search, files
    cd $(cat clone)       # create a request context
    echo "" > ctl         # query with defaults
    ls                    # see results
    echo next > cursor    # load next page
    rmdir ../<id>         # clean up when done

## Entities

- channels/    — Conversations (channels, DMs, groups). Each channel contains messages/.
- users/       — Workspace members.
- search/      — Search messages (requires xoxp- user token).
- files/       — Shared files.

## How it works

1. Enter a resource directory (e.g. channels/).
2. Read clone to create a request context: cd $(cat clone)
3. Write parameters to ctl (ini format) to trigger the query.
4. Results appear as subdirectories with JSON files.
5. Write "next" or "prev" to cursor to paginate.
6. rmdir the request context when done.

## Direct lookup

Find a channel by ID or name (single API call, no pagination needed):

` + "```" + `ini
channel = C046E8WV3QU
` + "```" + `

` + "```" + `ini
channel = help_mp3
` + "```" + `

Find a user by ID:

` + "```" + `ini
user = U097YMLKY
` + "```" + `

## ctl format

` + "```" + `ini
limit = 100
types = public_channel,private_channel
exclude_archived = true
` + "```" + `
`
}

func dirReadme(name, description string) string {
	return fmt.Sprintf(`# %s

Query %s.

## Usage

1. Read the clone file: id=$(cat clone)
2. Use the request context: cd $id (or: cd $(cat clone))
3. Write parameters to ctl to query.
4. Clean up when done: rmdir $id
`, name, description)
}

func reqReadme(name, description string) string {
	return fmt.Sprintf(`# %s query

Write parameters to the ctl file to query %s.
`, name, description)
}

// requestReadme generates ctl parameter and pagination docs by reflecting on R.
func requestReadme[R any]() string {
	var b strings.Builder
	t := reflect.TypeFor[R]()

	var params []string
	var hasCursor, hasPage bool

	for f := range t.Fields() {
		tag := fieldTag(f)
		switch tag {
		case "cursor":
			hasCursor = true
		case "page":
			hasPage = true
		case "":
			// skip
		default:
			params = append(params, tag)
		}
	}

	b.WriteString("## ctl parameters\n\n")
	for _, p := range params {
		fmt.Fprintf(&b, "- **%s**\n", p)
	}
	b.WriteString("\n")

	if hasCursor || hasPage {
		b.WriteString("## Pagination\n\n")
		b.WriteString("After the first query, a `cursor` file appears.\n")
		if hasCursor {
			b.WriteString("Write `next` to load more results.\n")
		}
		if hasPage {
			b.WriteString("Write `next` to load the next page.\n")
		}
		b.WriteString("Previous results are kept.\n")
	}

	return b.String()
}

// entryReadme generates result structure and field docs by reflecting on D.
func entryReadme[D any]() string {
	t := reflect.TypeFor[D]()
	var b strings.Builder
	var fileFields []reflect.StructField

	b.WriteString("## Result structure\n\n")
	b.WriteString("Each result directory contains:\n")
	for f := range t.Fields() {
		tag := f.Tag.Get("sf")
		if tag == "" {
			continue
		}
		if f.Type == reflect.PointerTo(resourceType) {
			fmt.Fprintf(&b, "- %s/ — nested resource (clone/ctl)\n", tag)
		} else {
			fmt.Fprintf(&b, "- %s\n", tag)
			fileFields = append(fileFields, f)
		}
	}
	b.WriteString("\n")

	for _, f := range fileFields {
		ft := f.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		b.WriteString(structFields(ft, f.Tag.Get("sf")))
		b.WriteString("\n")
	}

	return b.String()
}

// structFields generates a markdown field reference from a reflect.Type.
func structFields(t reflect.Type, jsonFile string) string {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "## Fields (%s)\n\n", jsonFile)
	for f := range t.Fields() {
		tag := f.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if name == "" {
			continue
		}
		b.WriteString("- **")
		b.WriteString(name)
		b.WriteString("** (")
		b.WriteString(jsonTypeName(f.Type))
		b.WriteString(")\n")
	}
	return b.String()
}

func jsonTypeName(t reflect.Type) string {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "integer"
	case reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Slice:
		return "array"
	case reflect.Map:
		return "object"
	case reflect.Struct:
		return "object"
	default:
		return t.Kind().String()
	}
}
