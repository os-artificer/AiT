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
	"sort"
	"strings"
	"time"
)

// NormalizeQuery applies defaults and validates Kind / Limit.
// Returns ErrInvalidKind or ErrInvalidLimit on bad input.
func NormalizeQuery(q Query) (Query, error) {
	kind := strings.ToLower(strings.TrimSpace(q.Kind))
	if kind == "" {
		kind = KindAll
	}
	switch kind {
	case KindAll, KindSession, KindLogin, KindFailed:
		q.Kind = kind
	default:
		return Query{}, fmt.Errorf("%w: %q", ErrInvalidKind, q.Kind)
	}

	if q.Limit < 0 {
		return Query{}, fmt.Errorf("%w: %d", ErrInvalidLimit, q.Limit)
	}
	if q.Limit == 0 {
		q.Limit = DefaultLimit
	}
	if q.Limit > MaxLimit {
		q.Limit = MaxLimit
	}

	q.User = strings.TrimSpace(q.User)
	return q, nil
}

// FilterSortLimit filters by user/since/until, sorts by Time descending
// (nil Time sorts as now), then truncates to Limit.
func FilterSortLimit(recs []Record, q Query, now time.Time) []Record {
	out := make([]Record, 0, len(recs))
	for _, r := range recs {
		if q.User != "" && !strings.EqualFold(r.User, q.User) {
			continue
		}
		if !matchTimeRange(r.Time, q.Since, q.Until) {
			continue
		}
		out = append(out, r)
	}

	sort.SliceStable(out, func(i, j int) bool {
		return recordSortKey(out[i].Time, now).After(recordSortKey(out[j].Time, now))
	})

	if len(out) > q.Limit {
		out = out[:q.Limit]
	}
	return out
}

func matchTimeRange(t, since, until *time.Time) bool {
	if t == nil {
		// Session rows without a stamp stay visible unless a range is set.
		return since == nil && until == nil
	}
	if since != nil && t.Before(*since) {
		return false
	}
	if until != nil && t.After(*until) {
		return false
	}
	return true
}

func recordSortKey(t *time.Time, now time.Time) time.Time {
	if t == nil {
		return now
	}
	return *t
}

func kindList(kind string) []string {
	switch kind {
	case KindSession:
		return []string{KindSession}
	case KindLogin:
		return []string{KindLogin}
	case KindFailed:
		return []string{KindFailed}
	default:
		return []string{KindSession, KindLogin, KindFailed}
	}
}
