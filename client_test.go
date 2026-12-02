package fairy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kirinyoku/enkanetwork-go/client/zzz"
)

func TestNewClient_Defaults(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() unexpected error: %v", err)
	}

	if client.lang != LangEN {
		t.Errorf("client.lang = %v, want %v", client.lang, LangEN)
	}

	if client.store == nil {
		t.Errorf("client.store is nil, expected default store")
	}

	if client.apiClient == nil {
		t.Errorf("client.apiClient is nil")
	}
}

func TestNewClient_WithOptions(t *testing.T) {
	enkaOpts := zzz.Options{
		UserAgent: "TestUserAgent/1.0",
	}

	client, err := NewClient(
		WithDefaultLang(LangRU),
		WithEnkaOptions(enkaOpts),
	)
	if err != nil {
		t.Fatalf("NewClient() unexpected error: %v", err)
	}

	if client.lang != LangRU {
		t.Errorf("client.lang = %v, want %v", client.lang, LangRU)
	}

	if client.store == nil {
		t.Errorf("expected client.store to be initialized")
	}

	if client.enkaOpts.UserAgent != "TestUserAgent/1.0" {
		t.Errorf("client.enkaOpts.UserAgent = %q, want %q", client.enkaOpts.UserAgent, "TestUserAgent/1.0")
	}
}

func TestClient_Enrich(t *testing.T) {
	client, err := NewClient(WithDefaultLang(LangEN))
	if err != nil {
		t.Fatalf("NewClient() failed: %v", err)
	}

	t.Run("nil raw profile returns error", func(t *testing.T) {
		p, err := client.Enrich(nil)
		if err == nil {
			t.Errorf("expected error for nil raw profile, got nil")
		}
		if !errors.Is(err, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", err)
		}
		if p != nil {
			t.Errorf("expected nil profile, got %v", p)
		}

		pLang, errLang := client.EnrichWithLang(nil, LangEN)
		if errLang == nil {
			t.Errorf("expected error for nil raw profile with lang, got nil")
		}
		if !errors.Is(errLang, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", errLang)
		}
		if pLang != nil {
			t.Errorf("expected nil profile, got %v", pLang)
		}
	})

	t.Run("valid raw profile enriches successfully with default and custom language", func(t *testing.T) {
		raw := &zzz.Profile{
			Region: "Europe",
			TTL:    45,
			PlayerInfo: zzz.PlayerInfo{
				SocialDetail: &zzz.SocialDetail{
					ProfileDetail: &zzz.ProfileDetail{
						UID:      100000001,
						Nickname: "Player1",
						Level:    50,
					},
				},
				ShowcaseDetail: &zzz.ShowcaseDetail{
					AvatarList: []zzz.AvatarData{
						{
							ID:    1011,
							Level: 60,
						},
					},
				},
			},
		}

		// Enrich with custom language (Russian)
		profile, err := client.EnrichWithLang(raw, LangRU)
		if err != nil {
			t.Fatalf("client.EnrichWithLang() failed: %v", err)
		}

		if profile == nil {
			t.Fatal("expected non-nil profile")
			return
		}
		if profile.TTL != 45 {
			t.Errorf("profile.TTL = %d, want 45", profile.TTL)
		}
		if profile.CacheTTL() != 45*time.Second {
			t.Errorf("profile.CacheTTL() = %v, want %v", profile.CacheTTL(), 45*time.Second)
		}
		if profile.UID != "100000001" {
			t.Errorf("profile.UID = %q, want %q", profile.UID, "100000001")
		}
		if profile.Nickname != "Player1" {
			t.Errorf("profile.Nickname = %q, want %q", profile.Nickname, "Player1")
		}
		if len(profile.Agents) != 1 {
			t.Fatalf("expected 1 agent, got %d", len(profile.Agents))
		}
		if profile.Agents[0].ID != 1011 {
			t.Errorf("profile.Agents[0].ID = %d, want 1011", profile.Agents[0].ID)
		}
		// Verify agent.UIStats is correctly localized in Russian
		if profile.Agents[0].UIStats.CritRate.Name != "Шанс крит. попадания" {
			t.Errorf("profile.Agents[0].UIStats.CritRate.Name = %q, want %q", profile.Agents[0].UIStats.CritRate.Name, "Шанс крит. попадания")
		}

		// Enrich with client default language (English)
		enProfile, err := client.Enrich(raw)
		if err != nil {
			t.Fatalf("client.Enrich() failed: %v", err)
		}
		if enProfile.Agents[0].UIStats.CritRate.Name != "CRIT Rate" {
			t.Errorf("enProfile.Agents[0].UIStats.CritRate.Name = %q, want %q", enProfile.Agents[0].UIStats.CritRate.Name, "CRIT Rate")
		}
	})
}

