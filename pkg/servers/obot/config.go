package obot

import (
	"context"
	"fmt"
	"net/http"

	"github.com/obot-platform/nanobot/pkg/mcp"
)

type Config struct {
	BaseURL    string
	AuthHeader string
}

// PlatformURL returns the URL injected by the platform. The previous setting
// stays readable while platform and Nanobot image versions are rolled out.
func PlatformURL(env map[string]string) string {
	if url, configured := env["FRAGAI_URL"]; configured {
		return url
	}
	return env["OBOT_URL"]
}

func GetConfig(ctx context.Context) (Config, error) {
	session := mcp.SessionFromContext(ctx)
	if session == nil {
		return Config{}, fmt.Errorf("no session found")
	}

	envMap := session.GetEnvMap()
	baseURL := PlatformURL(envMap)
	if baseURL == "" {
		return Config{}, fmt.Errorf("FRAGAI_URL is not configured")
	}

	var authHeader string
	if apiKey := envMap["MCP_API_KEY"]; apiKey != "" {
		authHeader = "Bearer " + apiKey
	}

	return Config{
		BaseURL:    baseURL,
		AuthHeader: authHeader,
	}, nil
}

func ApplyAuth(req *http.Request, cfg Config) {
	if cfg.AuthHeader != "" {
		req.Header.Set("Authorization", cfg.AuthHeader)
	}
}
