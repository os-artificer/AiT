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

import (
	"net"
	"net/url"
	"strings"

	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

const originNull = "null"

// HostOK reports whether hostport is a loopback Host header.
// hostport may include a port. After stripping the port and IPv6 brackets, the host must be 127.0.0.1, ::1, or localhost.
func hostOK(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	switch host {
	case uiconst.HostIPv4Loopback, uiconst.HostIPv6Loopback, uiconst.HostLocalhost:
		return true
	default:
		return false
	}
}

// OriginOK reports whether origin is a loopback http Origin.
// origin must parse as an http URL whose host passes HostOK. https and the literal null fail.
func originOK(origin string) bool {
	if origin == originNull {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != uiconst.SchemeHTTP || u.Host == "" {
		return false
	}
	return hostOK(u.Host)
}