func TestGlobal_Enrich(t *testing.T) {
	t.Run("nil raw profile returns error", func(t *testing.T) {
		p, err := Enrich(nil)
		if err == nil {
			t.Errorf("expected error for nil raw profile, got nil")
		}
		if !errors.Is(err, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", err)
		}
		if p != nil {
			t.Errorf("expected nil profile, got %v", p)
		}

		pLang, errLang := EnrichWithLang(nil, LangEN)
		if errLang == nil {
			t.Errorf("expected error for nil raw profile, got nil")
		}
		if !errors.Is(errLang, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", errLang)
		}
		if pLang != nil {
			t.Errorf("expected nil profile, got %v", pLang)
		}
	})

	t.Run("valid raw profile enriches via global function", func(t *testing.T) {
		raw := &zzz.Profile{
			Region: "Europe",
			PlayerInfo: zzz.PlayerInfo{
				SocialDetail: &zzz.SocialDetail{
					ProfileDetail: &zzz.ProfileDetail{
						UID:      100000001,
						Nickname: "Player1",
						Level:    50,
					},
				},
				ShowcaseDetail: &zzz.ShowcaseDetail{
					AvatarList: []zzz.AvatarData{
						{
							ID:    1011,
							Level: 60,
						},
					},
				},
			},
		}

		// Russian explicit
		profile, err := EnrichWithLang(raw, LangRU)
		if err != nil {
			t.Fatalf("EnrichWithLang() failed: %v", err)
		}
		if profile == nil {
			t.Fatal("expected non-nil profile")
			return
		}
		// Check pre-computed agent.UIStats in Russian
		if profile.Agents[0].UIStats.CritRate.Name != "Шанс крит. попадания" {
			t.Errorf("profile.Agents[0].UIStats.CritRate.Name = %q, want %q", profile.Agents[0].UIStats.CritRate.Name, "Шанс крит. попадания")
		}

		// Default English
		enProfile, err := Enrich(raw)
		if err != nil {
			t.Fatalf("Enrich() failed: %v", err)
		}
		if enProfile.Agents[0].UIStats.CritRate.Name != "CRIT Rate" {
			t.Errorf("enProfile.Agents[0].UIStats.CritRate.Name = %q, want %q", enProfile.Agents[0].UIStats.CritRate.Name, "CRIT Rate")
		}
	})
}

