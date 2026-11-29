package main

import (
	"runtime/debug"
	"testing"
)

func TestModuleVersion(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		info     *debug.BuildInfo
		fallback string
		want     string
	}{
		{"module version", &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}, "devel", "v1.2.3"},
		{"local development", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, "devel", "devel"},
		{"empty version", &debug.BuildInfo{}, "devel", "devel"},
		{"missing info", nil, "devel", "devel"},
		{"explicit fallback", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, "v9.9.9", "v9.9.9"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := moduleVersion(tt.info, tt.fallback); got != tt.want {
				t.Errorf("moduleVersion = %q; want %q", got, tt.want)
			}
		})
	}
}
