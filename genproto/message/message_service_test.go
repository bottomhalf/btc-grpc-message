package message

import (
	"encoding/json"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestWsEventRequest_CamelCaseAndProtoRoundTrip(t *testing.T) {
	req := &WsEventRequest{
		Event:   "send_message",
		Payload: []byte(`{"content":"hi"}`),
		UserId:  "BOT00035",
	}

	wire, err := proto.Marshal(req)
	if err != nil {
		t.Fatalf("proto.Marshal failed: %v", err)
	}
	var decoded WsEventRequest
	if err := proto.Unmarshal(wire, &decoded); err != nil {
		t.Fatalf("proto.Unmarshal failed: %v", err)
	}
	if decoded.GetUserId() != "BOT00035" {
		t.Fatalf("expected BOT00035, got %q", decoded.GetUserId())
	}

	stdJSON, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if !strings.Contains(string(stdJSON), `"userId":"BOT00035"`) {
		t.Fatalf("expected camelCase userId in std JSON, got %s", stdJSON)
	}

	pJSON, err := protojson.Marshal(req)
	if err != nil {
		t.Fatalf("protojson.Marshal failed: %v", err)
	}
	if !strings.Contains(string(pJSON), `"userId"`) {
		t.Fatalf("expected camelCase userId in protojson, got %s", pJSON)
	}
}
