package content

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Mounter is an interface for mounting file systems into a Source.
type Mounter interface {
	Mount(fsys fs.FS) error
}

//go:embed embedded
var embeddedFS embed.FS

// MountEmbeddedFS mounts the embedded file system into the given Mounter.
func MountEmbeddedFS(mtr Mounter) error {
	sub, err := fs.Sub(embeddedFS, "embedded")
	if err != nil {
		return fmt.Errorf("mount embedded: %w", err)
	}
	if err := mtr.Mount(sub); err != nil {
		return fmt.Errorf("mount embedded: %w", err)
	}
	return nil
}

// MountAssetsFS mounts the content/assets directory under the given project root into the given Mounter.
func MountAssetsFS(mtr Mounter, root string) error {
	path, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("mount assets %q: %w", root, err)
	}

	path = filepath.Join(path, "content", "assets")
	if err := mtr.Mount(os.DirFS(path)); err != nil {
		return fmt.Errorf("mount assets %q: %w", path, err)
	}
	return nil
}
