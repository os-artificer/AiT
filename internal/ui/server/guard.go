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
	"net/http"
	"net/url"
	"strings"

	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

const (
	originNull   = "null"
	errBadHost   = "host is not loopback"
	errBadOrigin = "origin is not a loopback http origin"
)

func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loopbackHost(r.Host) {
			writeGuardError(w, r, http.StatusForbidden, errBadHost)
			return
		}
		if origin := r.Header.Get(uiconst.HeaderOrigin); origin != "" && !loopbackHTTPOrigin(origin) {
			writeGuardError(w, r, http.StatusForbidden, errBadOrigin)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loopbackHost(hostport string) bool {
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

func loopbackHTTPOrigin(origin string) bool {
	if origin == originNull {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != uiconst.SchemeHTTP || u.Host == "" {
		return false
	}
	return loopbackHost(u.Host)
}

func writeGuardError(w http.ResponseWriter, r *http.Request, status int, msg string) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeAPIError(w, status, msg)
		return
	}
	writeHTMLError(w, status, msg)
}
