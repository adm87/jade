package resources

import (
	"errors"
	"fmt"
	"io/fs"
)

// ErrConflict is returned by Mount when a file is already mounted at the same path.
var ErrConflict = errors.New("path already mounted")

var _ fs.FS = (*Source)(nil)

// Source is a file system made up of other mounted file systems.
// Each file belongs to exactly one mount, and only files can be opened, not directories.
// The zero value is empty and ready to use.
// Don't call Mount while other goroutines are reading from the Source.
type Source struct {
	files map[Path]fs.FS
}

// Open opens the named file from the file system it was mounted from.
func (s *Source) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	fsys, ok := s.files[Path(name)]
	if !ok {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return fsys.Open(name)
}

// Mount adds every file in fsys to the Source.
// If a file is already mounted or fsys can't be walked, it returns an error and adds nothing.
// Conflicts wrap ErrConflict.
func (s *Source) Mount(fsys fs.FS) error {
	if fsys == nil {
		return errors.New("resources: cannot mount nil fs.FS")
	}

	var (
		found     []Path
		conflicts []error
	)

	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		p := Path(name)
		if _, ok := s.files[p]; ok {
			conflicts = append(conflicts, fmt.Errorf("mount %q: %w", name, ErrConflict))
			return nil
		}

		found = append(found, p)
		return nil
	})
	if err != nil {
		return fmt.Errorf("mount: %w", err)
	}
	if len(conflicts) > 0 {
		return errors.Join(conflicts...)
	}

	if s.files == nil {
		s.files = make(map[Path]fs.FS, len(found))
	}
	for _, p := range found {
		s.files[p] = fsys
	}
	return nil
}
