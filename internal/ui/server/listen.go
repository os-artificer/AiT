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
	"fmt"
	"net"
	"strconv"

	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

const (
	errListenRequired = "listen address must be 127.0.0.1:<port> or [::1]:<port>"
	urlPrefix         = "http://"
	minListenPort     = 1
	maxListenPort     = 65535
)

// ValidateListen reports whether addr is a loopback IP plus port.
// addr must be 127.0.0.1:<port> or [::1]:<port>. Hostnames, unspecified addresses, and missing ports fail.
// Returns an error describing the rejected address.
func ValidateListen(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("%s: %w", errListenRequired, err)
	}
	if host != uiconst.HostIPv4Loopback && host != uiconst.HostIPv6Loopback {
		return fmt.Errorf("%s: got %q", errListenRequired, addr)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < minListenPort || n > maxListenPort {
		return fmt.Errorf("%s: invalid port %q", errListenRequired, port)
	}
	return nil
}

// PublicURL returns the browser URL for a bound listener address.
// addr is the net.Addr from Listen. IPv4 uses http://127.0.0.1:<port>; IPv6 uses http://[::1]:<port>.
func PublicURL(addr net.Addr) string {
	host, port, err := net.SplitHostPort(addr.String())
	if err != nil {
		return urlPrefix + addr.String()
	}
	if host == uiconst.HostIPv6Loopback {
		return urlPrefix + "[" + host + "]:" + port
	}
	return urlPrefix + host + ":" + port
}
