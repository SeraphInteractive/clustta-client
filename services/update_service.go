package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"clustta/internal/constants"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// UpdateService checks for, downloads, verifies, and launches application updates.
type UpdateService struct {
	installing atomic.Bool
}

// UpdateInfo is returned to the frontend after an update check.
type UpdateInfo struct {
	Available      bool   `json:"available"`
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	NotesUrl       string `json:"notes_url"`
	ReleaseNotes   string `json:"release_notes"`
	Required       bool   `json:"required"`
	Channel        string `json:"channel"`
	// Action: "store", "self-install", or "manual".
	Action         string `json:"action"`
	TargetUrl      string `json:"target_url"`
	PackageKind    string `json:"package_kind"`
	DownloadUrl    string `json:"download_url"`
	DownloadSha256 string `json:"download_sha256"`
	CanSelfInstall bool   `json:"can_self_install"`
}

// UpdateInstallResult describes the outcome of DownloadAndInstallUpdate.
type UpdateInstallResult struct {
	StartedRelaunch bool   `json:"started_relaunch"`
	OpenedInstaller bool   `json:"opened_installer"`
	FilePath        string `json:"file_path"`
	Message         string `json:"message"`
}

type updatePlatformAsset struct {
	Url    string `json:"url"`
	Sha256 string `json:"sha256"`
	Size   int64  `json:"size,omitempty"`
}

// updateManifest is the JSON document published with each release.
type updateManifest struct {
	Version        string                         `json:"version"`
	MinimumVersion string                         `json:"minimum_version"`
	NotesUrl       string                         `json:"notes_url"`
	ReleaseNotes   string                         `json:"release_notes"`
	Platforms      map[string]updatePlatformAsset `json:"platforms"`
}

// CheckForUpdate compares the published manifest against the running version.
// On any failure it returns an UpdateInfo with Available=false.
func (s *UpdateService) CheckForUpdate() (UpdateInfo, error) {
	return s.checkForUpdateWithURL(constants.UPDATE_MANIFEST_URL)
}

func (s *UpdateService) checkForUpdateWithURL(manifestURL string) (UpdateInfo, error) {
	current := constants.VERSION
	channel := (&AppService{}).GetChannel()

	info := UpdateInfo{
		Available:      false,
		CurrentVersion: current,
		Channel:        channel,
		Action:         "none",
	}

	if current == "" || current == "dev" {
		return info, nil
	}

	manifest, err := fetchManifest(manifestURL)
	if err != nil {
		return info, err
	}

	info.LatestVersion = manifest.Version
	info.NotesUrl = manifest.NotesUrl
	info.ReleaseNotes = manifest.ReleaseNotes

	if compareVersions(manifest.Version, current) <= 0 {
		return info, nil
	}

	info.Available = true
	info.Required = manifest.MinimumVersion != "" &&
		compareVersions(current, manifest.MinimumVersion) < 0

	switch channel {
	case "msstore":
		info.Action = "store"
		info.TargetUrl = msStoreURL()
		return info, nil
	case "mas":
		info.Action = "store"
		info.TargetUrl = masStoreURL()
		return info, nil
	case "flathub":
		info.Action = "manual"
		info.TargetUrl = flathubURL()
		return info, nil
	}

	kind, asset, ok := selectPlatformAsset(manifest.Platforms, runtime.GOOS, os.Getenv("APPIMAGE"), hasDebianDpkg())
	if ok && isAllowedUpdateURL(asset.Url) {
		info.PackageKind = kind
		info.DownloadUrl = asset.Url
		info.DownloadSha256 = asset.Sha256
		info.CanSelfInstall = true
		info.Action = "self-install"
		info.TargetUrl = asset.Url
	} else {
		info.Action = "manual"
		info.TargetUrl = downloadPageURL()
	}

	return info, nil
}

