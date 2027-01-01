package main

import (
	"runtime/debug"
	"testing"
)

func TestProgramVersion(t *testing.T) {
	built := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	for _, tc := range []struct {
		name, packaged string
		info           *debug.BuildInfo
		want           string
	}{
		{"release archive", "v0.5.0", built("v0.4.1-0.20270101160537-f4162c4ff434"), "v0.5.0"},
		{"go install", "", built("v0.5.0"), "v0.5.0"},
		{"go run", "", built("(devel)"), "dev"},
		{"no version", "", built(""), "dev"},
		{"no build info", "", nil, "dev"},
	} {
		if got := programVersion(tc.packaged, tc.info, tc.info != nil); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