func TestClient_EnrichAgent(t *testing.T) {
	client, err := NewClient(WithDefaultLang(LangEN))
	if err != nil {
		t.Fatalf("NewClient() failed: %v", err)
	}

	t.Run("nil raw avatar returns error", func(t *testing.T) {
		agent, err := client.EnrichAgent(nil)
		if err == nil {
			t.Errorf("expected error for nil raw avatar, got nil")
		}
		if !errors.Is(err, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", err)
		}
		if agent != nil {
			t.Errorf("expected nil agent, got %v", agent)
		}

		agentLang, errLang := client.EnrichAgentWithLang(nil, LangEN)
		if errLang == nil {
			t.Errorf("expected error for nil raw avatar with lang, got nil")
		}
		if !errors.Is(errLang, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", errLang)
		}
		if agentLang != nil {
			t.Errorf("expected nil agent, got %v", agentLang)
		}
	})

	t.Run("unknown avatar ID returns error", func(t *testing.T) {
		raw := &zzz.AvatarData{
			ID:    999999,
			Level: 50,
		}

		agent, err := client.EnrichAgent(raw)
		if err == nil {
			t.Errorf("expected error for unknown avatar ID, got nil")
		}
		if !errors.Is(err, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", err)
		}
		if agent != nil {
			t.Errorf("expected nil agent, got %v", agent)
		}

		agentLang, errLang := client.EnrichAgentWithLang(raw, LangRU)
		if errLang == nil {
			t.Errorf("expected error for unknown avatar ID with lang, got nil")
		}
		if !errors.Is(errLang, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", errLang)
		}
		if agentLang != nil {
			t.Errorf("expected nil agent, got %v", agentLang)
		}
	})

	t.Run("valid raw avatar enriches successfully with default and custom language", func(t *testing.T) {
		raw := &zzz.AvatarData{
			ID:    1011, // Anby Demara
			Level: 60,
		}

		// Enrich with custom language (Russian)
		agentRU, err := client.EnrichAgentWithLang(raw, LangRU)
		if err != nil {
			t.Fatalf("client.EnrichAgentWithLang() failed: %v", err)
		}
		if agentRU == nil {
			t.Fatal("expected non-nil agent")
			return
		}
		if agentRU.ID != 1011 {
			t.Errorf("agentRU.ID = %d, want 1011", agentRU.ID)
		}
		if agentRU.Level != 60 {
			t.Errorf("agentRU.Level = %d, want 60", agentRU.Level)
		}
		if agentRU.Name != "Энби" {
			t.Errorf("agentRU.Name = %q, want %q", agentRU.Name, "Энби")
		}
		if agentRU.SpecialtyName != "Устрашение" {
			t.Errorf("agentRU.SpecialtyName = %q, want %q", agentRU.SpecialtyName, "Устрашение")
		}
		if agentRU.UIStats.CritRate.Name != "Шанс крит. попадания" {
			t.Errorf("agentRU.UIStats.CritRate.Name = %q, want %q", agentRU.UIStats.CritRate.Name, "Шанс крит. попадания")
		}

		// Enrich with client default language (English)
		agentEN, err := client.EnrichAgent(raw)
		if err != nil {
			t.Fatalf("client.EnrichAgent() failed: %v", err)
		}
		if agentEN == nil {
			t.Fatal("expected non-nil agent")
			return
		}
		if agentEN.ID != 1011 {
			t.Errorf("agentEN.ID = %d, want 1011", agentEN.ID)
		}
		if agentEN.Name != "Anby" {
			t.Errorf("agentEN.Name = %q, want %q", agentEN.Name, "Anby")
		}
		if agentEN.SpecialtyName != "Stun" {
			t.Errorf("agentEN.SpecialtyName = %q, want %q", agentEN.SpecialtyName, "Stun")
		}
		if agentEN.UIStats.CritRate.Name != "CRIT Rate" {
			t.Errorf("agentEN.UIStats.CritRate.Name = %q, want %q", agentEN.UIStats.CritRate.Name, "CRIT Rate")
		}
	})
}

func TestGlobal_EnrichAgent(t *testing.T) {
	t.Run("nil raw avatar returns error", func(t *testing.T) {
		agent, err := EnrichAgent(nil)
		if err == nil {
			t.Errorf("expected error for nil raw avatar, got nil")
		}
		if !errors.Is(err, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", err)
		}
		if agent != nil {
			t.Errorf("expected nil agent, got %v", agent)
		}

		agentLang, errLang := EnrichAgentWithLang(nil, LangEN)
		if errLang == nil {
			t.Errorf("expected error for nil raw avatar with lang, got nil")
		}
		if !errors.Is(errLang, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", errLang)
		}
		if agentLang != nil {
			t.Errorf("expected nil agent, got %v", agentLang)
		}
	})

	t.Run("unknown avatar ID returns error", func(t *testing.T) {
		raw := &zzz.AvatarData{
			ID:    999999,
			Level: 50,
		}

		agent, err := EnrichAgent(raw)
		if err == nil {
			t.Errorf("expected error for unknown avatar ID, got nil")
		}
		if !errors.Is(err, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", err)
		}
		if agent != nil {
			t.Errorf("expected nil agent, got %v", agent)
		}

		agentLang, errLang := EnrichAgentWithLang(raw, LangRU)
		if errLang == nil {
			t.Errorf("expected error for unknown avatar ID with lang, got nil")
		}
		if !errors.Is(errLang, ErrEnrichment) {
			t.Errorf("expected ErrEnrichment, got %v", errLang)
		}
		if agentLang != nil {
			t.Errorf("expected nil agent, got %v", agentLang)
		}
	})

	t.Run("valid raw avatar enriches via global function", func(t *testing.T) {
		raw := &zzz.AvatarData{
			ID:    1011, // Anby Demara
			Level: 60,
		}

		// Russian explicit
		agentRU, err := EnrichAgentWithLang(raw, LangRU)
		if err != nil {
			t.Fatalf("EnrichAgentWithLang() failed: %v", err)
		}
		if agentRU == nil {
			t.Fatal("expected non-nil agent")
			return
		}
		if agentRU.Name != "Энби" {
			t.Errorf("agentRU.Name = %q, want %q", agentRU.Name, "Энби")
		}
		if agentRU.UIStats.CritRate.Name != "Шанс крит. попадания" {
			t.Errorf("agentRU.UIStats.CritRate.Name = %q, want %q", agentRU.UIStats.CritRate.Name, "Шанс крит. попадания")
		}

		// Default English
		agentEN, err := EnrichAgent(raw)
		if err != nil {
			t.Fatalf("EnrichAgent() failed: %v", err)
		}
		if agentEN == nil {
			t.Fatal("expected non-nil agent")
			return
		}
		if agentEN.Name != "Anby" {
			t.Errorf("agentEN.Name = %q, want %q", agentEN.Name, "Anby")
		}
		if agentEN.UIStats.CritRate.Name != "CRIT Rate" {
			t.Errorf("agentEN.UIStats.CritRate.Name = %q, want %q", agentEN.UIStats.CritRate.Name, "CRIT Rate")
		}
	})
}