// DownloadAndInstallUpdate downloads the release asset, verifies its SHA-256 digest,
// and installs or launches the platform package.
func (s *UpdateService) DownloadAndInstallUpdate() (UpdateInstallResult, error) {
	if !s.installing.CompareAndSwap(false, true) {
		return UpdateInstallResult{}, errors.New("an update is already downloading")
	}
	defer s.installing.Store(false)

	info, err := s.checkForUpdateWithURL(constants.UPDATE_MANIFEST_URL)
	if err != nil {
		return UpdateInstallResult{}, err
	}
	if !info.Available || !info.CanSelfInstall || info.DownloadUrl == "" {
		return UpdateInstallResult{}, errors.New("no automatic update package is available for this platform")
	}
	if !isAllowedUpdateURL(info.DownloadUrl) {
		return UpdateInstallResult{}, errors.New("update download URL host is not permitted")
	}

	emitUpdateProgress("downloading", 0, 0, 0)
	tempFile, err := downloadAndVerifyAsset(info.DownloadUrl, info.DownloadSha256, info.PackageKind)
	if err != nil {
		return UpdateInstallResult{}, err
	}

	emitUpdateProgress("installing", 100, 0, 0)
	return applyDownloadedUpdate(info.PackageKind, info.LatestVersion, tempFile)
}

func selectPlatformAsset(platforms map[string]updatePlatformAsset, goos, appImageEnv string, isDebian bool) (string, updatePlatformAsset, bool) {
	if len(platforms) == 0 {
		return "", updatePlatformAsset{}, false
	}
	var order []string
	switch goos {
	case "windows":
		order = []string{"windows"}
	case "darwin":
		order = []string{"darwin"}
	case "linux":
		if strings.TrimSpace(appImageEnv) != "" {
			order = []string{"linux_appimage", "linux_deb", "linux_rpm"}
		} else if isDebian {
			order = []string{"linux_deb", "linux_appimage", "linux_rpm"}
		} else {
			order = []string{"linux_appimage", "linux_rpm", "linux_deb"}
		}
	}
	for _, key := range order {
		if asset, ok := platforms[key]; ok && strings.TrimSpace(asset.Url) != "" {
			return key, asset, true
		}
	}
	return "", updatePlatformAsset{}, false
}

func isAllowedUpdateURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	allowed := []string{
		"github.com",
		"objects.githubusercontent.com",
		"release-assets.githubusercontent.com",
		"github-releases.githubusercontent.com",
		"seraphinteractive.github.io",
	}
	for _, candidate := range allowed {
		if host == candidate || strings.HasSuffix(host, "."+candidate) {
			return true
		}
	}
	return false
}

func downloadAndVerifyAsset(downloadURL, expectedSha256, packageKind string) (string, error) {
	client := &http.Client{Timeout: 10 * time.Minute}
	req, err := http.NewRequest(http.MethodGet, downloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", constants.USER_AGENT)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("update download returned status %d", resp.StatusCode)
	}

	ext := packageExt(packageKind)
	tempDir := filepath.Join(os.TempDir(), "stairway-clustta-updates")
	if err := os.MkdirAll(tempDir, 0o755); err != nil {
		return "", err
	}
	outFile, err := os.CreateTemp(tempDir, "clustta-update-*"+ext)
	if err != nil {
		return "", err
	}
	tempPath := outFile.Name()
	success := false
	defer func() {
		outFile.Close()
		if !success {
			_ = os.Remove(tempPath)
		}
	}()

	hasher := sha256.New()
	total := resp.ContentLength
	var downloaded int64
	buf := make([]byte, 64*1024)
	lastEmit := time.Now()

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := outFile.Write(buf[:n]); writeErr != nil {
				return "", writeErr
			}
			_, _ = hasher.Write(buf[:n])
			downloaded += int64(n)
			if time.Since(lastEmit) >= 120*time.Millisecond {
				pct := 0
				if total > 0 {
					pct = int((downloaded * 100) / total)
					if pct > 99 {
						pct = 99
					}
				}
				emitUpdateProgress("downloading", pct, downloaded, total)
				lastEmit = time.Now()
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", fmt.Errorf("download interrupted: %w", readErr)
		}
	}

	if err := outFile.Close(); err != nil {
		return "", err
	}

	emitUpdateProgress("verifying", 99, downloaded, total)
	actualSha := hex.EncodeToString(hasher.Sum(nil))
	if trimmedExpected := strings.TrimSpace(strings.ToLower(expectedSha256)); trimmedExpected != "" {
		if actualSha != trimmedExpected {
			return "", fmt.Errorf("checksum mismatch: expected %s, got %s", trimmedExpected, actualSha)
		}
	}

	success = true
	return tempPath, nil
}

