//go:build !js

package main

import "os"

// lanRole returns the LAN role configured for a native client.
// LAN_ROLE accepts guest; every other value selects host.
func lanRole() string {
	role := os.Getenv("LAN_ROLE")
	if role == "guest" {
		return "guest"
	}
	return "host"
}
