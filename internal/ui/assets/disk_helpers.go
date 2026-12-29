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

func resolveDir(staticDir string) (string, error) {
	if staticDir != "" {
		abs, err := filepath.Abs(staticDir)
		if err != nil {
			return "", err
		}
		return abs, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return DirBeside(exe)
}

// DirBeside returns the static directory beside the resolved executable path.
// exePath is the executable path, which may be a symlink. The path is resolved with filepath.EvalSymlinks.
// Returns the static/ directory next to the real executable file.
func DirBeside(exePath string) (string, error) {
	real, err := filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(real)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("executable path %q is a directory", real)
	}
	return filepath.Join(filepath.Dir(real), staticDirName), nil
}
