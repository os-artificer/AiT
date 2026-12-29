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
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/os-artificer/AiT/internal/ui/assets"
	"github.com/os-artificer/AiT/internal/ui/tools"
	"github.com/os-artificer/AiT/internal/ui/uiconst"

	"github.com/gin-gonic/gin"
)

// App is the Gin application for registered UI tools.
type App struct {
	engine *gin.Engine
}

// newApp returns an App that executes tools from reg and reads pages from src.
// reg and src must be non-nil. The engine uses Gin release mode without request logging.
func newApp(reg *tools.Registry, src assets.Source) *App {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.HandleMethodNotAllowed = true
	engine.RedirectTrailingSlash = false
	engine.RedirectFixedPath = false
	_ = engine.SetTrustedProxies(nil)
	engine.Use(gin.Recovery(), securityHeaders(), loopback())

	api := newAPI(reg, src)
	engine.GET(uiconst.HealthPath, api.Health)
	engine.GET(uiconst.APIToolsPath, api.ListTools)
	engine.GET(pathToolAPI, api.GetTool)
	engine.POST(pathToolRun, api.RunTool)
	engine.GET(pathStatic, api.Static)
	engine.GET(pathToolPage, api.ToolPage)
	engine.GET(pathRoot, api.Index)
	engine.NoRoute(func(c *gin.Context) {
		writeHTMLError(c.Writer, http.StatusNotFound, errPageMissing)
	})
	return &App{engine: engine}
}

// Handler returns the Gin engine as an HTTP handler. Tests use this without binding a port.
func (a *App) Handler() http.Handler {
	return a.engine
}

// listenAndServe binds addr, prints the public URL, and serves until ctx is cancelled.
// addr must already pass validateListen. stdout receives the bound URL.
// Returns a listen error or a non-ErrServerClosed serve error.
func (a *App) listenAndServe(ctx context.Context, addr string, stdout io.Writer) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	url := publicURL(ln.Addr())
	if _, err := fmt.Fprintln(stdout, url); err != nil {
		_ = ln.Close()
		return err
	}

	httpSrv := newHTTPServer(a.Handler())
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