func TestClient_ErrorHandling(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		responseBody  string
		expectedError error
	}{
		{
			name:          "404 player not found",
			statusCode:    http.StatusNotFound,
			responseBody:  `{"message":"player not found"}`,
			expectedError: ErrProfileNotFound,
		},
		{
			name:          "429 rate limited",
			statusCode:    http.StatusTooManyRequests,
			responseBody:  `{"message":"rate limit exceeded"}`,
			expectedError: ErrRateLimit,
		},
		{
			name:          "500 internal server error",
			statusCode:    http.StatusInternalServerError,
			responseBody:  `{"message":"internal server error"}`,
			expectedError: ErrMaintenance,
		},
		{
			name:          "503 service unavailable",
			statusCode:    http.StatusServiceUnavailable,
			responseBody:  `{"message":"service under maintenance"}`,
			expectedError: ErrMaintenance,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.responseBody))
			}))
			defer server.Close()

			client, err := NewClient(WithEnkaOptions(zzz.Options{
				BaseURL: server.URL,
				Retry:   &zzz.RetryOptions{MaxAttempts: 1},
			}))
			if err != nil {
				t.Fatalf("NewClient() failed: %v", err)
			}

			// Test GetProfile
			_, err = client.GetProfile(context.Background(), "1000000001")
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !errors.Is(err, tt.expectedError) {
				t.Errorf("GetProfile() error = %v, want %v", err, tt.expectedError)
			}

			// Test GetProfileWithLang
			_, err = client.GetProfileWithLang(context.Background(), "1000000001", LangRU)
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !errors.Is(err, tt.expectedError) {
				t.Errorf("GetProfileWithLang() error = %v, want %v", err, tt.expectedError)
			}

			// Test GetRawProfile
			_, err = client.GetRawProfile(context.Background(), "1000000001")
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !errors.Is(err, tt.expectedError) {
				t.Errorf("GetRawProfile() error = %v, want %v", err, tt.expectedError)
			}
		})
	}

	t.Run("invalid UID returns ErrInvalidUID without network call", func(t *testing.T) {
		requestsReceived := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestsReceived++
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client, err := NewClient(WithEnkaOptions(zzz.Options{
			BaseURL: server.URL,
		}))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}

		invalidUIDs := []string{"", "abc", "12345", "1234567890123", "150468705a"}
		for _, uid := range invalidUIDs {
			_, err = client.GetProfile(context.Background(), uid)
			if !errors.Is(err, ErrInvalidUID) {
				t.Errorf("GetProfile(%q) error = %v, want %v", uid, err, ErrInvalidUID)
			}
			_, err = client.GetProfileWithLang(context.Background(), uid, LangRU)
			if !errors.Is(err, ErrInvalidUID) {
				t.Errorf("GetProfileWithLang(%q) error = %v, want %v", uid, err, ErrInvalidUID)
			}
			_, err = client.GetRawProfile(context.Background(), uid)
			if !errors.Is(err, ErrInvalidUID) {
				t.Errorf("GetRawProfile(%q) error = %v, want %v", uid, err, ErrInvalidUID)
			}
		}

		if requestsReceived != 0 {
			t.Errorf("expected 0 HTTP requests for invalid UIDs, got %d", requestsReceived)
		}
	})

	t.Run("network error on invalid host", func(t *testing.T) {
		client, err := NewClient(WithEnkaOptions(zzz.Options{
			BaseURL: "http://127.0.0.1:0",
			Retry:   &zzz.RetryOptions{MaxAttempts: 1},
		}))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}

		_, err = client.GetProfile(context.Background(), "1000000001")
		if err == nil {
			t.Fatalf("expected network error, got nil")
		}
		if !errors.Is(err, ErrNetwork) {
			t.Errorf("expected ErrNetwork, got %v", err)
		}
	})

	t.Run("canceled context returns error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client, err := NewClient(WithEnkaOptions(zzz.Options{
			BaseURL: server.URL,
			Retry:   &zzz.RetryOptions{MaxAttempts: 1},
		}))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}

		ctx, cancel := context.WithCancel(context.Background())
		cancel() // cancel immediately

		_, err = client.GetProfile(ctx, "1000000001")
		if err == nil {
			t.Fatalf("expected error on canceled context, got nil")
		}
	})

	t.Run("deadline exceeded context returns error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(200 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client, err := NewClient(WithEnkaOptions(zzz.Options{
			BaseURL: server.URL,
			Retry:   &zzz.RetryOptions{MaxAttempts: 1},
		}))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err = client.GetProfile(ctx, "1000000001")
		if err == nil {
			t.Fatalf("expected timeout error, got nil")
		}
	})

	t.Run("successful profile fetch through mock server", func(t *testing.T) {
		mockProfileJSON := `{
			"region": "Europe",
			"ttl": 60,
			"PlayerInfo": {
				"SocialDetail": {
					"ProfileDetail": {
						"Uid": 1504687050,
						"Nickname": "Belle",
						"Level": 50
					}
				},
				"ShowcaseDetail": {
					"AvatarList": [
						{
							"Id": 1011,
							"Level": 60
						}
					]
				}
			}
		}`
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(mockProfileJSON))
		}))
		defer server.Close()

		client, err := NewClient(WithEnkaOptions(zzz.Options{
			BaseURL: server.URL,
		}))
		if err != nil {
			t.Fatalf("NewClient() failed: %v", err)
		}

		profile, err := client.GetProfile(context.Background(), "1504687050")
		if err != nil {
			t.Fatalf("GetProfile() failed: %v", err)
		}
		if profile == nil {
			t.Fatal("expected non-nil profile")
			return
		}
		if profile.UID != "1504687050" {
			t.Errorf("profile.UID = %q, want %q", profile.UID, "1504687050")
		}
		if profile.TTL != 60 {
			t.Errorf("profile.TTL = %d, want 60", profile.TTL)
		}
		if profile.CacheTTL() != 60*time.Second {
			t.Errorf("profile.CacheTTL() = %v, want %v", profile.CacheTTL(), 60*time.Second)
		}
		if profile.Nickname != "Belle" {
			t.Errorf("profile.Nickname = %q, want %q", profile.Nickname, "Belle")
		}
		if len(profile.Agents) != 1 {
			t.Fatalf("expected 1 agent, got %d", len(profile.Agents))
		}
	})
}

