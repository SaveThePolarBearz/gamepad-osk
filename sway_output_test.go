package main

import "testing"

// A real dual-panel layout: 1080x1920 panels rotated 90 and scaled 1.5, so sway
// reports the logical rect as 1280x720 -- the number the keyboard must size from.
const swayTwoOutputs = `[{"name":"DSI-1","primary":false,"rect":{"x":0,"y":0,"width":1280,"height":720}},` +
	`{"name":"DSI-2","primary":true,"rect":{"x":1280,"y":0,"width":1280,"height":720}}]`

func TestParseSwayOutputsByName(t *testing.T) {
	sizes, ok := parseSwayOutputs([]byte(swayTwoOutputs))
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if got, want := sizes["DSI-1"], [2]int32{1280, 720}; got != want {
		t.Errorf("DSI-1 = %v, want %v", got, want)
	}
	if _, ok := sizes["DSI-9"]; ok {
		t.Error("DSI-9 present, want absent")
	}
}

func TestParseSwayOutputsSkipsUnusable(t *testing.T) {
	if _, ok := parseSwayOutputs([]byte(`[{"name":"DP-1","rect":{"width":0,"height":0}}]`)); ok {
		t.Error("ok = true for a zero-size output, want false")
	}
}

func TestParseSwayOutputsBadJSON(t *testing.T) {
	if _, ok := parseSwayOutputs([]byte("not json")); ok {
		t.Error("ok = true for malformed output, want false")
	}
}

// swayOutputSize must not claim a size when there is no compositor to ask.
func TestSwayOutputSizeWithoutCompositor(t *testing.T) {
	t.Setenv("SWAYSOCK", "")
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if _, _, ok := swayOutputSize("DSI-1"); ok {
		t.Error("ok = true with no sway socket, want false")
	}
}
