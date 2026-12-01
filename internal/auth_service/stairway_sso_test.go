package auth_service

import (
	"encoding/json"
	"testing"

	"clustta/internal/constants"
)

func TestResolveStairwayUrlsDefaultsAndCustom(t *testing.T) {
	appUrl, studioUrl := resolveStairwayUrls("", "")
	if appUrl != constants.STAIRWAY_PROD_APP_URL || studioUrl != constants.STAIRWAY_PROD_STUDIO_URL {
		t.Fatalf("unexpected prod defaults: %q %q", appUrl, studioUrl)
	}

	devApp, devStudio := resolveStairwayUrls(constants.STAIRWAY_DEV_APP_URL+"/", "")
	if devApp != constants.STAIRWAY_DEV_APP_URL || devStudio != constants.STAIRWAY_DEV_STUDIO_URL {
		t.Fatalf("unexpected dev defaults: %q %q", devApp, devStudio)
	}

	customApp, customStudio := resolveStairwayUrls("https://custom.example.com/", "https://studio.example.com/")
	if customApp != "https://custom.example.com" || customStudio != "https://studio.example.com" {
		t.Fatalf("unexpected custom URLs: %q %q", customApp, customStudio)
	}
}

func TestAccountTokenPreservesStairwayLinkMetadata(t *testing.T) {
	orig := AccountToken{
		SessionId:       "sess_123",
		AuthMode:        AuthModeStudio,
		AuthHost:        "https://clustta.projectstairway.net",
		StairwayAppUrl:  "https://app.projectstairway.net",
		StairwayToken:   "plt_secret",
		DiscordUsername: "maya_anim",
	}
	raw, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded AccountToken
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if decoded.StairwayToken != "plt_secret" || decoded.DiscordUsername != "maya_anim" {
		t.Fatalf("lost stairway fields: %+v", decoded)
	}
}
