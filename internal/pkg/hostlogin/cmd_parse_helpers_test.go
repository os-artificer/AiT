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
	"strings"
	"testing"
	"time"
)

func TestParseWhoLines(t *testing.T) {
	text := "root     pts/1        2026-11-25 22:49 (59.37.124.110)\n"
	got := ParseWhoLines(text, KindSession)
	if len(got) != 1 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].User != "root" || got[0].TTY != "pts/1" || got[0].Host != "59.37.124.110" {
		t.Fatalf("%+v", got[0])
	}
	if got[0].Time == nil {
		t.Fatal("expected time")
	}
}

func TestParseLastLines_SkipsBoot(t *testing.T) {
	text := strings.Join([]string{
		"reboot   system boot  6.8.0-107-generi Sat Nov 28 12:00   still running",
		"root     pts/0        10.0.0.1         Sat Nov 28 12:59 - 15:09  (02:10)",
		"runlevel (to lvl 5)   6.8.0-107-generi Sat Nov 28 11:00 - 12:00  (01:00)",
		"wtmp begins Tue May 26 22:21:46 2026",
	}, "\n")
	got := ParseLastLines(text, KindLogin)
	if len(got) != 1 {
		t.Fatalf("len=%d got=%+v", len(got), got)
	}
	if got[0].User != "root" || got[0].Host != "10.0.0.1" {
		t.Fatalf("%+v", got[0])
	}
}

func TestWriteRecordsJSON_Envelope(t *testing.T) {
	var b strings.Builder
	ts := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	if err := WriteRecordsJSON(&b, ts, []Record{{Kind: KindLogin, User: "u"}}); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{`"time"`, `"records"`, `"kind": "login"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
}

func TestFormatTable_Headers(t *testing.T) {
	out := FormatTable([]Record{{Kind: KindSession, User: "root", TTY: "pts/0"}})
	for _, want := range []string{"KIND", "USER", "TTY", "HOST", "WHEN", "EXTRA", "session", "root"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
}
