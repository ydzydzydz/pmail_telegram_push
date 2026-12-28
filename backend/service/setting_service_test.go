package service

import (
	"testing"

	"github.com/ydzydzydz/pmail_telegram_push/model"
	_ "modernc.org/sqlite"
	"xorm.io/xorm"
)

func newTestSettingService(t *testing.T) (*SettingService, func()) {
	db, err := xorm.NewEngine("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	db.ShowSQL(false)
	err = db.Sync2(new(model.PluginTelegramPushSettingModel))
	if err != nil {
		t.Fatalf("failed to sync schema: %v", err)
	}
	settingService := NewSettingService(db)
	return settingService, func() {
		db.Close()
	}
}

func TestSettingService_GetSetting_NotExists(t *testing.T) {
	service, cleanup := newTestSettingService(t)
	defer cleanup()

	setting, err := service.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}

	if setting.UserID != 1 {
		t.Errorf("expected UserID 1, got %d", setting.UserID)
	}
	if setting.ChatID != DefaultChatID {
		t.Errorf("expected ChatID '%s', got '%s'", DefaultChatID, setting.ChatID)
	}
	if setting.MessageThreadID != DefaultMessageThreadID {
		t.Errorf("expected MessageThreadID %d, got %d", DefaultMessageThreadID, setting.MessageThreadID)
	}
	if setting.ShowContent != DefaultShowContent {
		t.Errorf("expected ShowContent %v, got %v", DefaultShowContent, setting.ShowContent)
	}
	if setting.DisableNotification != DefaultDisableNotification {
		t.Errorf("expected DisableNotification %v, got %v", DefaultDisableNotification, setting.DisableNotification)
	}
}

func TestSettingService_GetSetting_AlreadyExists(t *testing.T) {
	service, cleanup := newTestSettingService(t)
	defer cleanup()

	existingSetting := &model.PluginTelegramPushSettingModel{
		UserID:             1,
		ChatID:             "custom_chat_id",
		ShowContent:        false,
		SpoilerContent:     false,
		SendAttachments:    false,
		DisableLinkPreview: false,
	}

	err := service.UpdateSetting(1, existingSetting)
	if err != nil {
		t.Fatalf("UpdateSetting failed: %v", err)
	}

	setting, err := service.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}

	if setting.ChatID != "custom_chat_id" {
		t.Errorf("expected ChatID 'custom_chat_id', got '%s'", setting.ChatID)
	}
	if setting.ShowContent != false {
		t.Errorf("expected ShowContent false, got %v", setting.ShowContent)
	}
}

func TestSettingService_UpdateSetting(t *testing.T) {
	service, cleanup := newTestSettingService(t)
	defer cleanup()

	newSetting := &model.PluginTelegramPushSettingModel{
		UserID:             1,
		ChatID:             "new_chat_id",
		ShowContent:        true,
		SpoilerContent:     true,
		SendAttachments:    true,
		DisableLinkPreview: true,
	}

	err := service.UpdateSetting(1, newSetting)
	if err != nil {
		t.Fatalf("UpdateSetting failed: %v", err)
	}

	setting, err := service.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}

	if setting.ChatID != "new_chat_id" {
		t.Errorf("expected ChatID 'new_chat_id', got '%s'", setting.ChatID)
	}
}

func TestSettingService_CreateDefaultSetting(t *testing.T) {
	service, cleanup := newTestSettingService(t)
	defer cleanup()

	err := service.CreateDefaultSetting(999)
	if err != nil {
		t.Fatalf("CreateDefaultSetting failed: %v", err)
	}

	setting, err := service.GetSetting(999)
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}

	if setting.UserID != 999 {
		t.Errorf("expected UserID 999, got %d", setting.UserID)
	}
	if setting.ChatID != DefaultChatID {
		t.Errorf("expected default ChatID, got '%s'", setting.ChatID)
	}
	if setting.MessageThreadID != DefaultMessageThreadID {
		t.Errorf("expected default MessageThreadID %d, got %d", DefaultMessageThreadID, setting.MessageThreadID)
	}
	if setting.DisableNotification != DefaultDisableNotification {
		t.Errorf("expected default DisableNotification %v, got %v", DefaultDisableNotification, setting.DisableNotification)
	}
}

