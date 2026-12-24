package resources

import "path"

// Path is a slash separated path to a file in a Source.
type Path string

// String returns the path as a plain string.
func (p Path) String() string {
	return string(p)
}

// Ext returns the file extension of the path, including the dot.
func (p Path) Ext() string {
	return path.Ext(string(p))
}
