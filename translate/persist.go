package translate

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	//"sync"
	"time"
)

const (
	stateFileName = "dlx_state.json"
	stateTTL      = 23 * time.Hour
)

var cookieURLs = []string{
	"https://www.deepl.com/",
	"https://www.deepl.com/translator",
	"https://oneshot-free.www.deepl.com/",
	"https://oneshot-pro.www.deepl.com/",
	"https://oneshot-free.www.deepl.com/v1/translate",
	"https://oneshot-pro.www.deepl.com/v1/translate",
}

var (
	stateDir         string
	stateRefreshedAt time.Time
)

func init() {
	if exe, err := os.Executable(); err == nil {
		stateDir = filepath.Dir(exe)
	}
	loadState()
}

func currentStateDir() string {
	d := stateDir
	return d
}

type persistedState struct {
	InstanceID  string                    `json:"instance_id"`
	RefreshedAt time.Time                 `json:"refreshed_at"`
	SessionID   string                    `json:"session_id,omitempty"`
	Cookies     map[string][]*http.Cookie `json:"cookies,omitempty"`
	AppVersion  *persistedAppVersion      `json:"app_version,omitempty"`
}

type persistedAppVersion struct {
	Version     string    `json:"version"`
	FetchedAt   time.Time `json:"fetched_at"`
	AttemptedAt time.Time `json:"attempted_at"`
}

func ReloadState() { loadState() }

func loadState() {
	dir := currentStateDir()
	if dir == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(dir, stateFileName))
	if err != nil {
		return
	}
	var s persistedState
	if err := json.Unmarshal(data, &s); err != nil {
		return
	}

	if s.InstanceID != "" {
		instanceID = s.InstanceID
	}

	expired := s.RefreshedAt.IsZero() || time.Since(s.RefreshedAt) >= stateTTL
	if expired {
		return
	}
	if s.SessionID != "" {
		sessionID = s.SessionID
	}

	stateRefreshedAt = s.RefreshedAt

	loadedCookies := false
	if len(s.Cookies) > 0 {
		jar := sharedCookieJar()
		for rawURL, cookies := range s.Cookies {
			u, err := url.Parse(rawURL)
			if err != nil || len(cookies) == 0 {
				continue
			}
			jar.SetCookies(u, cookies)
			loadedCookies = true
		}
	}

	if loadedCookies {
		cookieWarmer.Do(func() {})
	}

	if s.AppVersion != nil && isValidAppVersion(s.AppVersion.Version) {
		p := &iosAppVersionProvider
		p.mu.Lock()
		p.version = s.AppVersion.Version
		p.fetchedAt = s.AppVersion.FetchedAt
		p.attemptedAt = s.AppVersion.AttemptedAt
		p.mu.Unlock()
	}
}

func PersistState() error {
	dir := currentStateDir()
	if dir == "" {
		return nil
	}

	now := time.Now()
	expired := !stateRefreshedAt.IsZero() && now.Sub(stateRefreshedAt) >= stateTTL

	if stateRefreshedAt.IsZero() || expired {
		stateRefreshedAt = now
	}

	s := persistedState{
		InstanceID:  instanceID,
		RefreshedAt: stateRefreshedAt,
	}
	
	if !expired {
		s.SessionID = sessionID

		jar := sharedCookieJar()
		s.Cookies = make(map[string][]*http.Cookie, len(cookieURLs))
		for _, rawURL := range cookieURLs {
			u, err := url.Parse(rawURL)
			if err != nil {
				continue
			}
			if cookies := jar.Cookies(u); len(cookies) > 0 {
				s.Cookies[rawURL] = cookies
			}
		}

		p := &iosAppVersionProvider
		p.mu.Lock()
		s.AppVersion = &persistedAppVersion{
			Version:     p.version,
			FetchedAt:   p.fetchedAt,
			AttemptedAt: p.attemptedAt,
		}
		p.mu.Unlock()
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := filepath.Join(dir, stateFileName+".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, stateFileName))
}