func TestEnrichAgent_Patch33_SeverianAndPhoenix(t *testing.T) {
	// 1. Severian (1631)
	sevRaw := &zzz.AvatarData{
		ID:    1631,
		Level: 60,
		Weapon: &zzz.Weapon{
			ID:    14163,
			Level: 60,
		},
	}

	sevAgentEN, err := EnrichAgentWithLang(sevRaw, LangEN)
	if err != nil {
		t.Fatalf("EnrichAgentWithLang(Severian, EN) failed: %v", err)
	}
	if sevAgentEN.Name != "Severian" {
		t.Errorf("expected Severian EN name 'Severian', got %q", sevAgentEN.Name)
	}
	if sevAgentEN.Attribute != AttributeWind {
		t.Errorf("expected Severian attribute AttributeWind, got %v", sevAgentEN.Attribute)
	}
	if sevAgentEN.Specialty != SpecialtyAttack {
		t.Errorf("expected Severian specialty SpecialtyAttack, got %v", sevAgentEN.Specialty)
	}
	if sevAgentEN.WEngine == nil || sevAgentEN.WEngine.Name != "Incarcerating Grip" {
		t.Errorf("expected weapon name 'Incarcerating Grip', got %v", sevAgentEN.WEngine)
	}

	sevAgentRU, err := EnrichAgentWithLang(sevRaw, LangRU)
	if err != nil {
		t.Fatalf("EnrichAgentWithLang(Severian, RU) failed: %v", err)
	}
	if sevAgentRU.Name != "Севериан" {
		t.Errorf("expected Severian RU name 'Севериан', got %q", sevAgentRU.Name)
	}
	if sevAgentRU.WEngine == nil || sevAgentRU.WEngine.Name != "Карательный захват" {
		t.Errorf("expected weapon RU name 'Карательный захват', got %v", sevAgentRU.WEngine)
	}

	// 2. Phoenix (1641)
	pheRaw := &zzz.AvatarData{
		ID:    1641,
		Level: 60,
		Weapon: &zzz.Weapon{
			ID:    14164,
			Level: 60,
		},
	}

	pheAgentEN, err := EnrichAgentWithLang(pheRaw, LangEN)
	if err != nil {
		t.Fatalf("EnrichAgentWithLang(Phoenix, EN) failed: %v", err)
	}
	if pheAgentEN.Name != "Phoenix" {
		t.Errorf("expected Phoenix EN name 'Phoenix', got %q", pheAgentEN.Name)
	}
	if pheAgentEN.Attribute != AttributeFire {
		t.Errorf("expected Phoenix attribute AttributeFire, got %v", pheAgentEN.Attribute)
	}
	if pheAgentEN.Specialty != SpecialtyAnomaly {
		t.Errorf("expected Phoenix specialty SpecialtyAnomaly, got %v", pheAgentEN.Specialty)
	}
	if pheAgentEN.WEngine == nil || pheAgentEN.WEngine.Name != "Plume of Rebirth" {
		t.Errorf("expected weapon name 'Plume of Rebirth', got %v", pheAgentEN.WEngine)
	}

	pheAgentRU, err := EnrichAgentWithLang(pheRaw, LangRU)
	if err != nil {
		t.Fatalf("EnrichAgentWithLang(Phoenix, RU) failed: %v", err)
	}
	if pheAgentRU.Name != "Феникс" {
		t.Errorf("expected Phoenix RU name 'Феникс', got %q", pheAgentRU.Name)
	}
	if pheAgentRU.WEngine == nil || pheAgentRU.WEngine.Name != "Перо перерождения" {
		t.Errorf("expected weapon RU name 'Перо перерождения', got %v", pheAgentRU.WEngine)
	}
}

