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

// Package hostlogin lists host user login sessions and history
// (current sessions, successful logins, failed attempts).
package hostlogin

import "time"

// Record is one login-related row for human or JSON output.
type Record struct {
	Kind  string     `json:"kind"`
	User  string     `json:"user"`
	TTY   string     `json:"tty"`
	Host  string     `json:"host"`
	Time  *time.Time `json:"time"`
	Extra string     `json:"extra,omitempty"`
}

// Query selects and truncates login records.
type Query struct {
	Kind  string
	User  string
	Since *time.Time
	Until *time.Time
	Limit int
}

// Result is List output: filtered records plus optional stderr notices.
type Result struct {
	Records []Record
	Notices []string
}

// ClearedTarget is one file truncated by Clear.
type ClearedTarget struct {
	Kind string
	Path string
}

// ClearResult lists files truncated by a successful Clear.
type ClearResult struct {
	Cleared []ClearedTarget
}
