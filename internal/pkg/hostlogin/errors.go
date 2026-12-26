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

import "errors"

var (
	// ErrInvalidKind is returned when Query.Kind is not a known value.
	ErrInvalidKind = errors.New("invalid users kind")
	// ErrInvalidLimit is returned when Query.Limit is negative.
	ErrInvalidLimit = errors.New("invalid users limit")
	// ErrAllSourcesFailed means every requested kind failed and no rows remain.
	ErrAllSourcesFailed = errors.New("login sources unavailable")
	// ErrListUnsupported means List is not supported on this OS.
	ErrListUnsupported = errors.New("users list unsupported on this OS")
	// ErrClearUnsupported means Clear is not supported on this OS.
	ErrClearUnsupported = errors.New("users clear unsupported on this OS")
	// ErrClearSession means Clear was requested for kind session.
	ErrClearSession = errors.New("cannot clear session records")
	// ErrClearTarget means a clear target file is missing or not writable.
	ErrClearTarget = errors.New("login clear target unavailable")
	// ErrBackendNotBound means appinit.MustInit has not installed a login backend.
	ErrBackendNotBound = errors.New("login backend not bound")
)
