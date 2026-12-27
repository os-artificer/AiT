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

package aicoder

import (
	"io"

	"github.com/os-artificer/AiT/internal/coder/registry"
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

// WriteRootHelp prints aitcoder --help to w.
// w receives the help body. Returns a write error from the underlying writer.
func WriteRootHelp(w io.Writer) error {
	b := pkghelpdoc.NewBody(w)
	if err := b.WriteIntro(rootHelpIntro); err != nil {
		return err
	}
	if err := b.WriteUsage(toolname.CoderCLI(rootHelpUsage)); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionCommands, formatRootCommands(registry.RootHelpEntries())); err != nil {
		return err
	}
	if err := b.WriteExamples(
		toolname.CoderCLI(exampleBase2Encode),
		toolname.CoderCLI(exampleBase2Decode),
		toolname.CoderCLI(exampleBinEncode),
		toolname.CoderCLI(exampleBase8Encode),
		toolname.CoderCLI(exampleBase8Decode),
		toolname.CoderCLI(exampleOctEncode),
		toolname.CoderCLI(exampleHexEncode),
		toolname.CoderCLI(exampleHexDecode),
		toolname.CoderCLI(exampleBase16Encode),
		toolname.CoderCLI(exampleBase16Decode),
		toolname.CoderCLI(exampleBase32Encode),
		toolname.CoderCLI(exampleBase32Decode),
		toolname.CoderCLI(exampleEncodeHello),
		pipeEncode+toolname.CoderCLI(exampleEncodeCmd),
		toolname.CoderCLI(exampleEncodeCmd)+stdinNotesFile,
		toolname.CoderCLI(exampleDecodeHello),
		pipeDecode+toolname.CoderCLI(exampleDecodeCmd),
		toolname.CoderCLI(exampleDecodeCmd)+stdinEncodedFile,
		toolname.CoderCLI(exampleBase64urlEnc),
		toolname.CoderCLI(exampleBase64urlDec),
		toolname.CoderCLI(exampleURLEncode),
		toolname.CoderCLI(exampleURLDecode),
		toolname.CoderCLI(exampleJSONMinify)+exampleJSONArg,
		pipeJSON+toolname.CoderCLI(exampleJSONFormat),
		toolname.CoderCLI(exampleJSONFormat)+stdinJSONFile,
		toolname.CoderCLI(exampleYAMLFormat)+exampleYAMLArg,
		pipeYAML+toolname.CoderCLI(exampleYAMLFormat),
		toolname.CoderCLI(exampleYAMLFormat)+stdinYAMLFile,
		toolname.CoderCLI(exampleVersion),
	); err != nil {
		return err
	}
	return b.Finish(toolname.CoderCLI(""))
}
