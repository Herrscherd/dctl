package dctl

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Herrscherd/dctl/internal/transport"
)

// Threads creates threads and forum posts.
type Threads struct {
	rt  transport.Doer
	def *defaults
}

// Start opens a public thread off messageID in channelID.
// auto_archive_duration is set to 1440 minutes (24 h).
func (t *Threads) Start(ctx context.Context, channelID, messageID, name string) (*Channel, error) {
	var channel Channel
	if err := t.rt.Do(ctx, http.MethodPost, "/channels/"+seg(channelID)+"/messages/"+seg(messageID)+"/threads",
		map[string]any{fieldName: name, "auto_archive_duration": autoArchive}, &channel); err != nil {
		return nil, err
	}
	return &channel, nil
}

// StartPrivate opens a private thread in channelID, with no parent message so
// the channel shows no trace of it. Only invited members and moderators holding
// MANAGE_THREADS can see it. Invitable is false, so members cannot pull others
// in. The creating bot is a member; add the humans with AddMember.
func (t *Threads) StartPrivate(ctx context.Context, channelID, name string) (*Channel, error) {
	var channel Channel
	if err := t.rt.Do(ctx, http.MethodPost, "/channels/"+seg(channelID)+"/threads",
		map[string]any{
			fieldName:               name,
			fieldType:               ChannelPrivateThread,
			"invitable":             false,
			"auto_archive_duration": autoArchive,
		}, &channel); err != nil {
		return nil, err
	}
	return &channel, nil
}

// AddMember gives userID access to threadID. A private thread is invisible until
// its members are added, so this is what makes one usable by a person.
func (t *Threads) AddMember(ctx context.Context, threadID, userID string) error {
	return t.rt.Do(ctx, http.MethodPut,
		"/channels/"+seg(threadID)+"/thread-members/"+seg(userID), nil, nil)
}

// CreateForum creates a forum channel named name in guildID (or the sole guild).
func (t *Threads) CreateForum(ctx context.Context, guildID, name string) (*Channel, error) {
	gid, err := t.def.resolveGuild(ctx, guildID)
	if err != nil {
		return nil, err
	}
	var channel Channel
	if err := t.rt.Do(ctx, http.MethodPost, "/guilds/"+seg(gid)+"/channels",
		map[string]any{fieldName: name, fieldType: ChannelForum}, &channel); err != nil {
		return nil, err
	}
	return &channel, nil
}

// ForumPost creates a thread (post) in forum forumID with an initial message.
func (t *Threads) ForumPost(ctx context.Context, forumID, name, content string) (*Channel, error) {
	var channel Channel
	if err := t.rt.Do(ctx, http.MethodPost, "/channels/"+seg(forumID)+"/threads",
		map[string]any{fieldName: name, "message": map[string]any{fieldContent: content}}, &channel); err != nil {
		return nil, err
	}
	return &channel, nil
}

// ActiveThreads lists the unarchived threads of guildID, filtered to the channel parentID when it is set.
func (t *Threads) ActiveThreads(ctx context.Context, guildID, parentID string) ([]Channel, error) {
	gid, err := t.def.resolveGuild(ctx, guildID)
	if err != nil {
		return nil, err
	}
	var listing struct {
		Threads []Channel `json:"threads"`
	}
	if err := t.rt.Do(ctx, http.MethodGet, "/guilds/"+seg(gid)+"/threads/active", nil, &listing); err != nil {
		return nil, err
	}
	if parentID == "" {
		return listing.Threads, nil
	}
	kept := make([]Channel, 0, len(listing.Threads))
	for _, thread := range listing.Threads {
		if thread.ParentID == parentID {
			kept = append(kept, thread)
		}
	}
	return kept, nil
}

// Archive archives threadID and returns [ErrNotThread] for any other channel, so it never deletes one.
func (t *Threads) Archive(ctx context.Context, threadID string) error {
	return t.patchThread(ctx, threadID, map[string]any{fieldArchived: true})
}

// Unarchive reopens threadID and returns [ErrNotThread] for any other channel.
func (t *Threads) Unarchive(ctx context.Context, threadID string) error {
	return t.patchThread(ctx, threadID, map[string]any{fieldArchived: false})
}

// Lock locks threadID so that only members with MANAGE_THREADS can post in it.
func (t *Threads) Lock(ctx context.Context, threadID string) error {
	return t.patchThread(ctx, threadID, map[string]any{"locked": true})
}

// Unlock lifts the lock on threadID.
func (t *Threads) Unlock(ctx context.Context, threadID string) error {
	return t.patchThread(ctx, threadID, map[string]any{"locked": false})
}

func (t *Threads) patchThread(ctx context.Context, threadID string, fields map[string]any) error {
	if threadID == "" {
		return fmt.Errorf("%w: empty thread id", ErrNotThread)
	}
	channels := &Channels{rt: t.rt, def: t.def}
	channel, err := channels.Get(ctx, threadID)
	if err != nil {
		return err
	}
	if !isThread(channel.Type) {
		return fmt.Errorf("%w: %s is type %d", ErrNotThread, threadID, channel.Type)
	}
	return t.rt.Do(ctx, http.MethodPatch, "/channels/"+seg(threadID), fields, nil)
}

const autoArchive = 1440
