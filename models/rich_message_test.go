package models

import (
	"encoding/json"
	"testing"
)

func TestRichMessageUnmarshalKeepsUnknownBlocks(t *testing.T) {
	src := `{"blocks":[{"type":"future","value":{"x":1}}],"is_rtl":true}`

	var msg RichMessage
	if err := json.Unmarshal([]byte(src), &msg); err != nil {
		t.Fatal(err)
	}

	if !msg.IsRTL {
		t.Fatal("is_rtl was not decoded")
	}
	if len(msg.Blocks) != 1 {
		t.Fatalf("unexpected blocks count %d", len(msg.Blocks))
	}
	if string(msg.Blocks[0]) != `{"type":"future","value":{"x":1}}` {
		t.Fatalf("unexpected block %s", msg.Blocks[0])
	}
}

func TestInputRichMessageContentImplementsInputMessageContent(t *testing.T) {
	var _ InputMessageContent = InputRichMessageContent{}
}
