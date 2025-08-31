package plugin

import (
	"encoding/json"
	"fmt"
	"time"

	"kong-custom-plugin/internal/config"
	"kong-custom-plugin/internal/model"
	"kong-custom-plugin/pkg/redis"

	"github.com/Kong/go-pdk"
)

// Config represents the plugin configuration
type Plugin interface {
	Access(kong *pdk.PDK)
	Response(kong *pdk.PDK)
}

type plugin struct {
	Paths       string
	Redis       config.ReadisConfig
	redisClient *redis.Client
}

func New(paths string, redisConfig *config.ReadisConfig) Plugin {
	var redisClient *redis.Client

	// Initialize Redis client only if config is provided
	if redisConfig != nil {
		client, err := redis.New(*redisConfig)
		if err != nil {
			// Log error but don't fail - plugin should work without Redis
			fmt.Printf("Warning: Failed to connect to Redis: %v\n", err)
			redisClient = nil
		} else {
			redisClient = client
		}
	}

	return &plugin{
		Paths:       paths,
		Redis:       *redisConfig,
		redisClient: redisClient,
	}
}

// Access handles the access phase of the request
func (conf *plugin) Access(kong *pdk.PDK) {
	host, err := kong.Request.GetHeader("host")
	if err != nil {
		kong.Log.Err(fmt.Sprintf("Error reading 'host' header: %s", err.Error()))
		return
	}

	message := conf.Paths
	kong.Log.Info("Accessing plugin")
	kong.Log.Info(fmt.Sprintf("Paths: %s", message))
	conf.redisClient.Set("test", "test", time.Duration(10*time.Hour))
	// Redis operations if client is available
	var requestCount int64 = 0
	if conf.redisClient != nil {
		// Increment request counter
		counterKey := fmt.Sprintf("counter:%s", host)
		count, err := conf.redisClient.Increment(counterKey)
		if err != nil {
			kong.Log.Warn(fmt.Sprintf("Redis error incrementing counter: %v", err))
		} else {
			requestCount = count
		}

		// Store request metadata
		requestKey := fmt.Sprintf("request:%s:%d", host, time.Now().Unix())
		requestData := fmt.Sprintf(`{"host":"%s","message":"%s","timestamp":%d}`, host, message, time.Now().Unix())
		err = conf.redisClient.Set(requestKey, requestData, 300*time.Second) // 5 minutes TTL
		if err != nil {
			kong.Log.Warn(fmt.Sprintf("Redis error storing request data: %v", err))
		}
	}

	// Add custom headers
	kong.Response.SetHeader("X-CUSTOM-HEADER", fmt.Sprintf("Go says %s to %s", message, host))
	if requestCount > 0 {
		kong.Response.SetHeader("X-Request-Count", fmt.Sprintf("%d", requestCount))
	}

	// Block request if message is "block"
	if message == "block" {
		kong.Response.Exit(403, []byte("Request blocked by Go plugin"), nil)
		return
	}

	kong.Response.Exit(200, []byte("Request allowed by Go plugin"), nil)
}

// Response handles the response phase
func (conf *plugin) Response(kong *pdk.PDK) {
	// Create structured payload using model
	payload := model.NewPayload("Success")

	// Marshal to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		kong.Log.Err(fmt.Sprintf("Error marshaling JSON response: %s", err.Error()))
		// Create error payload
		errorPayload := model.ErrorPayload("Error", err.Error())
		errorData, _ := json.Marshal(errorPayload)
		kong.Response.Exit(500, errorData, map[string][]string{
			"Content-Type": {"application/json"},
		})
		return
	}

	// Set JSON response headers
	kong.Response.SetHeader("Content-Type", "application/json")
	kong.Response.SetHeader("X-RESPONSE-FROM-GO", "Processed by Go plugin")

	// Get current status
	status, err := kong.Response.GetStatus()
	if err != nil {
		kong.Log.Err(fmt.Sprintf("Error getting response status: %s", err.Error()))
	}

	kong.Response.Exit(status, jsonData, map[string][]string{
		"Content-Type": {"application/json"},
	})
}
