# slack-fuse

Slack API exposed as a FUSE filesystem using Plan 9-style clone/ctl files.

## Build & run

```bash
go1.26.1 build && ./slack-fuse <mountpoint> [--debug]
```

## Auth

Create `~/.slack-fuse/auth`:

```ini
token = xoxb-...
```

Use `xoxp-` user token for search.

## Filesystem structure

```
/channels/    → conversations.list
  <name>/
    channel.json
    messages/   → conversations.history
      <ts>/
        message.json
        thread/   → conversations.replies
          <ts>/
            message.json

/users/       → users.list
  <name>/
    user.json

/search/      → search.messages (requires xoxp- token)
  <channel_ts>/
    message.json

/files/       → files.list
  <name>/
    file.json
```

## How it works

1. `cd channels/` (or users/, search/, files/)
2. `cd $(cat clone)` — create a request context
3. Write parameters to `ctl` (ini format): `echo "limit = 10" > ctl`
4. `ls` — see results as directories with JSON files
5. `echo next > cursor` — paginate
6. `rmdir ../<id>` — clean up

## ctl format

```ini
limit = 100
types = public_channel,private_channel
exclude_archived = true
```

## Declaring resources

Use `DeclareResource[E, R, D]()` with:
- `E` — SDK entry type (e.g. `slack.Channel`)
- `R` — request struct with `json` tags (e.g. `ChannelsRequest`)
- `D` — entry definition struct with `sf` tags (e.g. `ChannelEntry`)

Entry definition tags:
- `sf:"file.json"` on struct pointer → creates JSON file
- `sf:"dirname"` on `*Resource` → creates nested resource directory
- `Name string` field (no tag) → directory name
