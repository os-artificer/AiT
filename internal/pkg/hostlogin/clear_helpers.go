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

package hostlogin

import (
	"fmt"
	"os"
)

// truncateExisting opens every path O_WRONLY (no create). If any open fails,
// no file is truncated. After all opens succeed, each file is Truncate(0).
func truncateExisting(targets []ClearedTarget) error {
	files := make([]*os.File, 0, len(targets))
	defer func() {
		for _, f := range files {
			_ = f.Close()
		}
	}()

	for _, t := range targets {
		f, err := os.OpenFile(t.Path, os.O_WRONLY, 0)
		if err != nil {
			return fmt.Errorf("%w: %s: %v", ErrClearTarget, t.Path, err)
		}
		files = append(files, f)
	}

	for i, f := range files {
		if err := f.Truncate(0); err != nil {
			return fmt.Errorf("%w: truncate %s: %v", ErrClearTarget, targets[i].Path, err)
		}
	}
	return nil
}

// ClearTargetsForKind maps kind to the given wtmp/btmp paths (OS backends and tests).
func ClearTargetsForKind(kind, wtmpPath, btmpPath string) ([]ClearedTarget, error) {
	switch kind {
	case KindLogin:
		return []ClearedTarget{{Kind: KindLogin, Path: wtmpPath}}, nil
	case KindFailed:
		return []ClearedTarget{{Kind: KindFailed, Path: btmpPath}}, nil
	case KindAll:
		return []ClearedTarget{
			{Kind: KindLogin, Path: wtmpPath},
			{Kind: KindFailed, Path: btmpPath},
		}, nil
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidKind, kind)
	}
}
