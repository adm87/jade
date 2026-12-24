package cli

import (
	"errors"
	"flag"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		wantErr  error
		name     string
		wantRoot string
		args     []string
		fails    bool
	}{
		{name: "default root", args: nil, wantRoot: "."},
		{name: "custom root", args: []string{"-root", "game"}, wantRoot: "game"},
		{name: "help", args: []string{"-h"}, wantErr: flag.ErrHelp, fails: true},
		{name: "unknown flag", args: []string{"-bogus"}, fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, err := ParseArgs(tt.args)
			if tt.fails {
				if err == nil {
					t.Fatal("ParseArgs = nil error, want an error")
				}
				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Errorf("ParseArgs = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("ParseArgs = %v", err)
			}
			if got := a.Root(); got != tt.wantRoot {
				t.Errorf("Root = %q, want %q", got, tt.wantRoot)
			}
		})
	}
}
