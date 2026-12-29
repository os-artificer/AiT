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

package format

import (
	"io"

	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const (
	formatIntro      = "Pretty-print JSON with a trailing newline. --minify writes compact JSON."
	formatInputIntro = "Pass text as an argument, or from a pipe or redirect. Output goes to stdout."
	formatUsage      = "json format [flags] [text]"
	formatArgsHelp   = "  [text]    JSON text to format; omit to read a pipe or redirect\n"
	formatFlagsHelp  = "  --minify    write compact JSON\n"
)

// WriteHelp prints aitcoder json format --help to w.
// w receives the help body. Returns a write error from the underlying writer.
func WriteHelp(w io.Writer) error {
	b := pkghelpdoc.NewBody(w)
	if err := b.WriteIntro(formatIntro, formatInputIntro); err != nil {
		return err
	}
	if err := b.WriteUsage(toolname.CoderCLI(formatUsage)); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionArguments, formatArgsHelp); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionFlags, formatFlagsHelp); err != nil {
		return err
	}
	if err := b.WriteExamples(
		toolname.CoderCLI(cmdPath)+" "+exampleJSONArg,
		toolname.CoderCLI(cmdPathMinify)+" "+exampleMinifyIn,
		pipeEchoJSON+toolname.CoderCLI(cmdPath),
		pipeEchoJSON+toolname.CoderCLI(cmdPathMinify),
		toolname.CoderCLI(cmdPath)+stdinJSONFile,
		toolname.CoderCLI(cmdPathMinify)+stdinJSONFile,
	); err != nil {
		return err
	}
	return b.Finish(toolname.CoderCLI(cmdPath))
}
