#!/bin/bash
set -e
MNT="/opt/slack-fuse/mnt"

reserved='^(ctl|cursor|CLAUDE\.md|ERROR\.md)$'

# Query a resource: clone → ctl → return context dir path
# resource can be relative (channels) or absolute (/opt/slack-fuse/mnt/...)
query() {
    local resource="$1" params="$2"
    local base="$resource"
    case "$resource" in
        /*) ;;  # already absolute
        *)  base="$MNT/$resource" ;;
    esac
    local id=$(cat "$base/clone")
    local dir="$base/$id"
    if [ -n "$params" ]; then
        printf "%s" "$params" > "$dir/ctl"
    else
        printf "" > "$dir/ctl"
    fi
    # Check for errors
    if [ -f "$dir/ERROR.md" ]; then
        cat "$dir/ERROR.md" >&2
        return 1
    fi
    echo "$dir"
}

# List entry dirs (skip reserved names)
entries() {
    ls "$1" 2>/dev/null | grep -v -E "$reserved"
}

# First entry dir name
first_entry() {
    entries "$1" | head -1
}

case "$1" in
  channel)
    dir=$(query channels "channel = $2")
    name=$(first_entry "$dir")
    [ -n "$name" ] && cat "$dir/$name/channel.json"
    ;;

  messages)
    channel="$2"
    limit="${3:-5}"
    ch_dir=$(query channels "channel = $channel")
    ch_name=$(first_entry "$ch_dir")
    msg_dir=$(query "$ch_dir/$ch_name/messages" "limit = $limit")
    for name in $(entries "$msg_dir"); do
        cat "$msg_dir/$name/message.json"
        echo "---"
    done
    ;;

  thread)
    channel="$2"
    ts="$3"
    limit="${4:-50}"
    ch_dir=$(query channels "channel = $channel")
    ch_name=$(first_entry "$ch_dir")
    msg_dir=$(query "$ch_dir/$ch_name/messages" "limit = 1\nlatest = $ts\noldest = $ts")
    ts_dir=$(first_entry "$msg_dir")
    if [ ! -d "$msg_dir/$ts_dir/thread" ]; then
        echo "No thread on this message" >&2
        exit 1
    fi
    thr_dir=$(query "$msg_dir/$ts_dir/thread" "limit = $limit")
    for name in $(entries "$thr_dir"); do
        cat "$thr_dir/$name/message.json"
        echo "---"
    done
    ;;

  user)
    dir=$(query users "user = $2")
    name=$(first_entry "$dir")
    [ -n "$name" ] && cat "$dir/$name/user.json"
    ;;

  search)
    query_text="$2"
    count="${3:-10}"
    dir=$(query search "query = $query_text\ncount = $count")
    for name in $(entries "$dir"); do
        cat "$dir/$name/message.json"
        echo "---"
    done
    ;;

  files)
    shift
    params=""
    while [ $# -gt 0 ]; do
        case "$1" in
            --channel) params="${params}channel = $2\n"; shift 2 ;;
            --user)    params="${params}user = $2\n"; shift 2 ;;
            --types)   params="${params}types = $2\n"; shift 2 ;;
            --count)   params="${params}count = $2\n"; shift 2 ;;
            *)         shift ;;
        esac
    done
    dir=$(query files "$params")
    for name in $(entries "$dir"); do
        cat "$dir/$name/file.json"
        echo "---"
    done
    ;;

  *)
    cat <<'EOF'
Usage: sf <command> [args]

Commands:
  channel <name|ID>              Get channel info
  messages <channel> [limit]     Get messages (default: 5)
  thread <channel> <ts> [limit]  Get thread replies
  user <ID>                      Get user info
  search <query> [count]         Search messages
  files [--channel X] [--user X] List files
EOF
    ;;
esac