func TestEnrichAgent_Patch34_SunbringerKafkaRobin(t *testing.T) {
	cases := []struct {
		name          string
		raw           *zzz.AvatarData
		wantNameEN    string
		wantNameRU    string
		wantAttr      Attribute
		wantAttrEN    string
		wantAttrRU    string
		wantSpec      Specialty
		wantWeaponEN  string
		wantWeaponRU  string
		wantSkinEN    string
		wantMinSkills int
	}{
		{
			name: "Sunbringer",
			raw: &zzz.AvatarData{
				ID:                   1601,
				Level:                60,
				PromotionLevel:       6,
				CoreSkillEnhancement: 6,
				SkinID:               3116011,
				Weapon:               &zzz.Weapon{ID: 14160, Level: 60, BreakLevel: 5, UpgradeLevel: 1},
			},
			wantNameEN:    "Sunbringer",
			wantNameRU:    "Рассвет",
			wantAttr:      AttributeGenesisFlare,
			wantAttrEN:    "Genesis Flare",
			wantAttrRU:    "Первоискра",
			wantSpec:      SpecialtyArmorer,
			wantWeaponEN:  "Dragonfire Mirage",
			wantWeaponRU:  "Огнедышащий мираж",
			wantSkinEN:    "Sunbringer: Moonlit Promenade",
			wantMinSkills: 30,
		},
		{
			name: "Kafka",
			raw: &zzz.AvatarData{
				ID:                   1651,
				Level:                60,
				PromotionLevel:       6,
				CoreSkillEnhancement: 6,
				Weapon:               &zzz.Weapon{ID: 14165, Level: 60, BreakLevel: 5, UpgradeLevel: 1},
			},
			wantNameEN:    "Kafka",
			wantNameRU:    "Кафка",
			wantAttr:      AttributeElectric,
			wantAttrEN:    "Electric",
			wantAttrRU:    "Электро",
			wantSpec:      SpecialtyAnomaly,
			wantWeaponEN:  "Requiem Araneae",
			wantWeaponRU:  "Реквием прядильщика",
			wantSkinEN:    "Kafka: Miststalker",
			wantMinSkills: 16,
		},
		{
			name: "Robin",
			raw: &zzz.AvatarData{
				ID:                   1661,
				Level:                60,
				PromotionLevel:       6,
				CoreSkillEnhancement: 6,
				Weapon:               &zzz.Weapon{ID: 14166, Level: 60, BreakLevel: 5, UpgradeLevel: 1},
			},
			wantNameEN:    "Robin",
			wantNameRU:    "Зарянка",
			wantAttr:      AttributeEther,
			wantAttrEN:    "Ether",
			wantAttrRU:    "Эфир",
			wantSpec:      SpecialtyDefense,
			wantWeaponEN:  "Iridescent Starsong",
			wantWeaponRU:  "Звёздные переливы",
			wantSkinEN:    "Robin: Featherlight Harmony",
			wantMinSkills: 17,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			en, err := EnrichAgentWithLang(tc.raw, LangEN)
			if err != nil {
				t.Fatalf("EnrichAgentWithLang(%s, EN) failed: %v", tc.name, err)
			}
			if en.Name != tc.wantNameEN {
				t.Errorf("EnrichAgentWithLang(%s, EN).Name = %q, want %q", tc.name, en.Name, tc.wantNameEN)
			}
			if en.Attribute != tc.wantAttr {
				t.Errorf("EnrichAgentWithLang(%s, EN).Attribute = %v, want %v", tc.name, en.Attribute, tc.wantAttr)
			}
			if en.AttributeName != tc.wantAttrEN {
				t.Errorf("EnrichAgentWithLang(%s, EN).AttributeName = %q, want %q", tc.name, en.AttributeName, tc.wantAttrEN)
			}
			if en.Specialty != tc.wantSpec {
				t.Errorf("EnrichAgentWithLang(%s, EN).Specialty = %v, want %v", tc.name, en.Specialty, tc.wantSpec)
			}
			if en.WEngine == nil || en.WEngine.Name != tc.wantWeaponEN {
				t.Errorf("EnrichAgentWithLang(%s, EN).WEngine = %+v, want %q", tc.name, en.WEngine, tc.wantWeaponEN)
			}
			if en.Skin == nil || en.Skin.Name != tc.wantSkinEN {
				t.Errorf("EnrichAgentWithLang(%s, EN).Skin = %+v, want %q", tc.name, en.Skin, tc.wantSkinEN)
			}
			if len(en.Mindscapes) != 6 {
				t.Errorf("EnrichAgentWithLang(%s, EN).Mindscapes len = %d, want 6", tc.name, len(en.Mindscapes))
			}
			if len(en.Skills) < tc.wantMinSkills {
				t.Errorf("EnrichAgentWithLang(%s, EN).Skills len = %d, want >= %d", tc.name, len(en.Skills), tc.wantMinSkills)
			}
			if len(en.SkillGroups) != 6 {
				t.Errorf("EnrichAgentWithLang(%s, EN).SkillGroups len = %d, want 6", tc.name, len(en.SkillGroups))
			}

			ru, err := EnrichAgentWithLang(tc.raw, LangRU)
			if err != nil {
				t.Fatalf("EnrichAgentWithLang(%s, RU) failed: %v", tc.name, err)
			}
			if ru.Name != tc.wantNameRU {
				t.Errorf("EnrichAgentWithLang(%s, RU).Name = %q, want %q", tc.name, ru.Name, tc.wantNameRU)
			}
			if ru.AttributeName != tc.wantAttrRU {
				t.Errorf("EnrichAgentWithLang(%s, RU).AttributeName = %q, want %q", tc.name, ru.AttributeName, tc.wantAttrRU)
			}
			if ru.WEngine == nil || ru.WEngine.Name != tc.wantWeaponRU {
				t.Errorf("EnrichAgentWithLang(%s, RU).WEngine = %+v, want %q", tc.name, ru.WEngine, tc.wantWeaponRU)
			}
		})
	}

	t.Run("Sunbringer UIStats", func(t *testing.T) {
		sun, err := EnrichAgentWithLang(&zzz.AvatarData{ID: 1601, Level: 60, PromotionLevel: 6, CoreSkillEnhancement: 6}, LangEN)
		if err != nil {
			t.Fatalf("EnrichAgentWithLang(1601) failed: %v", err)
		}
		if sun.UIStats.AttributeDMGBonus.PropertyID != PropFireDMGBonus {
			t.Errorf("Sunbringer UIStats.AttributeDMGBonus.PropertyID = %v, want %v", sun.UIStats.AttributeDMGBonus.PropertyID, PropFireDMGBonus)
		}
		hasSharpCrit := false
		for _, stat := range sun.UIStats.List() {
			if stat.PropertyID == PropBaseSharpCritDMG {
				hasSharpCrit = true
			}
			if stat.PropertyID == PropBaseEpRecover || stat.PropertyID == PropBaseEnergyRegen {
				t.Errorf("Sunbringer UIStats.List() unexpectedly included energy regen stat %v", stat.PropertyID)
			}
		}
		if !hasSharpCrit {
			t.Errorf("Sunbringer UIStats.List() missing SharpCritDMG")
		}
	})

	t.Run("Robin skill group classification", func(t *testing.T) {
		robin, err := EnrichAgentWithLang(&zzz.AvatarData{ID: 1661, Level: 60}, LangEN)
		if err != nil {
			t.Fatalf("EnrichAgentWithLang(1661) failed: %v", err)
		}
		wantGroup := map[string]SkillType{
			"Special Attack: Songs in Harmony":    SkillTypeSpecial,
			"EX Special Attack: Seismic Chorus":   SkillTypeSpecial,
			"Entry Skill: Moment of Starglow":     SkillTypeAssist,
			"Counter Assist: Neverending Harmony": SkillTypeAssist,
		}
		for _, sk := range robin.Skills {
			if want, ok := wantGroup[sk.Name]; ok && sk.Type != want {
				t.Errorf("Robin skill %q Type = %v, want %v", sk.Name, sk.Type, want)
			}
		}
	})
}

