package dctl

import (
	"context"
	"net/http"

	"github.com/Herrscherd/dctl/internal/transport"
)

// Pins pins and unpins messages, and lists a channel's pinned messages.
type Pins struct {
	rt  transport.Doer
	def *defaults
}

// List returns the messages pinned in channelID (or the default channel).
func (p *Pins) List(ctx context.Context, channelID string) ([]Message, error) {
	channel, err := p.def.resolveChannel(channelID)
	if err != nil {
		return nil, err
	}
	var pinned []Message
	if err := p.rt.Do(ctx, http.MethodGet, "/channels/"+seg(channel)+"/pins", nil, &pinned); err != nil {
		return nil, err
	}
	return pinned, nil
}

// Pin pins messageID in channelID (or the default channel).
func (p *Pins) Pin(ctx context.Context, channelID, messageID string) error {
	channel, err := p.def.resolveChannel(channelID)
	if err != nil {
		return err
	}
	return p.rt.Do(ctx, http.MethodPut, "/channels/"+seg(channel)+"/pins/"+seg(messageID), nil, nil)
}

// Unpin removes the pin from messageID in channelID (or the default channel).
func (p *Pins) Unpin(ctx context.Context, channelID, messageID string) error {
	channel, err := p.def.resolveChannel(channelID)
	if err != nil {
		return err
	}
	return p.rt.Do(ctx, http.MethodDelete, "/channels/"+seg(channel)+"/pins/"+seg(messageID), nil, nil)
}
