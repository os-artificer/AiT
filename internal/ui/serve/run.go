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
	"io"

	"github.com/os-artificer/AiT/internal/pkg/errhint"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
	"github.com/os-artificer/AiT/internal/ui/server"
	"github.com/os-artificer/AiT/internal/ui/tool"
	"github.com/os-artificer/AiT/internal/ui/tools"
	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

const listenExplain = "aitui serve only binds a loopback IP and port."

// Serve looks up the coder plugin, registers its UI capabilities, and listens until ctx is cancelled.
// ctx cancel stops the HTTP server. listen is empty for the default loopback address.
// stdout receives the bound URL. Returns a listen validation error, a register error, or a serve error.
func Serve(ctx context.Context, listen string, stdout io.Writer) error {
	addr := listen
	if addr == "" {
		addr = uiconst.DefaultListen
	}
	if err := server.ValidateListen(addr); err != nil {
		return errhint.WithTry(err, listenExplain, toolname.UICLI("serve --listen "+uiconst.DefaultListen))
	}

	reg := tool.NewRegistry()
	if err := tools.RegisterAll(ctx, reg); err != nil {
		return err
	}

	return server.New(reg).ListenAndServe(ctx, addr, stdout)
}
