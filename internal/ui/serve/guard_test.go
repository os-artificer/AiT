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

package serve

import "testing"

func TestHostOK_LoopbackOnly(t *testing.T) {
	for _, host := range []string{"127.0.0.1:8765", "localhost:8765", "[::1]:8765", "127.0.0.1", "::1"} {
		if !hostOK(host) {
			t.Fatalf("host %q must pass", host)
		}
	}
	for _, host := range []string{"evil.example:8765", "192.168.1.8:8765", "example.com"} {
		if hostOK(host) {
			t.Fatalf("host %q must fail", host)
		}
	}
}

func TestOriginOK_LoopbackHTTP(t *testing.T) {
	if !originOK("http://127.0.0.1:8765") || !originOK("http://localhost:8765") {
		t.Fatal("loopback http origin must pass")
	}
	for _, origin := range []string{"https://127.0.0.1:8765", "null", "http://example.com"} {
		if originOK(origin) {
			t.Fatalf("origin %q must fail", origin)
		}
	}
}
