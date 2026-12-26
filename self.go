package dctl

import (
	"context"
	"net/http"

	"github.com/Herrscherd/dctl/internal/transport"
)

// Self reads and edits the bot account itself: its profile, its application,
// its nickname and the commands it registered.
type Self struct {
	rt  transport.Doer
	def *defaults
}

// SelfUser is the bot's own user account.
type SelfUser struct {
	ID         string `json:"id"`
	Username   string `json:"username"`
	GlobalName string `json:"global_name"`
	Avatar     string `json:"avatar"`
	Banner     string `json:"banner"`
}

// Application is the bot's Discord application. Flags are the application
// flags, read with the intent methods such as [Application.MessageContentGranted].
type Application struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Flags       int    `json:"flags"`
}

const (
	appFlagPresence              = 1 << 12
	appFlagPresenceLimited       = 1 << 13
	appFlagGuildMembers          = 1 << 14
	appFlagGuildMembersLimited   = 1 << 15
	appFlagMessageContent        = 1 << 18
	appFlagMessageContentLimited = 1 << 19
)

// MessageContentGranted reports whether the Message Content intent is granted.
func (a Application) MessageContentGranted() bool {
	return a.Flags&(appFlagMessageContent|appFlagMessageContentLimited) != 0
}

// ServerMembersGranted reports whether the Server Members intent is granted.
func (a Application) ServerMembersGranted() bool {
	return a.Flags&(appFlagGuildMembers|appFlagGuildMembersLimited) != 0
}

// PresenceGranted reports whether the Presence intent is granted.
func (a Application) PresenceGranted() bool {
	return a.Flags&(appFlagPresence|appFlagPresenceLimited) != 0
}

// CommandScopes are the slash commands registered on the application, globally
// and on one server.
type CommandScopes struct {
	Global []RegisteredCommand
	Guild  []RegisteredCommand
}

// Get returns the bot's own user account.
func (s *Self) Get(ctx context.Context) (*SelfUser, error) {
	var user SelfUser
	if err := s.rt.Do(ctx, http.MethodGet, "/users/@me", nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// Application returns the bot's Discord application.
func (s *Self) Application(ctx context.Context) (*Application, error) {
	var app Application
	if err := s.rt.Do(ctx, http.MethodGet, "/applications/@me", nil, &app); err != nil {
		return nil, err
	}
	return &app, nil
}

// SetDescription replaces the application description. An empty text clears it.
func (s *Self) SetDescription(ctx context.Context, text string) error {
	return s.rt.Do(ctx, http.MethodPatch, "/applications/@me", map[string]any{"description": text}, nil)
}

// SetNickname sets the bot's nickname on a server. An empty nickname clears it.
// The server is resolved as in [Members.Get].
func (s *Self) SetNickname(ctx context.Context, guildID, nickname string) error {
	gid, err := s.def.resolveGuild(ctx, guildID)
	if err != nil {
		return err
	}
	return s.rt.Do(ctx, http.MethodPatch, "/guilds/"+seg(gid)+"/members/@me",
		map[string]any{"nick": nullIfEmpty(nickname)}, nil)
}

// ApplicationCommands lists the slash commands registered globally and on the
// given server. The server is resolved as in [Members.Get].
func (s *Self) ApplicationCommands(ctx context.Context, guildID string) (CommandScopes, error) {
	appID, err := s.def.appIDOnce(ctx)
	if err != nil {
		return CommandScopes{}, err
	}
	gid, err := s.def.resolveGuild(ctx, guildID)
	if err != nil {
		return CommandScopes{}, err
	}
	base := "/applications/" + seg(appID)
	global, err := s.listCommands(ctx, base+"/commands")
	if err != nil {
		return CommandScopes{}, err
	}
	guild, err := s.listCommands(ctx, base+"/guilds/"+seg(gid)+"/commands")
	if err != nil {
		return CommandScopes{}, err
	}
	return CommandScopes{Global: global, Guild: guild}, nil
}

func (s *Self) listCommands(ctx context.Context, path string) ([]RegisteredCommand, error) {
	var commands []RegisteredCommand
	if err := s.rt.Do(ctx, http.MethodGet, path, nil, &commands); err != nil {
		return nil, err
	}
	return commands, nil
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
