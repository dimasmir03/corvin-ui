package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"vpnpanel/internal/config"
)

type UpdateStatus struct {
	Enabled         bool      `json:"enabled"`
	CurrentVersion  string    `json:"current_version"`
	LatestVersion   string    `json:"latest_version,omitempty"`
	UpdateAvailable bool      `json:"update_available"`
	ReleaseURL      string    `json:"release_url,omitempty"`
	CheckedAt       time.Time `json:"checked_at"`
	Scheduled       bool      `json:"scheduled"`
	Error           string    `json:"error,omitempty"`
}

type githubRelease struct {
	TagName    string `json:"tag_name"`
	HTMLURL    string `json:"html_url"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

type UpdateService struct {
	cfg       config.UpdateConfig
	client    *http.Client
	mu        sync.Mutex
	scheduled bool
}

func NewUpdateService(cfg config.UpdateConfig) *UpdateService {
	return &UpdateService{
		cfg:    cfg,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *UpdateService) Check(ctx context.Context) (UpdateStatus, error) {
	status := UpdateStatus{Enabled: s.cfg.Enabled, CheckedAt: time.Now().UTC()}
	s.mu.Lock()
	status.Scheduled = s.scheduled
	s.mu.Unlock()

	currentBytes, err := os.ReadFile(s.cfg.VersionFile)
	if err != nil {
		status.CurrentVersion = "unknown"
		status.Error = fmt.Sprintf("cannot read installed version: %v", err)
		return status, errors.New(status.Error)
	}
	status.CurrentVersion = strings.TrimSpace(string(currentBytes))
	current, err := parseVersion(status.CurrentVersion)
	if err != nil {
		status.Error = err.Error()
		return status, err
	}
	if !s.cfg.Enabled {
		status.Error = "updates from the panel are disabled"
		return status, nil
	}

	requestURL := fmt.Sprintf("https://api.github.com/repos/%s/releases?per_page=100", s.cfg.Repository)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return status, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "corvin-ui-update-checker")
	resp, err := s.client.Do(req)
	if err != nil {
		status.Error = err.Error()
		return status, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("GitHub releases returned HTTP %d", resp.StatusCode)
		status.Error = err.Error()
		return status, err
	}

	var releases []githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		status.Error = err.Error()
		return status, err
	}
	var selected githubRelease
	var latest semVersion
	found := false
	for _, release := range releases {
		if release.Draft || release.Prerelease {
			continue
		}
		version, parseErr := parseVersion(release.TagName)
		if parseErr != nil || version.major != current.major {
			continue
		}
		if !found || version.compare(latest) > 0 {
			selected, latest, found = release, version, true
		}
	}
	if !found {
		err = fmt.Errorf("no stable release found for major version %d", current.major)
		status.Error = err.Error()
		return status, err
	}

	status.LatestVersion = selected.TagName
	status.ReleaseURL = selected.HTMLURL
	status.UpdateAvailable = latest.compare(current) > 0
	return status, nil
}

func (s *UpdateService) Start(ctx context.Context) (UpdateStatus, error) {
	s.mu.Lock()
	if s.scheduled {
		s.mu.Unlock()
		return UpdateStatus{}, errors.New("an update is already scheduled")
	}
	s.mu.Unlock()

	status, err := s.Check(ctx)
	if err != nil {
		return status, err
	}
	if !status.UpdateAvailable {
		return status, errors.New("no newer release is available")
	}
	if runtime.GOOS != "linux" {
		return status, errors.New("panel updates are supported only on Linux")
	}
	if _, err := os.Stat(s.cfg.WrapperPath); err != nil {
		return status, fmt.Errorf("update wrapper is unavailable: %w", err)
	}
	systemdRun, err := exec.LookPath("systemd-run")
	if err != nil {
		return status, errors.New("systemd-run is unavailable")
	}

	unitVersion := strings.NewReplacer(".", "-", "+", "-", "_", "-").Replace(strings.TrimPrefix(status.LatestVersion, "v"))
	cmd := exec.CommandContext(
		ctx,
		systemdRun,
		"--unit=corvin-ui-update-"+unitVersion,
		"--collect",
		"--no-block",
		"--property=Type=oneshot",
		"--property=TimeoutStartSec=30min",
		"--property=StandardOutput=append:"+s.cfg.LogFile,
		"--property=StandardError=append:"+s.cfg.LogFile,
		s.cfg.WrapperPath,
		"upgrade",
		status.LatestVersion,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return status, fmt.Errorf("cannot schedule update: %w: %s", err, strings.TrimSpace(string(output)))
	}

	s.mu.Lock()
	s.scheduled = true
	s.mu.Unlock()
	status.Scheduled = true
	return status, nil
}

type semVersion struct {
	major int
	minor int
	patch int
}

func parseVersion(value string) (semVersion, error) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "v")
	if dash := strings.IndexByte(value, '-'); dash >= 0 {
		value = value[:dash]
	}
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return semVersion{}, fmt.Errorf("invalid installed version %q", value)
	}
	numbers := make([]int, 3)
	for i, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return semVersion{}, fmt.Errorf("invalid installed version %q", value)
		}
		numbers[i] = number
	}
	return semVersion{major: numbers[0], minor: numbers[1], patch: numbers[2]}, nil
}

func (v semVersion) compare(other semVersion) int {
	left := []int{v.major, v.minor, v.patch}
	right := []int{other.major, other.minor, other.patch}
	for i := range left {
		if left[i] < right[i] {
			return -1
		}
		if left[i] > right[i] {
			return 1
		}
	}
	return 0
}
