package controller

import (
	"testing"
)

func TestBotController_SendTestMessage_Validation(t *testing.T) {
	ctrl := NewBotController(nil)

	tests := []struct {
		name        string
		payload     string
		wantMessage string
	}{
		{
			name:        "empty chat_id",
			payload:     `{"chat_id": "", "message_thread_id": 42}`,
			wantMessage: "测试消息 Chat ID 不能为空",
		},
		{
			name:        "whitespace chat_id",
			payload:     `{"chat_id": "   \t\n  ", "message_thread_id": 42}`,
			wantMessage: "测试消息 Chat ID 不能为空",
		},
		{
			name:        "negative message_thread_id",
			payload:     `{"chat_id": "-1001234567890", "message_thread_id": -1}`,
			wantMessage: "话题 ID 不能为负数",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := decodeControllerResponse(t, ctrl.SendTestMessage(1, tt.payload))
			if resp.Code != -1 {
				t.Fatalf("expected code -1, got %d (%s)", resp.Code, resp.Message)
			}
			if resp.Message != tt.wantMessage {
				t.Errorf("expected message %q, got %q", tt.wantMessage, resp.Message)
			}
		})
	}
}
