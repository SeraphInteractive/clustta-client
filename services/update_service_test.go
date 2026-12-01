package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSelectPlatformAsset(t *testing.T) {
	platforms := map[string]updatePlatformAsset{
		"windows":        {Url: "https://github.com/SeraphInteractive/clustta-client/releases/download/v1.0.0/clustta.exe", Sha256: "aaa"},
		"darwin":         {Url: "https://github.com/SeraphInteractive/clustta-client/releases/download/v1.0.0/clustta.dmg", Sha256: "bbb"},
		"linux_deb":      {Url: "https://github.com/SeraphInteractive/clustta-client/releases/download/v1.0.0/clustta.deb", Sha256: "ccc"},
		"linux_appimage": {Url: "https://github.com/SeraphInteractive/clustta-client/releases/download/v1.0.0/clustta.AppImage", Sha256: "ddd"},
	}

	if kind, _, ok := selectPlatformAsset(platforms, "linux", "/tmp/Clustta.AppImage", true); !ok || kind != "linux_appimage" {
		t.Fatalf("expected linux_appimage when APPIMAGE is set, got %q ok=%v", kind, ok)
	}
	if kind, _, ok := selectPlatformAsset(platforms, "linux", "", true); !ok || kind != "linux_deb" {
		t.Fatalf("expected linux_deb on debian without APPIMAGE, got %q ok=%v", kind, ok)
	}
	if kind, _, ok := selectPlatformAsset(platforms, "windows", "", false); !ok || kind != "windows" {
		t.Fatalf("expected windows asset, got %q ok=%v", kind, ok)
	}
	if kind, _, ok := selectPlatformAsset(platforms, "darwin", "", false); !ok || kind != "darwin" {
		t.Fatalf("expected darwin asset, got %q ok=%v", kind, ok)
	}
}

func TestIsAllowedUpdateURL(t *testing.T) {
	valid := []string{
		"https://github.com/SeraphInteractive/clustta-client/releases/download/v1.0.0/app.AppImage",
		"https://objects.githubusercontent.com/github-production-release-asset/123",
		"https://release-assets.githubusercontent.com/assets/456",
		"https://seraphinteractive.github.io/clustta-client/latest.json",
	}
	for _, u := range valid {
		if !isAllowedUpdateURL(u) {
			t.Fatalf("expected URL %q to be allowed", u)
		}
	}

	invalid := []string{
		"http://github.com/SeraphInteractive/clustta-client/releases/app.exe",
		"https://evil.example.com/payload.exe",
		"",
	}
	for _, u := range invalid {
		if isAllowedUpdateURL(u) {
			t.Fatalf("expected URL %q to be rejected", u)
		}
	}
}

func TestFetchManifestAndCompareVersions(t *testing.T) {
	if compareVersions("0.4.43", "0.4.42") <= 0 {
		t.Fatal("expected 0.4.43 > 0.4.42")
	}
	if compareVersions("v0.4.42", "0.4.42") != 0 {
		t.Fatal("expected v0.4.42 == 0.4.42")
	}

	payload := []byte("installer-bytes")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"version":         "0.4.99",
			"minimum_version": "0.4.40",
			"notes_url":       "https://github.com/SeraphInteractive/clustta-client/releases/tag/v0.4.99",
			"release_notes":   "Discord SSO + Role Granter",
			"platforms": map[string]interface{}{
				"linux_appimage": map[string]string{
					"url":    "https://github.com/SeraphInteractive/clustta-client/releases/download/v0.4.99/clustta.AppImage",
					"sha256": hexSum,
				},
			},
		})
	}))
	defer srv.Close()

	svc := &UpdateService{}
	info, err := svc.checkForUpdateWithURL(srv.URL)
	if err != nil {
		t.Fatalf("checkForUpdateWithURL failed: %v", err)
	}
	if !info.Available || info.LatestVersion != "0.4.99" || info.ReleaseNotes != "Discord SSO + Role Granter" {
		t.Fatalf("unexpected UpdateInfo: %+v", info)
	}
}
