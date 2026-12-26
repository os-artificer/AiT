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
	"testing"
	"time"
)

func TestNormalizeQuery_Defaults(t *testing.T) {
	q, err := NormalizeQuery(Query{})
	if err != nil {
		t.Fatal(err)
	}
	if q.Kind != KindAll || q.Limit != DefaultLimit {
		t.Fatalf("got kind=%q limit=%d", q.Kind, q.Limit)
	}
}

func TestNormalizeQuery_InvalidKind(t *testing.T) {
	_, err := NormalizeQuery(Query{Kind: "nope"})
	if !errors.Is(err, ErrInvalidKind) {
		t.Fatalf("err=%v", err)
	}
}

func TestNormalizeQuery_ClampsLimit(t *testing.T) {
	q, err := NormalizeQuery(Query{Limit: 99999})
	if err != nil {
		t.Fatal(err)
	}
	if q.Limit != MaxLimit {
		t.Fatalf("limit=%d", q.Limit)
	}
}

func TestFilterSortLimit_AllMergeDescThenLimit(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	t1 := now.Add(-3 * time.Hour)
	t2 := now.Add(-2 * time.Hour)
	t3 := now.Add(-1 * time.Hour)
	recs := []Record{
		{Kind: KindLogin, User: "a", Time: &t1},
		{Kind: KindFailed, User: "b", Time: &t3},
		{Kind: KindSession, User: "c", Time: &t2},
		{Kind: KindSession, User: "live"}, // nil Time → sorts as now
	}
	got := FilterSortLimit(recs, Query{Kind: KindAll, Limit: 3}, now)
	if len(got) != 3 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].User != "live" || got[1].User != "b" || got[2].User != "c" {
		t.Fatalf("order=%v %v %v", got[0].User, got[1].User, got[2].User)
	}
}

func TestFilterSortLimit_UserAndSince(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	old := now.Add(-48 * time.Hour)
	recent := now.Add(-1 * time.Hour)
	since := now.Add(-24 * time.Hour)
	recs := []Record{
		{Kind: KindLogin, User: "alice", Time: &old},
		{Kind: KindLogin, User: "alice", Time: &recent},
		{Kind: KindLogin, User: "bob", Time: &recent},
	}
	got := FilterSortLimit(recs, Query{User: "alice", Since: &since, Limit: 10}, now)
	if len(got) != 1 || got[0].Time == nil || !got[0].Time.Equal(recent) {
		t.Fatalf("got=%+v", got)
	}
}

func TestListWith_PartialFailureNotice(t *testing.T) {
	now := time.Now()
	ts := now.Add(-time.Minute)
	res, err := ListWith(context.Background(), Query{Kind: KindAll, Limit: 5}, func(_ context.Context, kind string) ([]Record, error) {
		switch kind {
		case KindSession:
			return []Record{{Kind: KindSession, User: "u", Time: &ts}}, nil
		case KindLogin:
			return nil, errors.New("wtmp denied")
		case KindFailed:
			return nil, errors.New("btmp denied")
		default:
			return nil, errors.New("bad")
		}
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Records) != 1 || res.Records[0].User != "u" {
		t.Fatalf("records=%+v", res.Records)
	}
	if len(res.Notices) != 2 {
		t.Fatalf("notices=%v", res.Notices)
	}
}

func TestListWith_AllSourcesFailed(t *testing.T) {
	_, err := ListWith(context.Background(), Query{Kind: KindFailed, Limit: 5}, func(_ context.Context, kind string) ([]Record, error) {
		return nil, errors.New("denied")
	}, time.Now())
	if !errors.Is(err, ErrAllSourcesFailed) {
		t.Fatalf("err=%v", err)
	}
}
