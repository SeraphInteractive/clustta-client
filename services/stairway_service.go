package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"clustta/internal/auth_service"
	"clustta/internal/constants"
)

// StairwayService proxies Project Stairway roster, role grant, and Clustta permission
// override calls using the linked Discord session stored in the OS keyring.
type StairwayService struct{}

type StairwayPreset struct {
	AppUrl    string `json:"appUrl"`
	StudioUrl string `json:"studioUrl"`
}

type StairwayPresets struct {
	Prod StairwayPreset `json:"prod"`
	Dev  StairwayPreset `json:"dev"`
}

type StairwaySessionStatus struct {
	Linked          bool   `json:"linked"`
	AppUrl          string `json:"appUrl"`
	StudioUrl       string `json:"studioUrl"`
	DiscordUsername string `json:"discordUsername"`
}

type StairwayClusttaCapabilities struct {
	CanDownload           bool `json:"canDownload"`
	CanUpload             bool `json:"canUpload"`
	CanCreateAssets       bool `json:"canCreateAssets"`
	CanManageDependencies bool `json:"canManageDependencies"`
	CanDelete             bool `json:"canDelete"`
	CanSetReviewStatus    bool `json:"canSetReviewStatus"`
	CanManageTags         bool `json:"canManageTags"`
}

type StairwayClusttaCapabilitiesPatch struct {
	CanDownload           *bool `json:"canDownload,omitempty"`
	CanUpload             *bool `json:"canUpload,omitempty"`
	CanCreateAssets       *bool `json:"canCreateAssets,omitempty"`
	CanManageDependencies *bool `json:"canManageDependencies,omitempty"`
	CanDelete             *bool `json:"canDelete,omitempty"`
	CanSetReviewStatus    *bool `json:"canSetReviewStatus,omitempty"`
	CanManageTags         *bool `json:"canManageTags,omitempty"`
}

type StairwayClusttaOverride struct {
	Enabled          bool                              `json:"enabled"`
	AllDepartments   *bool                             `json:"allDepartments"`
	Departments      []string                          `json:"departments"`
	BrowseDepartment *bool                             `json:"browseDepartment"`
	SoftLockExempt   *bool                             `json:"softLockExempt"`
	Capabilities     *StairwayClusttaCapabilitiesPatch `json:"capabilities"`
}

type StairwayClusttaEffective struct {
	Enabled          bool                       `json:"enabled"`
	StudioRole       string                     `json:"studioRole"`
	AllDepartments   bool                       `json:"allDepartments"`
	Departments      []string                   `json:"departments"`
	BrowseDepartment bool                       `json:"browseDepartment"`
	SoftLockExempt   bool                       `json:"softLockExempt"`
	Capabilities     StairwayClusttaCapabilities `json:"capabilities"`
}

type StairwayRosterMember struct {
	Id               string                   `json:"id"`
	DiscordId        string                   `json:"discordId"`
	Username         string                   `json:"username"`
	ClusttaUsername  string                   `json:"clusttaUsername"`
	AvatarUrl        *string                  `json:"avatarUrl"`
	Role             string                   `json:"role"`
	Specialties      []string                 `json:"specialties"`
	Category         string                   `json:"category"`
	HasOverride      bool                     `json:"hasOverride"`
	Defaults         StairwayClusttaEffective `json:"defaults"`
	Overrides        *StairwayClusttaOverride `json:"overrides"`
	Effective        StairwayClusttaEffective `json:"effective"`
	CanEditRole      bool                     `json:"canEditRole"`
	CanEditOverrides bool                     `json:"canEditOverrides"`
}

type StairwayRosterCandidate struct {
	Id               string   `json:"id"`
	DiscordId        string   `json:"discordId"`
	Username         string   `json:"username"`
	AvatarUrl        *string  `json:"avatarUrl"`
	Role             string   `json:"role"`
	Specialties      []string `json:"specialties"`
	CanEditRole      bool     `json:"canEditRole"`
	CanEditOverrides bool     `json:"canEditOverrides"`
}

type StairwayRosterResponse struct {
	ActorId          string                    `json:"actorId"`
	ActorRole        string                    `json:"actorRole"`
	CanManageRoles   bool                      `json:"canManageRoles"`
	CanEditOverrides bool                      `json:"canEditOverrides"`
	GrantableRoles   []string                  `json:"grantableRoles"`
	Members          []StairwayRosterMember    `json:"members"`
	Candidates       []StairwayRosterCandidate `json:"candidates"`
}

type StairwayPermissionsView struct {
	UserId    string                   `json:"userId"`
	Defaults  StairwayClusttaEffective `json:"defaults"`
	Overrides *StairwayClusttaOverride `json:"overrides"`
	Effective StairwayClusttaEffective `json:"effective"`
	UpdatedAt *string                  `json:"updatedAt"`
}

