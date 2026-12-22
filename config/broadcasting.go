package config

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
)

func init() {
	config := facades.Config()
	config.Add("broadcasting", map[string]any{
		"default": config.Env("BROADCAST_CONNECTION", "log"),

		"connections": map[string]any{
			"pusher": map[string]any{
				"driver":  "pusher",
				"key":     config.Env("PUSHER_APP_KEY", ""),
				"secret":  config.Env("PUSHER_APP_SECRET", ""),
				"app_id":  config.Env("PUSHER_APP_ID", ""),
				"options": map[string]any{
					"cluster": config.Env("PUSHER_APP_CLUSTER", "mt1"),
					"host":    config.Env("PUSHER_HOST", ""),
					"port":    config.Env("PUSHER_PORT", 443),
					"scheme":  config.Env("PUSHER_SCHEME", "https"),
				},
			},
			"log": map[string]any{
				"driver": "log",
			},
			"null": map[string]any{
				"driver": "null",
			},
		},

		"auth": map[string]any{
			"enabled":    config.Env("BROADCAST_AUTH_ENABLED", true),
			"path":       config.Env("BROADCAST_AUTH_PATH", "/broadcasting/auth"),
			"middleware": []contractshttp.Middleware{},
		},
	})
}
