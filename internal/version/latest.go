package version

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

const (
	// DefaultReleaseURL is the GitHub API endpoint for the latest boil release.
	DefaultReleaseURL = "https://api.github.com/repos/DiligentP/Boilerplates-cli/releases/latest"
	// ReleaseURLEnv overrides DefaultReleaseURL.
	ReleaseURLEnv = "BOIL_RELEASE_URL"
)

// Latest returns the tag name of the latest release served at url (GitHub releases API format).
func Latest(url string, client *http.Client) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
			return "", fmt.Errorf("릴리즈 응답: %s (GitHub API 요청 한도를 초과했을 수 있습니다)", resp.Status)
		}
		return "", fmt.Errorf("릴리즈 응답: %s", resp.Status)
	}
	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", fmt.Errorf("릴리즈 응답을 해석하지 못했습니다: %w", err)
	}
	if release.TagName == "" {
		return "", errors.New("최신 릴리즈에 tag_name이 없습니다")
	}
	return release.TagName, nil
}
