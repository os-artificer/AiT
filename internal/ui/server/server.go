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

// Package server serves the loopback UI HTTP API and pages.
package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/os-artificer/AiT/internal/ui/tool"
	"github.com/os-artificer/AiT/internal/ui/ui"
	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

// Server is the loopback HTTP server for registered UI tools.
type Server struct {
	reg *tool.Registry
}

// Handler returns the guarded HTTP handler. Tests use this without binding a port.
func (s *Server) Handler() http.Handler {
	return securityHeaders(guard(s.routes()))
}

// ListenAndServe binds addr, prints the public URL, and serves until ctx is cancelled.
// addr must already pass ValidateListen. stdout receives the bound URL.
// Returns a listen error or a non-ErrServerClosed serve error.
func (s *Server) ListenAndServe(ctx context.Context, addr string, stdout io.Writer) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	url := PublicURL(ln.Addr())
	if _, err := fmt.Fprintln(stdout, url); err != nil {
		_ = ln.Close()
		return err
	}

	httpSrv := newHTTPServer(s.Handler())
	serveErr := make(chan error, 1)
	go func() { serveErr <- httpSrv.Serve(ln) }()

	var runErr error
	select {
	case <-ctx.Done():
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			runErr = err
		}
	}

	shutCtx, cancel := context.WithTimeout(context.Background(), uiconst.ShutdownWait)
	defer cancel()
	_ = httpSrv.Shutdown(shutCtx)
	return runErr
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set(uiconst.HeaderContentType, contentTypePlain)
	_, _ = io.WriteString(w, uiconst.HealthBody)
}

func (s *Server) handleListTools(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.reg.List())
}

func (s *Server) handleGetTool(w http.ResponseWriter, r *http.Request) {
	t, ok := s.reg.Lookup(r.PathValue(pathIDKey))
	if !ok {
		writeAPIError(w, http.StatusNotFound, errUnknownTool)
		return
	}
	writeJSON(w, http.StatusOK, t.Spec())
}

func (s *Server) handleRunTool(w http.ResponseWriter, r *http.Request) {
	if !jsonContentType(r.Header.Get(uiconst.HeaderContentType)) {
		writeAPIError(w, http.StatusUnsupportedMediaType, errJSONOnly)
		return
	}

	t, ok := s.reg.Lookup(r.PathValue(pathIDKey))
	if !ok {
		writeAPIError(w, http.StatusNotFound, errUnknownTool)
		return
	}

	in, status, err := decodeInput(w, r)
	if err != nil {
		writeAPIError(w, status, decodeInputMessage(status))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), uiconst.RunTimeout)
	defer cancel()
	result, err := t.Run(ctx, in)
	// Product adapters return a nil error and put readable failures in Result["error"].
	// A non-nil Run error is an unexpected adapter failure.
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, errRunFailed)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	switch r.PathValue(staticNameKey) {
	case staticAppJS:
		w.Header().Set(uiconst.HeaderContentType, contentTypeJS)
		_, _ = w.Write(ui.AppJS)
	case staticAppCSS:
		w.Header().Set(uiconst.HeaderContentType, contentTypeCSS)
		_, _ = w.Write(ui.AppCSS)
	default:
		writeHTMLError(w, http.StatusNotFound, errPageMissing)
	}
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != pathRoot {
		writeHTMLError(w, http.StatusNotFound, errPageMissing)
		return
	}
	writeStatic(w, ui.IndexHTML)
}

func (s *Server) handleToolPage(w http.ResponseWriter, r *http.Request) {
	if !s.toolPageOK(r.PathValue(pathToolKey), r.PathValue(pathIDKey)) {
		writeHTMLError(w, http.StatusNotFound, errUnknownTool)
		return
	}
	writeStatic(w, ui.IndexHTML)
}

func (s *Server) toolPageOK(toolName, id string) bool {
	if t, ok := s.reg.Lookup(id); ok && t.Spec().Tool == toolName {
		return true
	}
	return s.hasCodecGroup(toolName, id)
}

func (s *Server) hasCodecGroup(toolName, group string) bool {
	encode := false
	decode := false
	for _, spec := range s.reg.List() {
		if spec.Tool != toolName || spec.Group != group {
			continue
		}
		if spec.ID == group+".encode" {
			encode = true
		}
		if spec.ID == group+".decode" {
			decode = true
		}
	}
	return encode && decode
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(methodGET+" "+uiconst.HealthPath, s.handleHealth)
	mux.HandleFunc(methodGET+" "+uiconst.APIToolsPath, s.handleListTools)
	mux.HandleFunc(methodGET+" "+pathToolAPI, s.handleGetTool)
	mux.HandleFunc(methodPOST+" "+pathToolRun, s.handleRunTool)
	mux.HandleFunc(methodGET+" "+pathStatic, s.handleStatic)
	mux.HandleFunc(methodGET+" "+pathToolPage, s.handleToolPage)
	mux.HandleFunc(methodGET+" "+pathRoot, s.handleIndex)
	return mux
}
