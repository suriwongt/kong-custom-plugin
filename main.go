/*
	A "hello world" plugin in Go,
	which reads a request header and sets a response header.
*/

package main

import (
	"github.com/Kong/go-pdk"
	"github.com/Kong/go-pdk/server"

	"kong-custom-plugin/internal/config"
	"kong-custom-plugin/internal/plugin"
)

var _plugin plugin.Plugin

func main() {
	server.StartServer(New, config.PluginVersion, config.PluginPriority)
}

type Config struct {
	Paths string              `json:"paths"`
	Redis config.ReadisConfig `json:"redis"`
}

func New() interface{} {
	return &Config{}
}

func (conf Config) Access(kong *pdk.PDK) {
	if _plugin == nil {
		_plugin = plugin.New(conf.Paths, &config.ReadisConfig{})
	}
	kong.Response.SetHeader("X-Use-Redis", "true")
	_plugin.Access(kong)
}

func (conf Config) Response(kong *pdk.PDK) {
	if _plugin == nil {
		_plugin = plugin.New(conf.Paths, &config.ReadisConfig{})
	}
	_plugin.Response(kong)
}
