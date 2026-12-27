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

package base64url

import (
	"io"

	"github.com/os-artificer/AiT/internal/coder/base64url/subregistry"
	"github.com/os-artificer/AiT/internal/coder/cmdkit"
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const (
	base64urlIntro  = "Encode or decode URL-safe Base64. The alphabet uses - and _ in place of + and /."
	base64urlInput  = "Pass text as an argument, or from a pipe or redirect. Output goes to stdout."
	exampleEncode   = "base64url encode 'https://example.com/?q=hello world'"
	exampleDecode   = "base64url decode aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA=="
	pipeEncode      = "echo 'https://example.com/?q=hello world' | "
	pipeDecode      = "echo aHR0cHM6Ly9leGFtcGxlLmNvbS8_cT1oZWxsbyB3b3JsZA== | "
	encodePath      = "base64url encode"
	decodePath      = "base64url decode"
	stdinNotesFile  = " < notes.txt"
	stdinEncoded    = " < encoded.txt"
	parentHelpUsage = " [command]"
)

// WriteHelp prints aitcoder base64url --help to w.
// w receives the help body. Returns a write error from the underlying writer.
func WriteHelp(w io.Writer) error {
	b := pkghelpdoc.NewBody(w)
	if err := b.WriteIntro(base64urlIntro, base64urlInput); err != nil {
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
