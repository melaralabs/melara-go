package config

import (
	"context"
	"github.com/melaralabs/melara-go/internal/globals"
	"github.com/melaralabs/melara-go/retry"
	"net/http"
	"os"
	"time"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type SDKConfiguration struct {
	Client            HTTPClient
	Security          func(context.Context) (interface{}, error)
	ServerURL         string
	Server            string
	ServerList        map[string]string
	UserAgent         string
	SDKVersion        string
	GenVersion        string
	OpenAPIDocVersion string
	Globals           globals.Globals
	RetryConfig       *retry.Config
	Timeout           *time.Duration
}

func (c *SDKConfiguration) GetServerDetails() (string, map[string]string) {
	if c.ServerURL != "" {
		return c.ServerURL, nil
	}

	if c.Server == "" {
		c.Server = "production"
	}

	return c.ServerList[c.Server], nil
}

func (c *SDKConfiguration) FillGlobalsFromEnv() {
	if value := os.Getenv("MELARA_APP_NAME"); c.Globals.AppName == nil && value != "" {
		c.Globals.AppName = &value
	}
	if value := os.Getenv("MELARA_APP_URL"); c.Globals.AppURL == nil && value != "" {
		c.Globals.AppURL = &value
	}
}
