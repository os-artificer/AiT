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

	base16dec "github.com/os-artificer/AiT/internal/coder/base16/decode"
	"github.com/os-artificer/AiT/internal/coder/input"
	"github.com/os-artificer/AiT/internal/pkg/errhint"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

const invalidExplain = "Pass hex text."

func runDecode(out io.Writer, args []string) error {
	tries := []string{
		toolname.CoderCLI(exampleEncoded),
		pipeEchoEncoded + toolname.CoderCLI(cmdPath),
		toolname.CoderCLI(cmdPath) + stdinEncoded,
	}
	data, err := input.Read(args, tries...)
	if err != nil {
		return err
	}
	decoded, err := base16dec.Decode(data)
	if err != nil {
		return errhint.WithTry(err, invalidExplain, tries...)
	}
	_, err = out.Write(decoded)
	return err
}
