//go:build js

package main

import "syscall/js"

// onlineRole returns guest when the browser URL contains role=guest.
// Otherwise it returns host.
func onlineRole() string {
	params := js.Global().Get("URLSearchParams").New(js.Global().Get("location").Get("search"))
	role := params.Call("get", "role").String()
	if role == "guest" {
		return "guest"
	}
	return "host"
}

// hasExplicitOnlineRole reports whether the browser URL explicitly selects a Online role.
func hasExplicitOnlineRole() bool {
	params := js.Global().Get("URLSearchParams").New(js.Global().Get("location").Get("search"))
	role := params.Call("get", "role")
	return role.Type() == js.TypeString && (role.String() == "host" || role.String() == "guest")
}

// setHostRoleURL updates the browser URL to select the host role.
func setHostRoleURL() {
	location := js.Global().Get("location")
	params := js.Global().Get("URLSearchParams").New(location.Get("search"))
	params.Call("set", "role", "host")
	room := params.Call("get", "room")
	if room.Type() != js.TypeString || room.String() == "" {
		params.Call("set", "room", randomRoomCode())
	}
	history := js.Global().Get("history")
	history.Call("replaceState", js.Null(), "", location.Get("pathname").String()+"?"+params.Call("toString").String())
}

// guestURL returns the current browser URL with role=guest.
func guestURL() string {
	location := js.Global().Get("location")
	params := js.Global().Get("URLSearchParams").New(location.Get("search"))
	params.Call("set", "role", "guest")
	return location.Get("protocol").String() + "//" + location.Get("host").String() +
		location.Get("pathname").String() + "?" + params.Call("toString").String()
}

// randomRoomCode creates a short browser-generated room code.
func randomRoomCode() string {
	const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"
	values := js.Global().Get("Uint8Array").New(6)
	js.Global().Get("crypto").Call("getRandomValues", values)
	code := make([]byte, 6)
	for i := 0; i < len(code); i++ {
		code[i] = alphabet[values.Index(i).Int()%len(alphabet)]
	}
	return string(code)
}

// copyGuestURL copies text with the browser Clipboard API.
func copyGuestURL(text string) {
	navigator := js.Global().Get("navigator")
	clipboard := navigator.Get("clipboard")
	if clipboard.Type() == js.TypeObject {
		clipboard.Call("writeText", text)
	}
}
