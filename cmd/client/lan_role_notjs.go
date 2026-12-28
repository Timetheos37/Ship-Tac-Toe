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

// hasExplicitLANRole reports whether a native guest role is configured.
func hasExplicitLANRole() bool {
	return os.Getenv("LAN_ROLE") == "guest" || os.Getenv("LAN_ROLE") == "host"
}

// setHostRoleURL has no URL to update for a native client.
func setHostRoleURL() {}

// guestURL returns an empty link for a native client.
func guestURL() string {
	return ""
}

// copyGuestURL has no browser clipboard for a native client.
func copyGuestURL(string) {}
