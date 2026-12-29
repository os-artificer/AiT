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

package encode

import (
	"io"

	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const (
	encodeIntro      = "Encode URL text with a trailing newline. Default encoding follows RFC 3986 component data."
	encodeModeIntro  = "--keep-reserved assumes reserved characters are delimiters. --form encodes one form field."
	encodeAgainIntro = "Already-encoded text is encoded again. Output goes to stdout."
	encodeInputIntro = "Pass text as an argument, or from a pipe or redirect."
	encodeUsage      = "url encode [flags] [text]"
	encodeArgsHelp   = "  [text]    text to encode; omit to read a pipe or redirect\n"
	encodeFlagsHelp  = "  --keep-reserved    keep RFC 3986 reserved delimiters\n" +
		"  --form             encode one application/x-www-form-urlencoded field\n"
)

// WriteHelp prints aitcoder url encode --help to w.
// w receives the help body. Returns a write error from the underlying writer.
func WriteHelp(w io.Writer) error {
	b := pkghelpdoc.NewBody(w)
	if err := b.WriteIntro(encodeIntro, encodeModeIntro, encodeAgainIntro, encodeInputIntro); err != nil {
		return err
	}
	if err := b.WriteUsage(toolname.CoderCLI(encodeUsage)); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionArguments, encodeArgsHelp); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionFlags, encodeFlagsHelp); err != nil {
		return err
	}
	if err := b.WriteExamples(
		toolname.CoderCLI(exampleHello),
		toolname.CoderCLI(exampleKeep),
		toolname.CoderCLI(exampleForm),
		pipeEchoHello+toolname.CoderCLI(cmdPath),
		toolname.CoderCLI(cmdPath)+stdinNotesFile,
	); err != nil {
		return err
	}
	return b.Finish(toolname.CoderCLI(cmdPath))
}
