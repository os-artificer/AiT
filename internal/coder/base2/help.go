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

package base2

import (
	"io"

	"github.com/os-artificer/AiT/internal/coder/base2/subregistry"
	"github.com/os-artificer/AiT/internal/coder/cmdkit"
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const (
	base2Intro      = "Encode or decode Base2 binary. Pass text as an argument, or from a pipe or redirect. Output goes to stdout."
	exampleEncode   = "base2 encode hello"
	exampleDecode   = "base2 decode '01101000 01100101 01101100 01101100 01101111'"
	pipeEncode      = "echo hello | "
	pipeDecode      = "echo '01101000 01100101 01101100 01101100 01101111' | "
	encodePath      = "base2 encode"
	decodePath      = "base2 decode"
	stdinNotesFile  = " < notes.txt"
	stdinEncoded    = " < encoded.txt"
	parentHelpUsage = " [command]"
)

// WriteHelp prints aitcoder base2 --help to w.
// w receives the help body. Returns a write error from the underlying writer.
func WriteHelp(w io.Writer) error {
	b := pkghelpdoc.NewBody(w)
	if err := b.WriteIntro(base2Intro); err != nil {
		return err
	}
	if err := b.WriteUsage(toolname.CoderCLI(Name + parentHelpUsage)); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionSubcommands, cmdkit.FormatHelpRows(subregistry.Entries())); err != nil {
		return err
	}
	if err := b.WriteExamples(
		toolname.CoderCLI(exampleEncode),
		toolname.CoderCLI(exampleDecode),
		pipeEncode+toolname.CoderCLI(encodePath),
		pipeDecode+toolname.CoderCLI(decodePath),
		toolname.CoderCLI(encodePath)+stdinNotesFile,
		toolname.CoderCLI(decodePath)+stdinEncoded,
	); err != nil {
		return err
	}
	return b.Finish(toolname.CoderCLI(Name))
}
