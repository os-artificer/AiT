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
	"context"
	"fmt"
	"strings"
)

// Clear truncates classic login history files for kind (login|failed|all).
// On Linux, opens every target O_WRONLY (no create) before any Truncate(0).
// Returns ErrClearSession for session, ErrClearUnsupported when clear is unsupported,
// ErrBackendNotBound when appinit.MustInit has not run,
// ErrClearTarget when a path is missing or not writable, or ErrInvalidKind.
func Clear(ctx context.Context, kind string) (ClearResult, error) {
	clear, err := activeLoginClear()
	if err != nil {
		return ClearResult{}, err
	}
	return ClearWith(ctx, kind, clear.ClearTargets)
}

// ClearTargets returns the files Clear would truncate for kind without writing.
// Used for confirmation prompts. Returns the same errors as Clear for bad kind / OS.
func ClearTargets(kind string) ([]ClearedTarget, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	switch kind {
	case KindSession:
		return nil, fmt.Errorf("%w", ErrClearSession)
	case KindLogin, KindFailed, KindAll:
		clear, err := activeLoginClear()
		if err != nil {
			return nil, err
		}
		return clear.ClearTargets(kind)
	case "":
		return nil, fmt.Errorf("%w: empty kind", ErrInvalidKind)
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidKind, kind)
	}
}

// ResolveClearTargets maps kind to the given wtmp/btmp paths (tests and injectors).
func ResolveClearTargets(kind, wtmpPath, btmpPath string) ([]ClearedTarget, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	switch kind {
	case KindSession:
		return nil, fmt.Errorf("%w", ErrClearSession)
	case KindLogin, KindFailed, KindAll:
		return ClearTargetsForKind(kind, wtmpPath, btmpPath)
	case "":
		return nil, fmt.Errorf("%w: empty kind", ErrInvalidKind)
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidKind, kind)
	}
}

// ClearTargetsFunc resolves clear targets for a kind (tests inject temp paths).
type ClearTargetsFunc func(kind string) ([]ClearedTarget, error)

// ClearWith is Clear with an injectable target resolver.
func ClearWith(ctx context.Context, kind string, targets ClearTargetsFunc) (ClearResult, error) {
	if err := ctx.Err(); err != nil {
		return ClearResult{}, err
	}

	kind = strings.ToLower(strings.TrimSpace(kind))
	switch kind {
	case KindSession:
		return ClearResult{}, fmt.Errorf("%w", ErrClearSession)
	case KindLogin, KindFailed, KindAll:
		// ok
	case "":
		return ClearResult{}, fmt.Errorf("%w: empty kind", ErrInvalidKind)
	default:
		return ClearResult{}, fmt.Errorf("%w: %q", ErrInvalidKind, kind)
	}

	list, err := targets(kind)
	if err != nil {
		return ClearResult{}, err
	}
	if len(list) == 0 {
		return ClearResult{}, fmt.Errorf("%w: no targets", ErrClearTarget)
	}

	if err := truncateExisting(list); err != nil {
		return ClearResult{}, err
	}
	return ClearResult{Cleared: list}, nil
}
