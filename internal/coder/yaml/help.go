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

package yaml

import (
	"io"

	"github.com/os-artificer/AiT/internal/coder/cmdkit"
	"github.com/os-artificer/AiT/internal/coder/yaml/subregistry"
	pkghelpdoc "github.com/os-artificer/AiT/internal/pkg/helpdoc"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const (
	yamlIntro       = "Re-encode YAML. Comments and original key order are not preserved."
	yamlInputIntro  = "Pass text as an argument, or from a pipe or redirect. Output goes to stdout."
	exampleFormat   = "yaml format"
	exampleInline   = `yaml format "a: 1"`
	pipeEchoYAML    = "echo 'a: 1' | "
	stdinYAMLFile   = " < data.yaml"
	parentHelpUsage = " [command]"
)

// WriteHelp prints aitcoder yaml --help to w.
// w receives the help body. Returns a write error from the underlying writer.
func WriteHelp(w io.Writer) error {
	b := pkghelpdoc.NewBody(w)
	if err := b.WriteIntro(yamlIntro, yamlInputIntro); err != nil {
		return err
	}
	if err := b.WriteUsage(toolname.CoderCLI(Name + parentHelpUsage)); err != nil {
		return err
	}
	if err := b.WriteSection(pkghelpdoc.SectionSubcommands, cmdkit.FormatHelpRows(subregistry.Entries())); err != nil {
		return err
	}
	if err := b.WriteExamples(
		toolname.CoderCLI(exampleInline),
		pipeEchoYAML+toolname.CoderCLI(exampleFormat),
		toolname.CoderCLI(exampleFormat)+stdinYAMLFile,
	); err != nil {
		return err
	}
	return b.Finish(toolname.CoderCLI(Name))
}
