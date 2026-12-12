package dctl

import (
	"context"
	"fmt"
	"net/http"
	"unicode/utf8"
)

// ButtonStyle is the look of a button, where a link button opens a URL instead of calling the bot.
type ButtonStyle int

// Button styles, as Discord numbers them.
const (
	ButtonPrimary   ButtonStyle = 1
	ButtonSecondary ButtonStyle = 2
	ButtonSuccess   ButtonStyle = 3
	ButtonDanger    ButtonStyle = 4
	ButtonLink      ButtonStyle = 5
)

const (
	componentButton   = 2
	maxButtonsPerRow  = 5
	maxComponentRows  = 5
	maxButtonLabel    = 80
	maxCustomIDLength = 100
)

// Button is one clickable button, where a link button (style [ButtonLink]) takes a URL and every other style takes a CustomID.
type Button struct {
	Label    string
	Style    ButtonStyle
	CustomID string
	URL      string
	Disabled bool
}

// SendButtons posts content with rows of buttons, where each inner slice is one row of at most five buttons and returns [ErrInvalidComponent] before any request when a limit is broken.
func (c *Components) SendButtons(ctx context.Context, channelID, replyTo, content string, rows [][]Button) (*Message, error) {
	layout, err := buttonRows(rows)
	if err != nil {
		return nil, err
	}
	channel, err := c.def.resolveChannel(channelID)
	if err != nil {
		return nil, err
	}
	body := map[string]any{
		fieldContent:    content,
		fieldComponents: layout,
	}
	if replyTo != "" {
		body["message_reference"] = map[string]any{fieldMessageID: replyTo, fieldFailIfNotExists: false}
	}
	var msg Message
	if err := c.rt.Do(ctx, http.MethodPost, "/channels/"+seg(channel)+"/messages", body, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func buttonRows(rows [][]Button) ([]map[string]any, error) {
	if len(rows) == 0 || len(rows) > maxComponentRows {
		return nil, fmt.Errorf("%w: a message takes 1 to %d rows, got %d", ErrInvalidComponent, maxComponentRows, len(rows))
	}
	layout := make([]map[string]any, 0, len(rows))
	for index, row := range rows {
		encoded, err := buttonRow(row)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", index, err)
		}
		layout = append(layout, map[string]any{fieldType: 1, fieldComponents: encoded})
	}
	return layout, nil
}

func buttonRow(row []Button) ([]map[string]any, error) {
	if len(row) == 0 || len(row) > maxButtonsPerRow {
		return nil, fmt.Errorf("%w: a row takes 1 to %d buttons, got %d", ErrInvalidComponent, maxButtonsPerRow, len(row))
	}
	encoded := make([]map[string]any, 0, len(row))
	for index, button := range row {
		fields, err := button.encode()
		if err != nil {
			return nil, fmt.Errorf("button %d: %w", index, err)
		}
		encoded = append(encoded, fields)
	}
	return encoded, nil
}

func (b Button) encode() (map[string]any, error) {
	if utf8.RuneCountInString(b.Label) == 0 || utf8.RuneCountInString(b.Label) > maxButtonLabel {
		return nil, fmt.Errorf("%w: a button label takes 1 to %d characters", ErrInvalidComponent, maxButtonLabel)
	}
	fields := map[string]any{fieldType: componentButton, fieldLabel: b.Label, "style": int(b.Style), "disabled": b.Disabled}
	if b.Style == ButtonLink {
		if b.URL == "" || b.CustomID != "" {
			return nil, fmt.Errorf("%w: a link button takes a URL and no custom id", ErrInvalidComponent)
		}
		fields["url"] = b.URL
		return fields, nil
	}
	if b.URL != "" || b.Style < ButtonPrimary || b.Style > ButtonDanger {
		return nil, fmt.Errorf("%w: a button of style %d takes a custom id and no URL", ErrInvalidComponent, b.Style)
	}
	if utf8.RuneCountInString(b.CustomID) == 0 || utf8.RuneCountInString(b.CustomID) > maxCustomIDLength {
		return nil, fmt.Errorf("%w: a custom id takes 1 to %d characters", ErrInvalidComponent, maxCustomIDLength)
	}
	fields["custom_id"] = b.CustomID
	return fields, nil
}
