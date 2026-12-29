//go:build uidisk

/**
 * Copyright 2026 AiT authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
**/

package assets

import (
	"fmt"
	"os"
	"path/filepath"
)

const staticDirName = "static"

type diskSource struct {
	dir string
}

// Open returns a disk source for the uidisk build.
// staticDir, when non-empty, is the directory that holds index.html, app.js, and app.css.
// An empty staticDir uses the static/ directory beside the resolved executable.
// Returns an error when the directory or any required file is missing.
func Open(staticDir string) (Source, error) {
	dir, err := resolveDir(staticDir)
	if err != nil {
		return nil, err
	}
	src := diskSource{dir: dir}
	if err := src.check(); err != nil {
		return nil, err
	}
	return src, nil
}

func (s diskSource) IndexHTML() ([]byte, error) {
	return s.read(IndexName)
}

func (s diskSource) Script() ([]byte, error) {
	return s.read(ScriptName)
}

func (s diskSource) Style() ([]byte, error) {
	return s.read(StyleName)
}

func (s diskSource) check() error {
	for _, name := range []string{IndexName, ScriptName, StyleName} {
		if _, err := s.read(name); err != nil {
			return err
		}
	}
	return nil
}

func (s diskSource) read(name string) ([]byte, error) {
	if name != IndexName && name != ScriptName && name != StyleName {
		return nil, fmt.Errorf("static file %q is not allowed", name)
	}
	path := filepath.Join(s.dir, name)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("static file %q is not a regular file", name)
	}
	return os.ReadFile(path)
}
