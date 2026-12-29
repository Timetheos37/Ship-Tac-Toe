//go:build !js

package main

import "os"

// onlineRole returns the Online role configured for a native client.
// ONLINE_ROLE accepts guest; every other value selects host.
func onlineRole() string {
	role := os.Getenv("ONLINE_ROLE")
	if role == "guest" {
		return "guest"
	}
	return "host"
}

// hasExplicitOnlineRole reports whether a native guest role is configured.
func hasExplicitOnlineRole() bool {
	return os.Getenv("ONLINE_ROLE") == "guest" || os.Getenv("ONLINE_ROLE") == "host"
}

// setHostRoleURL has no URL to update for a native client.
func setHostRoleURL() {}

// guestURL returns an empty link for a native client.
func guestURL() string {
	return ""
}

// copyGuestURL has no browser clipboard for a native client.
func copyGuestURL(string) {}
