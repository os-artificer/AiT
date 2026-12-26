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

package info

import (
	"context"
	"io"
	"os"

	"github.com/os-artificer/AiT/internal/pkg/hoststats"

	"golang.org/x/term"
)

type infoSelect struct {
	JSON bool
	All  bool
	CPU  bool
	Mem  bool
	Disk bool
	Net  bool
}

func run(ctx context.Context, w io.Writer, sel infoSelect) error {
	info, err := hoststats.CollectHostInfo(ctx)
	if err != nil {
		return err
	}
	if sel.JSON {
		return hoststats.WriteHostInfoJSON(w, info)
	}
	_, err = io.WriteString(w, hoststats.FormatHostInfo(info, infoView(w, sel))+"\n")
	return err
}

func infoView(w io.Writer, sel infoSelect) hoststats.InfoView {
	view := hoststats.InfoView{All: sel.All, CPU: sel.CPU, Mem: sel.Mem, Disk: sel.Disk, Net: sel.Net}
	f, ok := w.(*os.File)
	if !ok {
		return view
	}
	fd := int(f.Fd())
	if !term.IsTerminal(fd) {
		return view
	}
	view.TTY = true
	width, _, err := term.GetSize(fd)
	if err != nil || width < 1 {
		return view
	}
	view.Width = width
	return view
}
