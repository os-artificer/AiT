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

package creds

import "testing"

// UseFileBackend pins AIT_HOME to a temp directory so tests do not touch the real AppRoot.
// Call from tests that exercise Set/Get API keys or session unlock material.
func UseFileBackend(t testing.TB) {
	t.Helper()
	t.Setenv("AIT_HOME", t.TempDir())
}

// SkipIfNeedsSecrets skips tests that would require live API keys.
// Use for optional integration paths; prefer mocks or UseFileBackend for unit coverage.
func SkipIfNeedsSecrets(t testing.TB) {
	t.Helper()
	t.Skip("skipped: requires host secrets / live API keys (use mocks or temp AIT_HOME in unit tests)")
}
