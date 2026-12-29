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
	"io"

	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
	"github.com/os-artificer/AiT/internal/ui/uiconst"
)

const serveHelpFlags = "  --listen string   HTTP listen address (default " + uiconst.DefaultListen + ")\n"

// WriteHelp prints aitui serve --help to w.
// w receives the help body. Returns a write error from the underlying writer.
func WriteHelp(w io.Writer) error {
	b := pkghelpdoc.NewBody(w)
	if err := b.WriteIntro(uiconst.ServeShort); err != nil {
		return err
	}
	if err := b.WriteUsage(toolname.UICLI("serve [--listen addr]" + staticHelpUsage())); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionFlags, serveHelpFlags+staticHelpFlags()); err != nil {
		return err
	}
	if err := b.WriteExamples(
		toolname.UICLI("serve"),
		toolname.UICLI("serve --listen "+uiconst.DefaultListen),
		toolname.UICLI("serve --listen [::1]:8765"),
	); err != nil {
		return err
	}
	return b.Finish(uiconst.CmdServe)
}
