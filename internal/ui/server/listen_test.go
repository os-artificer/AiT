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

package server

import (
	"net"
	"testing"

	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

// TestValidateListen_LoopbackOnly covers WT1 default and WT2 rejected addresses.
func TestValidateListen_LoopbackOnly(t *testing.T) {
	if err := ValidateListen(uiconst.DefaultListen); err != nil {
		t.Fatal(err)
	}
	if err := ValidateListen("[::1]:8765"); err != nil {
		t.Fatal(err)
	}
	for _, addr := range []string{"localhost:8765", "0.0.0.0:8765", ":8765", "[::]:8765", "127.0.0.1", "192.168.1.8:8765"} {
		if err := ValidateListen(addr); err == nil {
			t.Fatalf("addr %q must be rejected", addr)
		}
	}
}

func TestPublicURL_IPv6(t *testing.T) {
	addr := &net.TCPAddr{IP: net.ParseIP(uiconst.HostIPv6Loopback), Port: 8765}
	got := PublicURL(addr)
	if got != "http://[::1]:8765" {
		t.Fatalf("url=%q", got)
	}
}