func TestSettingService_UpdateMessageThreadID(t *testing.T) {
	service, cleanup := newTestSettingService(t)
	defer cleanup()

	settingWithTopic := &model.PluginTelegramPushSettingModel{
		UserID:             1,
		ChatID:             "-1001234567890",
		MessageThreadID:    42,
		ShowContent:        true,
		SpoilerContent:     true,
		SendAttachments:    true,
		DisableLinkPreview: true,
	}
	if err := service.UpdateSetting(1, settingWithTopic); err != nil {
		t.Fatalf("UpdateSetting(42) failed: %v", err)
	}

	got, err := service.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting after setting topic failed: %v", err)
	}
	if got.MessageThreadID != 42 {
		t.Fatalf("expected MessageThreadID 42, got %d", got.MessageThreadID)
	}

	// Reset back to 0 to verify AllCols().Update persists zero value
	settingWithoutTopic := &model.PluginTelegramPushSettingModel{
		UserID:             1,
		ChatID:             "-1001234567890",
		MessageThreadID:    0,
		ShowContent:        true,
		SpoilerContent:     true,
		SendAttachments:    true,
		DisableLinkPreview: true,
	}
	if err := service.UpdateSetting(1, settingWithoutTopic); err != nil {
		t.Fatalf("UpdateSetting(0) failed: %v", err)
	}

	got, err = service.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting after resetting topic failed: %v", err)
	}
	if got.MessageThreadID != 0 {
		t.Fatalf("expected MessageThreadID 0 after reset, got %d", got.MessageThreadID)
	}
}

type legacyPluginTelegramPushSettingModel struct {
	ID                 int    `xorm:"id pk autoincr comment('主键')"`
	UserID             int    `xorm:"user_id int index('idx_uid') comment('用户id') unique('idx_uid')"`
	ChatID             string `xorm:"chat_id varchar(255) index('idx_cid') index comment('聊天id')"`
	ShowContent        bool   `xorm:"show_content bool not null default 1 comment('是否显示邮件内容')"`
	SpoilerContent     bool   `xorm:"spoiler_content bool not null default 1 comment('是否 spoiler 显示邮件内容')"`
	SendAttachments    bool   `xorm:"send_attachments bool not null default 1 comment('是否发送附件')"`
	DisableLinkPreview bool   `xorm:"disable_link_preview bool not null default 1 comment('是否禁用链接预览')"`
}

func (legacyPluginTelegramPushSettingModel) TableName() string {
	return "plugin_telegram_push_setting"
}

func TestSettingService_Sync2AutoMigrationFromLegacyTable(t *testing.T) {
	db, err := xorm.NewEngine("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()
	db.ShowSQL(false)

	if err := db.Sync2(new(legacyPluginTelegramPushSettingModel)); err != nil {
		t.Fatalf("failed to create legacy table: %v", err)
	}

	legacyRow := &legacyPluginTelegramPushSettingModel{
		UserID:             7,
		ChatID:             "-1001234567890",
		ShowContent:        true,
		SpoilerContent:     false,
		SendAttachments:    true,
		DisableLinkPreview: false,
	}
	if _, err := db.Insert(legacyRow); err != nil {
		t.Fatalf("failed to insert legacy row: %v", err)
	}

	if err := db.Sync2(new(model.PluginTelegramPushSettingModel)); err != nil {
		t.Fatalf("Sync2 migration failed: %v", err)
	}

	settingService := NewSettingService(db)
	got, err := settingService.GetSetting(7)
	if err != nil {
		t.Fatalf("GetSetting after migration failed: %v", err)
	}
	if got.ChatID != "-1001234567890" {
		t.Errorf("expected preserved ChatID '-1001234567890', got '%s'", got.ChatID)
	}
	if got.SpoilerContent != false {
		t.Errorf("expected preserved SpoilerContent false, got %v", got.SpoilerContent)
	}
	if got.DisableLinkPreview != false {
		t.Errorf("expected preserved DisableLinkPreview false, got %v", got.DisableLinkPreview)
	}
	if got.MessageThreadID != 0 {
		t.Errorf("expected migrated MessageThreadID 0, got %d", got.MessageThreadID)
	}

	got.MessageThreadID = 42
	if err := settingService.UpdateSetting(7, got); err != nil {
		t.Fatalf("UpdateSetting(42) after migration failed: %v", err)
	}

	updated, err := settingService.GetSetting(7)
	if err != nil {
		t.Fatalf("GetSetting after post-migration update failed: %v", err)
	}
	if updated.MessageThreadID != 42 {
		t.Fatalf("expected updated MessageThreadID 42, got %d", updated.MessageThreadID)
	}
}

func TestSettingService_UpdateDisableNotification(t *testing.T) {
	service, cleanup := newTestSettingService(t)
	defer cleanup()

	silentSetting := &model.PluginTelegramPushSettingModel{
		UserID:              1,
		ChatID:              "-1001234567890",
		MessageThreadID:     42,
		ShowContent:         true,
		SpoilerContent:      true,
		SendAttachments:     true,
		DisableLinkPreview:  true,
		DisableNotification: true,
	}
	if err := service.UpdateSetting(1, silentSetting); err != nil {
		t.Fatalf("UpdateSetting(DisableNotification=true) failed: %v", err)
	}

	got, err := service.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting after enabling silent failed: %v", err)
	}
	if !got.DisableNotification {
		t.Fatalf("expected DisableNotification true, got false")
	}

	loudSetting := &model.PluginTelegramPushSettingModel{
		UserID:              1,
		ChatID:              "-1001234567890",
		MessageThreadID:     42,
		ShowContent:         true,
		SpoilerContent:      true,
		SendAttachments:     true,
		DisableLinkPreview:  true,
		DisableNotification: false,
	}
	if err := service.UpdateSetting(1, loudSetting); err != nil {
		t.Fatalf("UpdateSetting(DisableNotification=false) failed: %v", err)
	}

	got, err = service.GetSetting(1)
	if err != nil {
		t.Fatalf("GetSetting after disabling silent failed: %v", err)
	}
	if got.DisableNotification {
		t.Fatalf("expected DisableNotification false after reset, got true")
	}
}

