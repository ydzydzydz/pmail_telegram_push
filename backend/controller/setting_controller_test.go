package controller

import (
	"encoding/json"
	"testing"

	"github.com/ydzydzydz/pmail_telegram_push/controller/response"
	"github.com/ydzydzydz/pmail_telegram_push/model"
	"github.com/ydzydzydz/pmail_telegram_push/service"
	_ "modernc.org/sqlite"
	"xorm.io/xorm"
)

func newTestSettingController(t *testing.T) (*SettingController, *service.SettingService, func()) {
	t.Helper()
	db, err := xorm.NewEngine("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	db.ShowSQL(false)
	if err := db.Sync2(new(model.PluginTelegramPushSettingModel)); err != nil {
		t.Fatalf("failed to sync schema: %v", err)
	}
	settingSvc := service.NewSettingService(db)
	return NewSettingController(settingSvc), settingSvc, func() {
		db.Close()
	}
}

func decodeControllerResponse(t *testing.T, raw string) response.Response {
	t.Helper()
	var resp response.Response
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("failed to unmarshal response %q: %v", raw, err)
	}
	return resp
}

func TestSettingController_UpdateSetting_MessageThreadID(t *testing.T) {
	ctrl, svc, cleanup := newTestSettingController(t)
	defer cleanup()

	// 1. Update with positive message_thread_id
	resp := decodeControllerResponse(t, ctrl.UpdateSetting(1, `{
		"chat_id": "  -1001234567890  ",
		"message_thread_id": 42,
		"show_content": true,
		"spoiler_content": true,
		"send_attachments": true,
		"disable_link_preview": true
	}`))
	if resp.Code != 0 {
		t.Fatalf("expected code 0, got %d (%s)", resp.Code, resp.Message)
	}

	got, err := svc.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}
	if got.ChatID != "-1001234567890" {
		t.Errorf("expected trimmed ChatID '-1001234567890', got %q", got.ChatID)
	}
	if got.MessageThreadID != 42 {
		t.Errorf("expected MessageThreadID 42, got %d", got.MessageThreadID)
	}

	// 2. Reject negative message_thread_id and keep persisted setting untouched
	resp = decodeControllerResponse(t, ctrl.UpdateSetting(1, `{
		"chat_id": "-1001234567890",
		"message_thread_id": -1,
		"show_content": true,
		"spoiler_content": true,
		"send_attachments": true,
		"disable_link_preview": true
	}`))
	if resp.Code != -1 {
		t.Fatalf("expected code -1 for negative message_thread_id, got %d", resp.Code)
	}
	if resp.Message != "话题 ID 不能为负数" {
		t.Errorf("expected error message '话题 ID 不能为负数', got %q", resp.Message)
	}

	got, err = svc.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting after rejected update failed: %v", err)
	}
	if got.MessageThreadID != 42 {
		t.Errorf("expected persisted MessageThreadID to remain 42, got %d", got.MessageThreadID)
	}

	// 3. Omitted message_thread_id defaults to 0
	resp = decodeControllerResponse(t, ctrl.UpdateSetting(1, `{
		"chat_id": "-1001234567890",
		"show_content": true,
		"spoiler_content": false,
		"send_attachments": true,
		"disable_link_preview": true
	}`))
	if resp.Code != 0 {
		t.Fatalf("expected code 0 for omitted message_thread_id, got %d (%s)", resp.Code, resp.Message)
	}

	got, err = svc.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting after omitted update failed: %v", err)
	}
	if got.MessageThreadID != 0 {
		t.Errorf("expected MessageThreadID 0 when omitted, got %d", got.MessageThreadID)
	}
}
