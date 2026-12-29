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
	"context"
	"net/http"

	"github.com/os-artificer/AiT/internal/ui/assets"
	"github.com/os-artificer/AiT/internal/ui/tools"
	"github.com/os-artificer/AiT/internal/ui/uiconst"

	"github.com/gin-gonic/gin"
)

const (
	errUnknownTool   = "unknown tool"
	errJSONOnly      = "content type must be application/json"
	errRunFailed     = "The operation failed. Check the input and try again."
	errPageMissing   = "page not found"
	contentTypePlain = "text/plain; charset=utf-8"
	contentTypeJS    = "text/javascript; charset=utf-8"
	contentTypeCSS   = "text/css; charset=utf-8"
	paramID          = "id"
	paramTool        = "tool"
	paramName        = "name"
)

// api serves catalog, run, and page routes for one registry and asset source.
type api struct {
	reg *tools.Registry
	src assets.Source
}

// newAPI returns an api bound to reg and src.
// reg and src must be non-nil and already ready to serve.
func newAPI(reg *tools.Registry, src assets.Source) *api {
	return &api{reg: reg, src: src}
}

// Health writes the liveness body.
// c is the Gin request context.
func (a *api) Health(c *gin.Context) {
	c.Data(http.StatusOK, contentTypePlain, []byte(uiconst.HealthBody))
}

// ListTools writes the registered tool specs.
// c is the Gin request context.
func (a *api) ListTools(c *gin.Context) {
	c.JSON(http.StatusOK, a.reg.List())
}

// GetTool writes one tool spec.
// c is the Gin request context. An unknown id returns 404 JSON.
func (a *api) GetTool(c *gin.Context) {
	t, ok := a.reg.Lookup(c.Param(paramID))
	if !ok {
		writeAPIError(c.Writer, http.StatusNotFound, errUnknownTool)
		return
	}
	c.JSON(http.StatusOK, t.Spec())
}

// RunTool decodes the JSON body and executes the registered tools.
// c is the Gin request context. Product failures stay in the result with HTTP 200.
// Unexpected Run errors return 400. Invalid JSON returns 400; oversized bodies return 413.
func (a *api) RunTool(c *gin.Context) {
	if !jsonContentType(c.GetHeader(uiconst.HeaderContentType)) {
		writeAPIError(c.Writer, http.StatusUnsupportedMediaType, errJSONOnly)
		return
	}

	t, ok := a.reg.Lookup(c.Param(paramID))
	if !ok {
		writeAPIError(c.Writer, http.StatusNotFound, errUnknownTool)
		return
	}

	in, status, err := decodeRunBody(c.Writer, c.Request)
	if err != nil {
		writeAPIError(c.Writer, status, decodeMessage(status))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), uiconst.RunTimeout)
	defer cancel()
	result, err := t.Run(ctx, in)
	// Product adapters return a nil error and put readable failures in Result["error"].
	// A non-nil Run error is an unexpected adapter failure.
	if err != nil {
		writeAPIError(c.Writer, http.StatusBadRequest, errRunFailed)
		return
	}
	c.JSON(http.StatusOK, result)
}

// Static writes app.js or app.css.
// c is the Gin request context. Any other name returns an HTML 404.
func (a *api) Static(c *gin.Context) {
	switch c.Param(paramName) {
	case assets.ScriptName:
		a.writeAsset(c, contentTypeJS, a.src.Script)
	case assets.StyleName:
		a.writeAsset(c, contentTypeCSS, a.src.Style)
	default:
		writeHTMLError(c.Writer, http.StatusNotFound, errPageMissing)
	}
}

// Index writes the shared shell page for /.
// c is the Gin request context.
func (a *api) Index(c *gin.Context) {
	a.writeAsset(c, contentTypeHTML, a.src.IndexHTML)
}

// ToolPage writes the shared shell page when the tool path is allowed.
// c is the Gin request context. Unknown tools, mismatched tool names, and incomplete codec groups return HTML 404.
func (a *api) ToolPage(c *gin.Context) {
	if !pageAllowed(a.reg, c.Param(paramTool), c.Param(paramID)) {
		writeHTMLError(c.Writer, http.StatusNotFound, errUnknownTool)
		return
	}
	a.writeAsset(c, contentTypeHTML, a.src.IndexHTML)
}

func (a *api) writeAsset(c *gin.Context, contentType string, read func() ([]byte, error)) {
	body, err := read()
	if err != nil {
		writeHTMLError(c.Writer, http.StatusNotFound, errPageMissing)
		return
	}
	c.Data(http.StatusOK, contentType, body)
}
