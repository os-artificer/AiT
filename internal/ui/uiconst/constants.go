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

// Package uiconst holds aitui listen, timeout, and size limits.
package uiconst

import "time"

const (
	// DefaultListen is the loopback HTTP address used when --listen is omitted.
	DefaultListen = "127.0.0.1:8765"
	// HealthPath is the liveness route.
	HealthPath = "/healthz"
	// HealthBody is the liveness response body.
	HealthBody = "ok"
	// APIToolsPath is the tool catalog API prefix.
	APIToolsPath = "/api/v1/tools"
	// ToolPagePrefix is the HTML tool page prefix.
	ToolPagePrefix = "/tools/"
	// ContentTypeJSON is the required run Content-Type media type.
	ContentTypeJSON = "application/json"
	// HeaderContentType is the Content-Type header name.
	HeaderContentType = "Content-Type"
	// HeaderOrigin is the Origin header name.
	HeaderOrigin = "Origin"
	// SchemeHTTP is the only Origin scheme accepted in v1.
	SchemeHTTP = "http"
	// HostLocalhost is accepted in Host and Origin, but not as a bind address.
	HostLocalhost = "localhost"
	// HostIPv4Loopback is the default bind host.
	HostIPv4Loopback = "127.0.0.1"
	// HostIPv6Loopback is the IPv6 loopback bind host.
	HostIPv6Loopback = "::1"
	// ListenFlag is the serve listen flag name.
	ListenFlag = "listen"
	// CmdServe is the serve subcommand name.
	CmdServe = "serve"
	// ServeShort is the serve command short description.
	ServeShort = "Listen on loopback and serve the AiT command UI"
	// ShutdownWait is how long Shutdown waits after interrupt or SIGTERM.
	ShutdownWait = 5 * time.Second
	// RunTimeout is the per-tool execution timeout.
	RunTimeout = 15 * time.Second
	// ReadHeaderTimeout is how long the server waits for request headers.
	ReadHeaderTimeout = 5 * time.Second
	// ReadTimeout is how long the server waits to read a full request.
	ReadTimeout = 30 * time.Second
	// WriteTimeout is how long the server may take to write a response.
	WriteTimeout = 30 * time.Second
	// IdleTimeout is how long an idle keep-alive connection stays open.
	IdleTimeout = 60 * time.Second
	// MaxBodyBytes is the maximum JSON run request body.
	MaxBodyBytes = 1 << 20
	// MaxOutputBytes is the maximum captured external stdout or stderr.
	MaxOutputBytes = 1 << 20
)
