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
	"net/http"

	"github.com/os-artificer/AiT/internal/ui/uiconst"

	"github.com/gin-gonic/gin"
)

const (
	errBadHost               = "host is not loopback"
	errBadOrigin             = "origin is not a loopback http origin"
	headerContentTypeOptions = "X-Content-Type-Options"
	headerFrameOptions       = "X-Frame-Options"
	headerCSP                = "Content-Security-Policy"
	valueNoSniff             = "nosniff"
	valueDenyFrame           = "DENY"
	valuePageCSP             = "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'"
)

// securityHeaders sets the UI response security headers.
// The returned handler writes nosniff, DENY framing, and the page CSP before the next handler.
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header(headerContentTypeOptions, valueNoSniff)
		c.Header(headerFrameOptions, valueDenyFrame)
		c.Header(headerCSP, valuePageCSP)
		c.Next()
	}
}

// loopback rejects requests whose Host or Origin is not loopback.
// Host must pass hostOK. A present Origin must pass originOK.
// Rejected /api/ requests receive JSON; other rejected requests receive HTML.
func loopback() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !hostOK(c.Request.Host) {
			writeGuardError(c.Writer, c.Request, http.StatusForbidden, errBadHost)
			c.Abort()
			return
		}
		if origin := c.GetHeader(uiconst.HeaderOrigin); origin != "" && !originOK(origin) {
			writeGuardError(c.Writer, c.Request, http.StatusForbidden, errBadOrigin)
			c.Abort()
			return
		}
		c.Next()
	}
}
