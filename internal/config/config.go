package config

// Constants for plugin metadata
const (
	PluginName     = "myplugin"
	PluginVersion  = "1.0.0"
	PluginPriority = 1
)

// PluginInfo represents the plugin metadata for Kong
type PluginInfo struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Priority int    `json:"priority"`
}

type ReadisConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}
