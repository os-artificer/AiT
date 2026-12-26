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
	"errors"
	"fmt"
	"time"
)

// List returns login records for q on the current OS.
// Partial source failures append Notices and still return available rows.
// Returns ErrInvalidKind / ErrInvalidLimit from NormalizeQuery,
// ErrListUnsupported when list is unsupported on this OS,
// ErrBackendNotBound when appinit.MustInit has not run,
// or ErrAllSourcesFailed when every requested kind failed and no rows remain.
func List(ctx context.Context, q Query) (Result, error) {
	list, err := activeLoginList()
	if err != nil {
		return Result{}, err
	}
	return ListWith(ctx, q, list.Collect, time.Now())
}

// CollectFunc gathers records for one kind (session|login|failed).
type CollectFunc func(ctx context.Context, kind string) ([]Record, error)

// ListWith is List with an injectable collector and clock (tests).
func ListWith(ctx context.Context, q Query, collect CollectFunc, now time.Time) (Result, error) {
	q, err := NormalizeQuery(q)
	if err != nil {
		return Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	var (
		all     []Record
		notices []string
		fails   int
		wanted  = kindList(q.Kind)
	)
	for _, kind := range wanted {
		recs, cerr := collect(ctx, kind)
		if cerr != nil {
			if errors.Is(cerr, ErrListUnsupported) {
				return Result{}, cerr
			}
			fails++
			notices = append(notices, fmt.Sprintf("%s: %v", kind, cerr))
			continue
		}
		all = append(all, recs...)
	}

	out := FilterSortLimit(all, q, now)
	if len(out) == 0 && fails == len(wanted) {
		return Result{Notices: notices}, fmt.Errorf("%w", ErrAllSourcesFailed)
	}
	return Result{Records: out, Notices: notices}, nil
}
