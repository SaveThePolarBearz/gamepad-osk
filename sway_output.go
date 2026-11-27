package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// swayOutput is the subset of `swaymsg -t get_outputs` needed for sizing.
// sway reports rect in LOGICAL pixels: already divided by the output's scale
// factor and already swapped for a 90/270 rotation.
type swayOutput struct {
	Name    string `json:"name"`
	Primary bool   `json:"primary"`
	Rect    struct {
		Width  int32 `json:"width"`
		Height int32 `json:"height"`
	} `json:"rect"`
}

// parseSwayOutputs maps output name -> logical size, skipping unusable entries.
func parseSwayOutputs(data []byte) (map[string][2]int32, bool) {
	var outs []swayOutput
	if err := json.Unmarshal(data, &outs); err != nil {
		return nil, false
	}
	sizes := make(map[string][2]int32, len(outs))
	for _, o := range outs {
		if o.Name == "" || o.Rect.Width <= 0 || o.Rect.Height <= 0 {
			continue
		}
		sizes[o.Name] = [2]int32{o.Rect.Width, o.Rect.Height}
	}
	if len(sizes) == 0 {
		return nil, false
	}
	return sizes, true
}

// swaySockPath finds the compositor socket the way swaymsg does: $SWAYSOCK, else
// the newest sway-ipc.<pid>.sock under $XDG_RUNTIME_DIR. Empty means sway is not
// the compositor, so callers must fall back to the wl_output path.
func swaySockPath() string {
	if s := os.Getenv("SWAYSOCK"); s != "" {
		return s
	}
	rd := os.Getenv("XDG_RUNTIME_DIR")
	if rd == "" {
		return ""
	}
	matches, err := filepath.Glob(filepath.Join(rd, "sway-ipc.*.sock"))
	if err != nil || len(matches) == 0 {
		return ""
	}
	newest := matches[0]
	var best time.Time
	for _, m := range matches {
		if st, err := os.Stat(m); err == nil && st.ModTime().After(best) {
			best, newest = st.ModTime(), m
		}
	}
	return newest
}

// swayOutputSize returns the LOGICAL size of the named output, or the primary
// output when name is empty. ok=false if sway is not running, swaymsg is
// missing, or the name is not present.
func swayOutputSize(name string) (int32, int32, bool) {
	sock := swaySockPath()
	if sock == "" {
		return 0, 0, false
	}
	cmd := exec.Command("swaymsg", "-t", "get_outputs")
	cmd.Env = append(os.Environ(), "SWAYSOCK="+sock)
	out, err := cmd.Output()
	if err != nil {
		return 0, 0, false
	}
	sizes, ok := parseSwayOutputs(out)
	if !ok {
		return 0, 0, false
	}
	if name != "" {
		s, ok := sizes[name]
		if !ok {
			return 0, 0, false
		}
		return s[0], s[1], true
	}
	var outs []swayOutput
	if err := json.Unmarshal(out, &outs); err != nil {
		return 0, 0, false
	}
	for _, o := range outs {
		if o.Primary {
			return o.Rect.Width, o.Rect.Height, true
		}
	}
	return 0, 0, false
}
