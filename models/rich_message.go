package models

import "encoding/json"

// InputRichMessage https://core.telegram.org/bots/api#inputrichmessage
//
// Describes a rich message to be sent. Exactly one of HTML or Markdown must be used.
type InputRichMessage struct {
	HTML                string `json:"html,omitempty"`
	Markdown            string `json:"markdown,omitempty"`
	IsRTL               bool   `json:"is_rtl,omitempty"`
	SkipEntityDetection bool   `json:"skip_entity_detection,omitempty"`
}

// RichMessage https://core.telegram.org/bots/api#richmessage
//
// Rich formatted message.
type RichMessage struct {
	Blocks []json.RawMessage `json:"blocks"`
	IsRTL  bool              `json:"is_rtl,omitempty"`
}

// InputRichMessageContent https://core.telegram.org/bots/api#inputrichmessagecontent
//
// Represents the content of a rich message to be sent as the result of an inline query.
type InputRichMessageContent struct {
	RichMessage InputRichMessage `json:"rich_message"`
}

func (InputRichMessageContent) inputMessageContentTag() {}