func TestEnrich_Patch34_PotentialVisionsAndProfileAssets(t *testing.T) {
	pvCases := []struct {
		id         int
		wantNameEN string
	}{
		{1101, "Koleda"},
		{1331, "Vivian"},
		{1391, "Ju Fufu"},
	}

	for _, tc := range pvCases {
		for _, lang := range []Language{LangEN, LangRU} {
			agent, err := EnrichAgentWithLang(&zzz.AvatarData{
				ID:        tc.id,
				Level:     60,
				UpgradeID: tc.id*100 + 5,
			}, lang)
			if err != nil {
				t.Fatalf("EnrichAgentWithLang(%d, %s) failed: %v", tc.id, lang, err)
			}
			if agent.PotentialVision == nil || !agent.PotentialVision.IsUnlocked || len(agent.PotentialVision.Nodes) != 6 {
				t.Fatalf("agent %d (%s) PotentialVision = %+v, want 6 unlocked nodes", tc.id, lang, agent.PotentialVision)
			}
			last := agent.PotentialVision.Nodes[5]
			if last.Title == "" || strings.HasPrefix(last.Title, "AwakenAbilityName_") {
				t.Errorf("agent %d (%s) PV node title empty or unlocalized: %q", tc.id, lang, last.Title)
			}
			if last.Description == "" || last.LevelName == "" {
				t.Errorf("agent %d (%s) PV node missing description or level name: %+v", tc.id, lang, last)
			}
		}
	}

	rawProfile := &zzz.Profile{
		Region: "Europe",
		PlayerInfo: zzz.PlayerInfo{
			SocialDetail: &zzz.SocialDetail{
				ProfileDetail: &zzz.ProfileDetail{
					UID:           1504687050,
					Nickname:      "Proxy",
					Level:         60,
					ProfileID:     3231601,
					CallingCardID: 3311601,
					TitleInfo: &zzz.TitleInfo{
						Title:     3800265,
						FullTitle: 380026502,
						Args:      []any{1},
					},
				},
				MedalList: []zzz.Medal{
					{MedalIcon: 19001, Value: 100},
				},
			},
		},
	}

	profEN, err := EnrichWithLang(rawProfile, LangEN)
	if err != nil {
		t.Fatalf("EnrichWithLang(EN) failed: %v", err)
	}
	if profEN.Avatar == nil || profEN.Avatar.URL == "" {
		t.Errorf("profEN.Avatar = %+v, want populated URL", profEN.Avatar)
	}
	if profEN.Namecard == nil || profEN.Namecard.URL == "" {
		t.Errorf("profEN.Namecard = %+v, want populated URL", profEN.Namecard)
	}
	if profEN.Title == nil || profEN.Title.Text != "Relic Appraisal: Top 1%" {
		t.Errorf("profEN.Title = %+v, want 'Relic Appraisal: Top 1%%'", profEN.Title)
	}
	if len(profEN.Badges) != 1 || profEN.Badges[0].Title != "Dark Dungeon Survival: Deep Pocket" {
		t.Errorf("profEN.Badges = %+v, want medal 19001 localized title", profEN.Badges)
	}

	profRU, err := EnrichWithLang(rawProfile, LangRU)
	if err != nil {
		t.Fatalf("EnrichWithLang(RU) failed: %v", err)
	}
	if profRU.Title == nil || profRU.Title.Text == "" || profRU.Title.Text == "TitleText_380026502" {
		t.Errorf("profRU.Title = %+v, want localized Russian title", profRU.Title)
	}
	if len(profRU.Badges) != 1 || profRU.Badges[0].Title == "" || profRU.Badges[0].Title == "MedalName19001" {
		t.Errorf("profRU.Badges = %+v, want localized Russian medal title", profRU.Badges)
	}
}
