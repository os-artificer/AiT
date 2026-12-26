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

package creds

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/os-artificer/AiT/internal/pkg/platform"

	"gopkg.in/yaml.v3"
)

func loadSessionUnlocks() (map[string]string, error) {
	path, err := platform.SessionUnlockPath()
	if err != nil {
		return nil, err
	}

	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}

	items := map[string]string{}
	if len(b) == 0 {
		return items, nil
	}
	if err := yaml.Unmarshal(b, &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = map[string]string{}
	}
	return items, nil
}

func saveSessionUnlocks(items map[string]string) error {
	path, err := platform.SessionUnlockPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	if items == nil {
		items = map[string]string{}
	}

	b, err := yaml.Marshal(items)
	if err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
