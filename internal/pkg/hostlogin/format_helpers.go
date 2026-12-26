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
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

var usersTableFmt = fmt.Sprintf("%%-%ds  %%-%ds  %%-%ds  %%-%ds  %%-%ds  %%s",
	usersColKind, usersColUser, usersColTTY, usersColHost, usersColWhen)

const (
	usersColKind = 7
	usersColUser = 16
	usersColTTY  = 12
	usersColHost = 24
	usersColWhen = 19
)

// FormatTable returns a human-readable KIND/USER/TTY/HOST/WHEN/EXTRA table.
func FormatTable(recs []Record) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf(usersTableFmt, "KIND", "USER", "TTY", "HOST", "WHEN", "EXTRA"))
	b.WriteByte('\n')
	for _, r := range recs {
		fmt.Fprintf(&b, usersTableFmt+"\n",
			displayOrDash(r.Kind),
			displayOrDash(r.User),
			displayOrDash(r.TTY),
			displayOrDash(r.Host),
			formatWhenLocal(r.Time),
			r.Extra,
		)
	}
	return b.String()
}

// WriteRecordsJSON writes {"time":..., "records":[...]} to w.
func WriteRecordsJSON(w io.Writer, at time.Time, recs []Record) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{
		"time":    at,
		"records": recs,
	})
}

func formatWhenLocal(t *time.Time) string {
	if t == nil {
		return dashHuman
	}
	return t.Local().Format(humanTimeLayout)
}

func displayOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return dashHuman
	}
	return s
}
