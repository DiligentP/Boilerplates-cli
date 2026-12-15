package version

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const (
	// DefaultRegistry is the internal Nexus npm repository that serves @diligentp/boil.
	DefaultRegistry = "https://nexus.diligentp.com/repository/npm-public/"
	// RegistryEnv overrides DefaultRegistry.
	RegistryEnv = "BOIL_REGISTRY"

	packagePath = "@diligentp%2Fboil"
)

// Latest returns the `latest` dist-tag of @diligentp/boil from the npm registry at registry.
// A non-empty token is sent as a bearer token to that registry only.
func Latest(registry, token string, client *http.Client) (string, error) {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(registry, "/")+"/"+packagePath, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return "", fmt.Errorf("레지스트리 응답: %s (.npmrc의 토큰 또는 %s 환경변수를 확인하세요)", resp.Status, TokenEnv)
		}
		return "", fmt.Errorf("레지스트리 응답: %s", resp.Status)
	}
	var meta struct {
		DistTags map[string]string `json:"dist-tags"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return "", fmt.Errorf("레지스트리 응답을 해석하지 못했습니다: %w", err)
	}
	latest := meta.DistTags["latest"]
	if latest == "" {
		return "", errors.New("레지스트리에 latest 태그가 없습니다")
	}
	return latest, nil
}
