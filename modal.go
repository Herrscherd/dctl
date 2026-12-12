package dctl

import (
	"context"
	"fmt"
	"net/http"
	"unicode/utf8"
)

// TextStyle is how a modal text field is typed: one line or a paragraph.
type TextStyle int

// Text field styles, as Discord numbers them.
const (
	TextShort     TextStyle = 1
	TextParagraph TextStyle = 2
)

const (
	maxModalFields      = 5
	maxModalTitle       = 45
	maxModalLabel       = 45
	maxTextInputLength  = 4000
	maxModalPlaceholder = 100
	componentTextInput  = 4
)

// Modal is a popup form the bot opens in answer to an interaction, whose CustomID routes the submission back to the caller.
type Modal struct {
	CustomID string
	Title    string
	Fields   []TextField
}

// TextField is one text input of a [Modal], whose zero Style is [TextShort].
type TextField struct {
	CustomID    string
	Label       string
	Style       TextStyle
	Required    bool
	Placeholder string
	MinLength   int
	MaxLength   int
}

// RespondModal opens modal as the answer to a command or button interaction, and returns [ErrInvalidComponent] before any request when a limit is broken.
func (in *Interactions) RespondModal(ctx context.Context, interactionID, token string, modal Modal) error {
	layout, err := modalLayout(modal)
	if err != nil {
		return err
	}
	return in.rt.Do(ctx, http.MethodPost, "/interactions/"+seg(interactionID)+"/"+seg(token)+"/callback",
		map[string]any{
			fieldType: callbackModal,
			fieldData: map[string]any{fieldCustomID: modal.CustomID, "title": modal.Title, fieldComponents: layout},
		}, nil)
}

func modalLayout(modal Modal) ([]map[string]any, error) {
	if err := checkText("modal title", modal.Title, maxModalTitle); err != nil {
		return nil, err
	}
	if err := checkText("modal custom id", modal.CustomID, maxCustomIDLength); err != nil {
		return nil, err
	}
	if len(modal.Fields) == 0 || len(modal.Fields) > maxModalFields {
		return nil, fmt.Errorf("%w: a modal takes 1 to %d fields, got %d", ErrInvalidComponent, maxModalFields, len(modal.Fields))
	}
	rows := make([]map[string]any, 0, len(modal.Fields))
	for index, field := range modal.Fields {
		input, err := field.encode()
		if err != nil {
			return nil, fmt.Errorf("field %d: %w", index, err)
		}
		rows = append(rows, map[string]any{fieldType: 1, fieldComponents: []map[string]any{input}})
	}
	return rows, nil
}

func (f TextField) encode() (map[string]any, error) {
	if err := checkText("field custom id", f.CustomID, maxCustomIDLength); err != nil {
		return nil, err
	}
	if err := checkText("field label", f.Label, maxModalLabel); err != nil {
		return nil, err
	}
	style := f.Style
	if style == 0 {
		style = TextShort
	}
	if style != TextShort && style != TextParagraph {
		return nil, fmt.Errorf("%w: unknown text style %d", ErrInvalidComponent, f.Style)
	}
	fields := map[string]any{
		fieldType:     componentTextInput,
		fieldCustomID: f.CustomID,
		"style":       int(style),
		fieldLabel:    f.Label,
		"required":    f.Required,
	}
	if f.Placeholder != "" {
		if err := checkText("field placeholder", f.Placeholder, maxModalPlaceholder); err != nil {
			return nil, err
		}
		fields["placeholder"] = f.Placeholder
	}
	if err := checkLengths(f.MinLength, f.MaxLength); err != nil {
		return nil, err
	}
	if f.MinLength > 0 {
		fields["min_length"] = f.MinLength
	}
	if f.MaxLength > 0 {
		fields["max_length"] = f.MaxLength
	}
	return fields, nil
}

func checkLengths(minLength, maxLength int) error {
	if minLength < 0 || minLength > maxTextInputLength || maxLength < 0 || maxLength > maxTextInputLength {
		return fmt.Errorf("%w: field lengths take 0 to %d", ErrInvalidComponent, maxTextInputLength)
	}
	if maxLength > 0 && minLength > maxLength {
		return fmt.Errorf("%w: field min length %d is over its max length %d", ErrInvalidComponent, minLength, maxLength)
	}
	return nil
}

func checkText(what, text string, limit int) error {
	if n := utf8.RuneCountInString(text); n == 0 || n > limit {
		return fmt.Errorf("%w: %s takes 1 to %d characters", ErrInvalidComponent, what, limit)
	}
	return nil
}

// ModalValue returns the text submitted in the field customID and whether that field was present.
func (d InteractionData) ModalValue(customID string) (string, bool) {
	for _, row := range d.Components {
		for _, input := range row.Components {
			if input.CustomID == customID {
				return input.Value, true
			}
		}
	}
	return "", false
}

// ModalRow is one action row of a submitted modal.
type ModalRow struct {
	Components []ModalInput `json:"components"`
}

// ModalInput is one text input of a submitted modal.
type ModalInput struct {
	Type     int    `json:"type"`
	CustomID string `json:"custom_id"`
	Value    string `json:"value"`
}
