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
	"fmt"
	"io"

	"github.com/os-artificer/AiT/internal/coder/input"
	"github.com/os-artificer/AiT/internal/pkg/errhint"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const invalidExplain = "Pass a single JSON value."

func runFormat(out io.Writer, args []string, minify bool) error {
	tries := []string{
		toolname.CoderCLI(cmdPath) + " " + tryJSONArg,
		pipeEchoJSON + toolname.CoderCLI(cmdPath),
		toolname.CoderCLI(cmdPath) + stdinJSONFile,
	}
	data, err := input.Read(args, tries...)
	if err != nil {
		return err
	}
	formatted, err := Format(data, minify)
	if err != nil {
		return errhint.WithTry(err, invalidExplain, tries...)
	}
	_, err = fmt.Fprintln(out, string(formatted))
	return err
}