// GetPresets returns built-in Prod and Dev URLs for Project Stairway.
func (s *StairwayService) GetPresets() StairwayPresets {
	return StairwayPresets{
		Prod: StairwayPreset{
			AppUrl:    constants.STAIRWAY_PROD_APP_URL,
			StudioUrl: constants.STAIRWAY_PROD_STUDIO_URL,
		},
		Dev: StairwayPreset{
			AppUrl:    constants.STAIRWAY_DEV_APP_URL,
			StudioUrl: constants.STAIRWAY_DEV_STUDIO_URL,
		},
	}
}

// GetSessionStatus reports whether the active Clustta session has a linked Stairway API token.
func (s *StairwayService) GetSessionStatus() StairwaySessionStatus {
	acct, err := auth_service.GetActiveAccountToken()
	if err != nil {
		return StairwaySessionStatus{AppUrl: constants.STAIRWAY_PROD_APP_URL, StudioUrl: constants.STAIRWAY_PROD_STUDIO_URL}
	}
	appUrl := strings.TrimRight(acct.StairwayAppUrl, "/")
	if appUrl == "" {
		appUrl = constants.STAIRWAY_PROD_APP_URL
	}
	return StairwaySessionStatus{
		Linked:          acct.StairwayToken != "",
		AppUrl:          appUrl,
		StudioUrl:       acct.AuthHost,
		DiscordUsername: acct.DiscordUsername,
	}
}

// GetRoster returns categorized Stairway studio accounts and optional member candidates.
func (s *StairwayService) GetRoster(search string) (StairwayRosterResponse, error) {
	endpoint := "/api/v1/clustta/roster"
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		endpoint += "?search=" + url.QueryEscape(trimmed)
	}
	var out StairwayRosterResponse
	if err := s.doAPI(http.MethodGet, endpoint, nil, &out); err != nil {
		return StairwayRosterResponse{}, err
	}
	return out, nil
}

// SetMemberRole updates a Discord member's Stairway role and specialties.
func (s *StairwayService) SetMemberRole(userId string, role string, specialties []string, transfer bool) error {
	if strings.TrimSpace(userId) == "" {
		return errors.New("user id is required")
	}
	payload := struct {
		Role        string   `json:"role"`
		Specialties []string `json:"specialties,omitempty"`
		Transfer    bool     `json:"transfer,omitempty"`
	}{
		Role:        role,
		Specialties: specialties,
		Transfer:    transfer,
	}
	return s.doAPI(http.MethodPatch, "/api/v1/users/"+url.PathEscape(userId)+"/role", payload, nil)
}

// UpdateMemberClusttaPermissions saves Clustta permission overrides for a user in Stairway Postgres.
func (s *StairwayService) UpdateMemberClusttaPermissions(userId string, override StairwayClusttaOverride) (StairwayPermissionsView, error) {
	if strings.TrimSpace(userId) == "" {
		return StairwayPermissionsView{}, errors.New("user id is required")
	}
	var out StairwayPermissionsView
	err := s.doAPI(http.MethodPut, "/api/v1/users/"+url.PathEscape(userId)+"/clustta-permissions", override, &out)
	return out, err
}

// ResetMemberClusttaPermissions clears custom overrides so the user falls back to role defaults.
func (s *StairwayService) ResetMemberClusttaPermissions(userId string) (StairwayPermissionsView, error) {
	if strings.TrimSpace(userId) == "" {
		return StairwayPermissionsView{}, errors.New("user id is required")
	}
	var out StairwayPermissionsView
	err := s.doAPI(http.MethodDelete, "/api/v1/users/"+url.PathEscape(userId)+"/clustta-permissions", nil, &out)
	return out, err
}

func (s *StairwayService) doAPI(method, path string, body interface{}, target interface{}) error {
	acct, err := auth_service.GetActiveAccountToken()
	if err != nil {
		return fmt.Errorf("not signed in")
	}
	if acct.StairwayToken == "" {
		return errors.New("reconnect with Discord to manage Stairway roles and permissions")
	}
	baseUrl := strings.TrimRight(acct.StairwayAppUrl, "/")
	if baseUrl == "" {
		baseUrl = constants.STAIRWAY_PROD_APP_URL
	}

	var reqBody io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, baseUrl+path, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+acct.StairwayToken)
	req.Header.Set("Clustta-Agent", constants.USER_AGENT)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach Stairway server: %w", err)
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var problem struct {
			Message string `json:"message"`
			Detail  string `json:"detail"`
			Title   string `json:"title"`
		}
		if json.Unmarshal(rawResp, &problem) == nil {
			if problem.Detail != "" {
				return errors.New(problem.Detail)
			}
			if problem.Message != "" {
				return errors.New(problem.Message)
			}
			if problem.Title != "" {
				return errors.New(problem.Title)
			}
		}
		return fmt.Errorf("Stairway request failed (%d)", resp.StatusCode)
	}

	if target == nil || len(rawResp) == 0 {
		return nil
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rawResp, &envelope); err != nil {
		return err
	}
	if len(envelope.Data) == 0 {
		return nil
	}
	return json.Unmarshal(envelope.Data, target)
}