func applyDownloadedUpdate(packageKind, latestVersion, downloadedPath string) (UpdateInstallResult, error) {
	switch packageKind {
	case "linux_appimage":
		if target := strings.TrimSpace(os.Getenv("APPIMAGE")); target != "" {
			if err := os.Chmod(downloadedPath, 0o755); err != nil {
				return UpdateInstallResult{}, err
			}
			staged := target + ".new"
			if err := copyFile(downloadedPath, staged, 0o755); err != nil {
				return UpdateInstallResult{}, err
			}
			_ = os.Remove(downloadedPath)
			if err := os.Rename(staged, target); err != nil {
				_ = os.Remove(staged)
				return UpdateInstallResult{}, fmt.Errorf("failed replacing AppImage at %s: %w", target, err)
			}
			cmd := exec.Command(target)
			if err := cmd.Start(); err != nil {
				return UpdateInstallResult{}, fmt.Errorf("updated AppImage saved cleanly, but relaunch failed: %w", err)
			}
			scheduleAppQuit()
			return UpdateInstallResult{
				StartedRelaunch: true,
				FilePath:        target,
				Message:         fmt.Sprintf("Updated to v%s. Relaunching Clustta...", latestVersion),
			}, nil
		}
		if err := os.Chmod(downloadedPath, 0o755); err != nil {
			return UpdateInstallResult{}, err
		}
		dest := moveToDownloadsIfWritable(downloadedPath, fmt.Sprintf("clustta-%s-linux-x86_64.AppImage", latestVersion))
		_ = openWithSystem(dest)
		return UpdateInstallResult{
			OpenedInstaller: true,
			FilePath:        dest,
			Message:         fmt.Sprintf("Downloaded v%s AppImage to %s", latestVersion, dest),
		}, nil

	case "linux_deb", "linux_rpm":
		ext := packageExt(packageKind)
		dest := moveToDownloadsIfWritable(downloadedPath, fmt.Sprintf("clustta-%s-linux%s", latestVersion, ext))
		_ = openWithSystem(dest)
		return UpdateInstallResult{
			OpenedInstaller: true,
			FilePath:        dest,
			Message:         fmt.Sprintf("Downloaded v%s package to %s. Complete installation in your package manager.", latestVersion, dest),
		}, nil

	case "windows":
		dest := moveToDownloadsIfWritable(downloadedPath, fmt.Sprintf("clustta-%s-setup.exe", latestVersion))
		if err := openWithSystem(dest); err != nil {
			return UpdateInstallResult{}, fmt.Errorf("installer saved at %s, but launch failed: %w", dest, err)
		}
		scheduleAppQuit()
		return UpdateInstallResult{
			StartedRelaunch: true,
			OpenedInstaller: true,
			FilePath:        dest,
			Message:         fmt.Sprintf("Launching v%s installer...", latestVersion),
		}, nil

	case "darwin":
		dest := moveToDownloadsIfWritable(downloadedPath, fmt.Sprintf("clustta-%s-macos.dmg", latestVersion))
		if err := openWithSystem(dest); err != nil {
			return UpdateInstallResult{}, fmt.Errorf("disk image saved at %s, but launch failed: %w", dest, err)
		}
		return UpdateInstallResult{
			OpenedInstaller: true,
			FilePath:        dest,
			Message:         fmt.Sprintf("Opened v%s macOS disk image from %s. Drag Clustta to Applications to finish updating.", latestVersion, dest),
		}, nil
	}

	return UpdateInstallResult{FilePath: downloadedPath, Message: "Update downloaded to " + downloadedPath}, nil
}