type preSilentPluginTelegramPushSettingModel struct {
	ID                 int    `xorm:"id pk autoincr comment('主键')"`
	UserID             int    `xorm:"user_id int index('idx_uid') comment('用户id') unique('idx_uid')"`
	ChatID             string `xorm:"chat_id varchar(255) index('idx_cid') index comment('聊天id')"`
	MessageThreadID    int    `xorm:"message_thread_id int not null default 0 comment('话题id')"`
	ShowContent        bool   `xorm:"show_content bool not null default 1 comment('是否显示邮件内容')"`
	SpoilerContent     bool   `xorm:"spoiler_content bool not null default 1 comment('是否 spoiler 显示邮件内容')"`
	SendAttachments    bool   `xorm:"send_attachments bool not null default 1 comment('是否发送附件')"`
	DisableLinkPreview bool   `xorm:"disable_link_preview bool not null default 1 comment('是否禁用链接预览')"`
}

func (preSilentPluginTelegramPushSettingModel) TableName() string {
	return "plugin_telegram_push_setting"
}

func TestSettingService_Sync2AutoMigrationDisableNotification(t *testing.T) {
	db, err := xorm.NewEngine("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to create test database: %v", err)
	}
	defer db.Close()
	db.ShowSQL(false)

	if err := db.Sync2(new(preSilentPluginTelegramPushSettingModel)); err != nil {
		t.Fatalf("failed to create pre-silent table: %v", err)
	}

	existing := &preSilentPluginTelegramPushSettingModel{
		UserID:             9,
		ChatID:             "-1001234567890",
		MessageThreadID:    42,
		ShowContent:        true,
		SpoilerContent:     true,
		SendAttachments:    true,
		DisableLinkPreview: true,
	}
	if _, err := db.Insert(existing); err != nil {
		t.Fatalf("failed to insert pre-silent row: %v", err)
	}

	if err := db.Sync2(new(model.PluginTelegramPushSettingModel)); err != nil {
		t.Fatalf("Sync2 migration for disable_notification failed: %v", err)
	}

	settingService := NewSettingService(db)
	got, err := settingService.GetSetting(9)
	if err != nil {
		t.Fatalf("GetSetting after migration failed: %v", err)
	}
	if got.ChatID != "-1001234567890" || got.MessageThreadID != 42 {
		t.Errorf("expected preserved ChatID/MessageThreadID, got %q / %d", got.ChatID, got.MessageThreadID)
	}
	if got.DisableNotification != false {
		t.Errorf("expected migrated DisableNotification false, got %v", got.DisableNotification)
	}

	got.DisableNotification = true
	if err := settingService.UpdateSetting(9, got); err != nil {
		t.Fatalf("UpdateSetting(DisableNotification=true) after migration failed: %v", err)
	}
	updated, err := settingService.GetSetting(9)
	if err != nil {
		t.Fatalf("GetSetting after update failed: %v", err)
	}
	if !updated.DisableNotification {
		t.Fatalf("expected updated DisableNotification true, got false")
	}
}
