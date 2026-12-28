package sender

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Jinnrry/pmail/dto/parsemail"
	"github.com/go-telegram/bot"
	"github.com/ydzydzydz/pmail_telegram_push/model"
)

type capturedTelegramRequest struct {
	path   string
	fields map[string]string
}

func newTestTelegramServer(t *testing.T) (*httptest.Server, func() []capturedTelegramRequest, func()) {
	t.Helper()
	var (
		mu       sync.Mutex
		requests []capturedTelegramRequest
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields := make(map[string]string)
		ct := r.Header.Get("Content-Type")
		switch {
		case strings.HasPrefix(ct, "multipart/form-data"):
			if err := r.ParseMultipartForm(32 << 20); err != nil {
				t.Errorf("ParseMultipartForm failed for %s: %v", r.URL.Path, err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			for k, vals := range r.MultipartForm.Value {
				if len(vals) > 0 {
					fields[k] = vals[0]
				}
			}
		case strings.HasPrefix(ct, "application/json"):
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("ReadAll failed for %s: %v", r.URL.Path, err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			var raw map[string]any
			if err := json.Unmarshal(body, &raw); err == nil {
				for k, v := range raw {
					b, _ := json.Marshal(v)
					fields[k] = strings.Trim(string(b), `"`)
				}
			}
		default:
			if err := r.ParseForm(); err == nil {
				for k, vals := range r.PostForm {
					if len(vals) > 0 {
						fields[k] = vals[0]
					}
				}
			}
		}

		mu.Lock()
		requests = append(requests, capturedTelegramRequest{
			path:   r.URL.Path,
			fields: fields,
		})
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":100}}`))
		case strings.HasSuffix(r.URL.Path, "/sendMediaGroup"):
			_, _ = w.Write([]byte(`{"ok":true,"result":[{"message_id":101}]}`))
		default:
			t.Errorf("unexpected Telegram API path: %s", r.URL.Path)
			http.Error(w, "unexpected path", http.StatusNotFound)
		}
	}))

	getRequests := func() []capturedTelegramRequest {
		mu.Lock()
		defer mu.Unlock()
		out := make([]capturedTelegramRequest, len(requests))
		copy(out, requests)
		return out
	}

	reset := func() {
		mu.Lock()
		defer mu.Unlock()
		requests = nil
	}

	return srv, getRequests, reset
}

func newTestSender(t *testing.T, serverURL string) *TelegramBotSender {
	t.Helper()
	b, err := bot.New("123456:TEST", bot.WithServerURL(serverURL), bot.WithSkipGetMe())
	if err != nil {
		t.Fatalf("bot.New failed: %v", err)
	}
	return &TelegramBotSender{
		bot:          b,
		pmailBaseUrl: "https://mail.example.com",
	}
}

func TestTelegramBotSender_SendTestMessage_MessageThreadID(t *testing.T) {
	srv, getRequests, reset := newTestTelegramServer(t)
	defer srv.Close()

	s := newTestSender(t, srv.URL)

	t.Run("with message_thread_id=42", func(t *testing.T) {
		reset()
		setting := &model.PluginTelegramPushSettingModel{
			ChatID:          "-1001234567890",
			MessageThreadID: 42,
		}
		if err := s.SendTestMessage(context.Background(), setting); err != nil {
			t.Fatalf("SendTestMessage failed: %v", err)
		}

		reqs := getRequests()
		if len(reqs) != 1 {
			t.Fatalf("expected 1 request, got %d", len(reqs))
		}
		if !strings.HasSuffix(reqs[0].path, "/sendMessage") {
			t.Fatalf("expected /sendMessage, got %s", reqs[0].path)
		}
		if got := reqs[0].fields["message_thread_id"]; got != "42" {
			t.Errorf("expected message_thread_id=42, got %q", got)
		}
	})

	t.Run("with message_thread_id=0 omits field", func(t *testing.T) {
		reset()
		setting := &model.PluginTelegramPushSettingModel{
			ChatID:          "-1001234567890",
			MessageThreadID: 0,
		}
		if err := s.SendTestMessage(context.Background(), setting); err != nil {
			t.Fatalf("SendTestMessage failed: %v", err)
		}

		reqs := getRequests()
		if len(reqs) != 1 {
			t.Fatalf("expected 1 request, got %d", len(reqs))
		}
		if val, exists := reqs[0].fields["message_thread_id"]; exists {
			t.Errorf("expected message_thread_id to be omitted, got %q", val)
		}
	})
}

