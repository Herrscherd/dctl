package dctl

const (
	maxOptionText              = 100
	componentStringSelect      = 3
	callbackUpdateMessage      = 7
	callbackChannelMessage     = 4
	callbackDeferredMessage    = 5
	callbackAutocompleteResult = 8
	callbackModal              = 9
	maxAutocompleteChoices     = 25
	maxAttachments             = 10
	flagEphemeral              = 1 << 6
	fieldArchived              = "archived"
	fieldAttachments           = "attachments"
	fieldCustomID              = "custom_id"
	fieldFailIfNotExists       = "fail_if_not_exists"
	fieldLabel                 = "label"
	fieldMessageID             = "message_id"
	fieldComponents            = "components"
	fieldContent               = "content"
	fieldData                  = "data"
	fieldName                  = "name"
	fieldType                  = "type"
	fieldValue                 = "value"
)
