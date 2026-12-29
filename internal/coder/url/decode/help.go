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

package decode

import (
	"io"

	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const (
	decodeIntro      = "Decode percent-encoded URL text and write the original bytes with no extra newline."
	decodeModeIntro  = "Default decode leaves + unchanged. --form turns + into space. Input whitespace is kept."
	decodePipeIntro  = "Piping encode output into decode keeps the encode newline."
	decodeInputIntro = "Pass text as an argument, or from a pipe or redirect. Output goes to stdout."
	decodeUsage      = "url decode [flags] [text]"
	decodeArgsHelp   = "  [text]    percent-encoded URL text to decode; omit to read a pipe or redirect\n"
	decodeFlagsHelp  = "  --form    treat + as space, as in application/x-www-form-urlencoded\n"
)

// WriteHelp prints aitcoder url decode --help to w.
// w receives the help body. Returns a write error from the underlying writer.
func WriteHelp(w io.Writer) error {
	b := pkghelpdoc.NewBody(w)
	if err := b.WriteIntro(decodeIntro, decodeModeIntro, decodePipeIntro, decodeInputIntro); err != nil {
		return err
	}
	if err := b.WriteUsage(toolname.CoderCLI(decodeUsage)); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionArguments, decodeArgsHelp); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionFlags, decodeFlagsHelp); err != nil {
		return err
	}
	if err := b.WriteExamples(
		toolname.CoderCLI(exampleEncoded),
		toolname.CoderCLI(exampleForm),
		pipeEchoEncoded+toolname.CoderCLI(cmdPath),
		toolname.CoderCLI(cmdPath)+stdinEncoded,
	); err != nil {
		return err
	}
	return b.Finish(toolname.CoderCLI(cmdPath))
}
