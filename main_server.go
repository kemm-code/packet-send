//go:build http

package main

import (
	"packet-replay/internal/config"
)

func init() {
	buildType = config.BuildTypeServer
}
