// Package sysdeps reads the dynamic section of ELF binaries and reports the
// shared libraries they link against.
package sysdeps

import (
	"debug/elf"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Dependency is one DT_NEEDED entry observed for a binary.
type Dependency struct {
	Binary   string `json:"binary"`
	Library  string `json:"library"`
	Resolved string `json:"resolved,omitempty"`
	Missing  bool   `json:"missing"`
}

// Options controls a collection run.
type Options struct {
	SearchPaths []string
	MissingOnly bool
}

// Resolver decides whether a candidate path exists.
type Resolver struct {
	Exists func(string) bool
}

// NewResolver returns a resolver backed by the filesystem.
func NewResolver() Resolver {
	return Resolver{Exists: func(path string) bool {
		info, err := os.Stat(path)
		return err == nil && !info.IsDir()
	}}
}

// Needed lists the DT_NEEDED names recorded in an ELF binary.
func Needed(path string) ([]string, error) {
	file, err := elf.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()
	if file.Section(".dynamic") == nil {
		return nil, nil
	}
	libs, err := file.DynString(elf.DT_NEEDED)
	if err != nil {
		return nil, fmt.Errorf("dynamic section of %s: %w", path, err)
	}
	sort.Strings(libs)
	return libs, nil
}

// Resolve returns the first existing candidate for name, or an empty string.
func (r Resolver) Resolve(name string, dirs []string) string {
	if filepath.IsAbs(name) {
		if r.Exists(name) {
			return name
		}
		return ""
	}
	for _, dir := range dirs {
		candidate := filepath.Join(dir, name)
		if r.Exists(candidate) {
			return candidate
		}
	}
	return ""
}

// Collect reports dependencies for every binary in paths.
func Collect(paths []string, opts Options) ([]Dependency, error) {
	return CollectWith(paths, opts, NewResolver())
}

// CollectWith is Collect with an injectable resolver.
func CollectWith(paths []string, opts Options, resolver Resolver) ([]Dependency, error) {
	var deps []Dependency
	for _, path := range paths {
		libs, err := Needed(path)
		if err != nil {
			return nil, err
		}
		for _, lib := range libs {
			resolved := resolver.Resolve(lib, opts.SearchPaths)
			dep := Dependency{Binary: path, Library: lib, Resolved: resolved, Missing: resolved == ""}
			if opts.MissingOnly && !dep.Missing {
				continue
			}
			deps = append(deps, dep)
		}
	}
	return deps, nil
}
