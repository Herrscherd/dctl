# dctl

**Discord REST API (v10) client for Go.** Dependency-free: standard library only,
enforced by a test that fails on any non-stdlib import.

No gateway websocket, no event loop, no CLI. Every call is an on-demand HTTP
request.

```sh
go env -w GOPRIVATE=github.com/Herrscherd/*
go get github.com/Herrscherd/dctl
```

```go
c := dctl.New(token, defaultChannelID)

msg, _ := c.Messages().Send(ctx, "", "deploy finished") // "" => default channel
msgs, _ := c.Messages().Read(ctx, "", 20, "")           // oldest-first
```

## Resources

| Accessor | Operations |
|---|---|
| `Messages()` | `Send` `SendFiles` `Reply` `ReplyFiles` `Read` `Get` `Edit` `Delete` `LastMessageAt` |
| `Channels()` | `List` `Get` `Type` `Create` `CreateUnder` `Rename` `Update` `Delete` `Ensure` `EnsureUnder` `Archive` |
| `Guilds()` | `List` `Sole` |
| `Members()` | `List` `Get` `Kick` `Ban` |
| `Self()` | `Get` `Application` `ApplicationCommands` `SetDescription` `SetNickname` `SetImages` `BannerImage` `Permissions` |
| `Roles()` | `List` `Create` `Update` `Delete` `Assign` `Unassign` |
| `Threads()` | `Start` `StartPrivate` `AddMember` `CreateForum` `ForumPost` `ActiveThreads` `Archive` `Unarchive` `Lock` `Unlock` |
| `Pins()` | `List` `Pin` `Unpin` |
| `Reactions()` | `Add` `Remove` |
| `Permissions()` | `Set` `Remove` |
| `Webhooks()` | `Create` `List` `Delete` `Execute` |
| `Components()` | `SendSelectMenu` `SendButtons` `Ack` |
| `Interactions()` | `Register` `RegisterCommands` `List` `Create` `Edit` `Delete` `Registry` `Respond` `RespondModal` `Defer` `RespondAutocomplete` `EditResponse` `UpsertStatusMessage` `AppID` |

## Defaults, and what `""` means

A channel-scoped operation accepts `""` for the configured default channel.

A guild-scoped one accepts `""` for the bot's sole guild, or for the guild pinned
by `WithGuild`, which a bot in several servers needs. `CreateUnder` and
`EnsureUnder` need neither: they read the guild off the parent category.

## Buttons and modals

`Components().SendButtons` posts rows of buttons. A button takes a `CustomID`
that routes the click back to the caller, except a `ButtonLink` button, which
takes a `URL` instead. A row holds at most five buttons, and a message at most
five rows.

`Interactions().RespondModal` answers an interaction with a popup form of up to
five text fields. The submission comes back as an interaction of type
`InteractionModalSubmit`, and `Data.ModalValue(fieldID)` reads the text of each
field.

A layout that breaks Discord's limits returns `ErrInvalidComponent` without a
request.

## Threads and pins

`Threads().ActiveThreads` lists the unarchived threads of a guild, optionally
kept to the threads opened in one channel. `Archive`, `Unarchive`, `Lock` and
`Unlock` act on one thread and return `ErrNotThread` for any other channel, so
a thread verb never archives a plain channel.

`Pins()` lists a channel's pinned messages, and pins or unpins one message.

## Attachments

`SendFiles` and `ReplyFiles` take a `[]File`, each with the filename Discord
shows, an `io.Reader` for its bytes, a content type and an optional description
(the alt text). The message goes out as `multipart/form-data`: a `payload_json`
part holding the message, then one `files[n]` part per file.

```go
msg, err := c.Messages().SendFiles(ctx, "", "chart", []dctl.File{{
	Name:        "chart.png",
	Content:     bytes.NewReader(png),
	ContentType: "image/png",
	Description: "weekly load",
}})
```

A message takes at most ten files. More returns `ErrTooManyFiles` without a
request. A file with no content, or whose name is empty or holds a control
character, returns `ErrInvalidFile` without a request. Each reader is read once,
before the first attempt, and the whole message is held in memory, so a rate
limited upload is replayed with the same bytes. The filename is sent as it is,
quoted, in the `filename` parameter of the part.

## Configuration

Nothing is read from the environment. Pass the token explicitly.

Without a token, `Enabled()` is false and every call returns `ErrDisabled`.

`WithHTTPClient` overrides the default 15 s client.

## Slash commands

`NewCommand(...).With(dctl.String(...), dctl.Sub(...))` builds a typed command.

`c.Interactions().Registry()` owns `Add`, `Sync` (which diffs against Discord and
creates, edits or deletes), plus `Dispatch` and `DispatchAutocomplete`.

Commands are registered on the default guild, which is instant but covers one
server. `WithGlobalCommands` registers them on the application instead, which
reaches every server the bot is in and takes up to an hour to propagate.

`Interaction.UserID()` is who invoked it, read from `member.user` in a guild and
from `user` in a DM. Read either field alone and permission checks see an empty
id in the other context.

`Interaction.Locale` is the invoking user's language, as a `Locale` value. dctl
passes Discord's value through unvalidated, so an unknown code is kept as is.
Discord sends it on every interaction except PING.

`Command.Loc` and `Option.Loc` publish `name_localizations` and
`description_localizations` (the description only on slash commands, which have
one), and `Choice.Loc` publishes the choice's `name_localizations`. Only the
entries you set are sent, and an empty map is omitted.

## Escaping and secrets

Path segments are percent-escaped, and queries are built with `url.Values`.

`Webhook.Token` and `Interaction.Token` are `Secret`: they print as `[REDACTED]`
in logs and JSON, and `.Reveal()` reads the value.

## License

MIT
