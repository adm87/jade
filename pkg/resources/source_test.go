package resources

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestSourceOpen(t *testing.T) {
	var s Source
	if err := s.Mount(fstest.MapFS{"configs/game.yaml": {}}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		want error
		name string
		path string
	}{
		{name: "file", path: "configs/game.yaml", want: nil},
		{name: "missing", path: "configs/other.yaml", want: fs.ErrNotExist},
		{name: "directory", path: "configs", want: fs.ErrNotExist},
		{name: "invalid", path: "../game.yaml", want: fs.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Open(tt.path)
			if !errors.Is(err, tt.want) {
				t.Errorf("Open(%q) = %v, want %v", tt.path, err, tt.want)
			}
		})
	}
}

func TestSourceMountConflictAddsNothing(t *testing.T) {
	var s Source
	if err := s.Mount(fstest.MapFS{"configs/game.yaml": {}}); err != nil {
		t.Fatal(err)
	}

	err := s.Mount(fstest.MapFS{
		"configs/game.yaml": {},
		"sprites/hero.png":  {},
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("Mount = %v, want ErrConflict", err)
	}

	if _, err := s.Open("sprites/hero.png"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open after failed mount = %v, want ErrNotExist", err)
	}
}

func TestSourceMountNil(t *testing.T) {
	var s Source
	if err := s.Mount(nil); err == nil {
		t.Error("Mount(nil) = nil, want error")
	}
}