func packageExt(packageKind string) string {
	switch packageKind {
	case "windows":
		return ".exe"
	case "darwin":
		return ".dmg"
	case "linux_deb":
		return ".deb"
	case "linux_rpm":
		return ".rpm"
	case "linux_appimage":
		return ".AppImage"
	default:
		return ".bin"
	}
}

func hasDebianDpkg() bool {
	_, err := os.Stat("/etc/debian_version")
	return err == nil
}

func moveToDownloadsIfWritable(srcPath, targetName string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return srcPath
	}
	downloadsDir := filepath.Join(home, "Downloads")
	if info, statErr := os.Stat(downloadsDir); statErr == nil && info.IsDir() {
		destPath := filepath.Join(downloadsDir, targetName)
		if copyErr := copyFile(srcPath, destPath, 0o755); copyErr == nil {
			_ = os.Remove(srcPath)
			return destPath
		}
	}
	return srcPath
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}

func openWithSystem(target string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("cmd", "/c", "start", "", target).Start()
	case "darwin":
		return exec.Command("open", target).Start()
	default:
		return exec.Command("xdg-open", target).Start()
	}
}

func scheduleAppQuit() {
	if app := application.Get(); app != nil {
		go func() {
			time.Sleep(450 * time.Millisecond)
			app.Quit()
		}()
	}
}

func emitUpdateProgress(stage string, percentage int, downloadedBytes, totalBytes int64) {
	if app := application.Get(); app != nil {
		app.Event.Emit("update:progress", map[string]interface{}{
			"stage":            stage,
			"percentage":       percentage,
			"downloaded_bytes": downloadedBytes,
			"total_bytes":      totalBytes,
		})
	}
}

// fetchManifest downloads and decodes the update manifest.
func fetchManifest(manifestURL string) (updateManifest, error) {
	var manifest updateManifest

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodGet, manifestURL, nil)
	if err != nil {
		return manifest, err
	}
	req.Header.Set("User-Agent", constants.USER_AGENT)

	resp, err := client.Do(req)
	if err != nil {
		return manifest, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return manifest, fmt.Errorf("update manifest request failed: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1 MiB cap
	if err != nil {
		return manifest, err
	}
	if err := json.Unmarshal(body, &manifest); err != nil {
		return manifest, err
	}
	return manifest, nil
}

// msStoreURL returns a Microsoft Store deep link for the published product.
func msStoreURL() string {
	if constants.MS_STORE_PRODUCT_ID != "" {
		return "ms-windows-store://pdp/?productid=" + constants.MS_STORE_PRODUCT_ID
	}
	return constants.RELEASES_PAGE_URL
}

// masStoreURL returns a Mac App Store deep link for the published app.
func masStoreURL() string {
	if constants.MAS_APP_ID != "" {
		return "macappstore://apps.apple.com/app/id" + constants.MAS_APP_ID
	}
	return constants.RELEASES_PAGE_URL
}

// flathubURL returns the Flathub page for the app.
func flathubURL() string {
	if constants.FLATHUB_APP_ID != "" {
		return "https://flathub.org/apps/" + constants.FLATHUB_APP_ID
	}
	return constants.RELEASES_PAGE_URL
}

// downloadPageURL returns the release download page for direct installs.
func downloadPageURL() string {
	return constants.RELEASES_PAGE_URL
}

// compareVersions compares two dotted versions, ignoring a leading "v" and any
// pre-release/build suffix (after "-" or "+"). Returns -1, 0 or 1.
func compareVersions(a, b string) int {
	pa := parseVersion(a)
	pb := parseVersion(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var na, nb int
		if i < len(pa) {
			na = pa[i]
		}
		if i < len(pb) {
			nb = pb[i]
		}
		if na != nb {
			if na < nb {
				return -1
			}
			return 1
		}
	}
	return 0
}

// parseVersion extracts the numeric components of a semantic-ish version.
func parseVersion(v string) []int {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if idx := strings.IndexAny(v, "-+"); idx != -1 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	nums := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			n = 0
		}
		nums = append(nums, n)
	}
	return nums
}
