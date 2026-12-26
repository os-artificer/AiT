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
	"bufio"
	"strings"
	"time"
)

// ParseWhoLines parses `who` output lines into session records.
// Formats: "user tty date time (host)" or "user tty host date time".
func ParseWhoLines(text, kind string) []Record {
	var out []Record
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		r := Record{Kind: kind, User: fields[0], TTY: fields[1]}
		host, when, extra := parseWhoTail(fields[2:])
		r.Host = host
		r.Extra = extra
		if !when.IsZero() {
			t := when
			r.Time = &t
		}
		out = append(out, r)
	}
	return out
}

func parseWhoTail(fields []string) (host string, when time.Time, extra string) {
	if len(fields) == 0 {
		return "", time.Time{}, ""
	}
	// Parenthesized host at end: … (10.0.0.1)
	last := fields[len(fields)-1]
	if strings.HasPrefix(last, "(") && strings.HasSuffix(last, ")") {
		host = strings.TrimSuffix(strings.TrimPrefix(last, "("), ")")
		fields = fields[:len(fields)-1]
	}
	if len(fields) >= 2 {
		if t, ok := parseLooseTime(strings.Join(fields, " ")); ok {
			return host, t, ""
		}
		// "YYYY-MM-DD HH:MM" then optional idle/pid junk
		if t, ok := parseLooseTime(fields[0] + " " + fields[1]); ok {
			extra = strings.Join(fields[2:], " ")
			return host, t, extra
		}
	}
	if len(fields) >= 1 && !strings.Contains(fields[0], "-") {
		// Possible bare host before date (macOS / some Linux who).
		hostCandidate := fields[0]
		rest := fields[1:]
		if len(rest) >= 2 {
			if t, ok := parseLooseTime(rest[0] + " " + rest[1]); ok {
				return hostCandidate, t, strings.Join(rest[2:], " ")
			}
		}
		if host == "" {
			host = hostCandidate
		}
	}
	return host, time.Time{}, strings.Join(fields, " ")
}

// ParseLastLines parses `last` / `lastb` output (skips BOOT/reboot/runlevel / footer).
func ParseLastLines(text, kind string) []Record {
	var out []Record
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "wtmp begins") || strings.HasPrefix(line, "btmp begins") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		user := fields[0]
		if isLastSystemUser(user) {
			continue
		}
		tty := fields[1]
		host := ""
		restStart := 2
		// last: user tty host weekday mon day time …
		if len(fields) > 3 && !isWeekday(fields[2]) && !looksLikeDate(fields[2]) {
			host = fields[2]
			restStart = 3
		}
		when, extra := parseLastTail(fields[restStart:])
		r := Record{Kind: kind, User: user, TTY: tty, Host: host, Extra: extra}
		if !when.IsZero() {
			t := when
			r.Time = &t
		}
		out = append(out, r)
	}
	return out
}

func isLastSystemUser(user string) bool {
	switch strings.ToLower(user) {
	case "reboot", "shutdown", "runlevel", "wtmp", "btmp":
		return true
	default:
		return false
	}
}

func isWeekday(s string) bool {
	switch strings.ToLower(s) {
	case "mon", "tue", "wed", "thu", "fri", "sat", "sun",
		"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday":
		return true
	default:
		return false
	}
}

func looksLikeDate(s string) bool {
	return strings.Contains(s, "-") && len(s) >= 8
}

func parseLastTail(fields []string) (when time.Time, extra string) {
	if len(fields) == 0 {
		return time.Time{}, ""
	}
	joined := strings.Join(fields, " ")
	// Prefer "Day Mon DD HH:MM:SS YYYY" (last -F) or "Day Mon DD HH:MM".
	for n := len(fields); n >= 3; n-- {
		if t, ok := parseLooseTime(strings.Join(fields[:n], " ")); ok {
			return t, strings.TrimSpace(strings.Join(fields[n:], " "))
		}
	}
	if t, ok := parseLooseTime(joined); ok {
		return t, ""
	}
	return time.Time{}, joined
}

func parseLooseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	layouts := []string{
		"Mon Jan 2 15:04:05 2006",
		"Mon Jan 02 15:04:05 2006",
		"Mon Jan 2 15:04 2006",
		"Mon Jan 02 15:04 2006",
		"Mon Jan 2 15:04",
		"Mon Jan 02 15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		time.RFC3339,
	}
	now := time.Now()
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			if t.Year() == 0 {
				t = time.Date(now.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local)
			}
			return t, true
		}
	}
	return time.Time{}, false
}