func TestTelegramBotSender_SendNotification_MessageThreadID(t *testing.T) {
	srv, getRequests, reset := newTestTelegramServer(t)
	defer srv.Close()

	s := newTestSender(t, srv.URL)

	sampleEmail := func() *parsemail.Email {
		return &parsemail.Email{
			Subject: "Test Subject",
			From:    &parsemail.User{EmailAddress: "sender@example.com"},
			To:      []*parsemail.User{{EmailAddress: "recipient@example.com"}},
			Text:    []byte("Hello from test email"),
			Attachments: []*parsemail.Attachment{
				{
					Filename:    "note.txt",
					ContentType: "text/plain",
					Content:     []byte("attachment content"),
				},
			},
		}
	}

	t.Run("with message_thread_id=42 includes topic in sendMessage and sendMediaGroup", func(t *testing.T) {
		reset()
		setting := &model.PluginTelegramPushSettingModel{
			ChatID:             "-1001234567890",
			MessageThreadID:    42,
			ShowContent:        true,
			SpoilerContent:     false,
			SendAttachments:    true,
			DisableLinkPreview: true,
		}
		if err := s.SendNotification(context.Background(), setting, 10, sampleEmail()); err != nil {
			t.Fatalf("SendNotification failed: %v", err)
		}

		reqs := getRequests()
		if len(reqs) != 2 {
			t.Fatalf("expected 2 requests (/sendMessage + /sendMediaGroup), got %d", len(reqs))
		}
		if !strings.HasSuffix(reqs[0].path, "/sendMessage") {
			t.Fatalf("expected first request /sendMessage, got %s", reqs[0].path)
		}
		if got := reqs[0].fields["message_thread_id"]; got != "42" {
			t.Errorf("sendMessage: expected message_thread_id=42, got %q", got)
		}
		if !strings.HasSuffix(reqs[1].path, "/sendMediaGroup") {
			t.Fatalf("expected second request /sendMediaGroup, got %s", reqs[1].path)
		}
		if got := reqs[1].fields["message_thread_id"]; got != "42" {
			t.Errorf("sendMediaGroup: expected message_thread_id=42, got %q", got)
		}
	})

	t.Run("with message_thread_id=0 omits topic in sendMessage and sendMediaGroup", func(t *testing.T) {
		reset()
		setting := &model.PluginTelegramPushSettingModel{
			ChatID:             "-1001234567890",
			MessageThreadID:    0,
			ShowContent:        true,
			SpoilerContent:     false,
			SendAttachments:    true,
			DisableLinkPreview: true,
		}
		if err := s.SendNotification(context.Background(), setting, 10, sampleEmail()); err != nil {
			t.Fatalf("SendNotification failed: %v", err)
		}

		reqs := getRequests()
		if len(reqs) != 2 {
			t.Fatalf("expected 2 requests (/sendMessage + /sendMediaGroup), got %d", len(reqs))
		}
		if !strings.HasSuffix(reqs[0].path, "/sendMessage") {
			t.Fatalf("expected first request /sendMessage, got %s", reqs[0].path)
		}
		if val, exists := reqs[0].fields["message_thread_id"]; exists {
			t.Errorf("sendMessage: expected message_thread_id to be omitted, got %q", val)
		}
		if !strings.HasSuffix(reqs[1].path, "/sendMediaGroup") {
			t.Fatalf("expected second request /sendMediaGroup, got %s", reqs[1].path)
		}
		if val, exists := reqs[1].fields["message_thread_id"]; exists {
			t.Errorf("sendMediaGroup: expected message_thread_id to be omitted, got %q", val)
		}
	})
}
