//go:build js

package main

import "syscall/js"

// lanRole returns guest when the browser URL contains role=guest.
// Otherwise it returns host.
func lanRole() string {
	params := js.Global().Get("URLSearchParams").New(js.Global().Get("location").Get("search"))
	role := params.Call("get", "role").String()
	if role == "guest" {
		return "guest"
	}
	return "host"
}
