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
	"fmt"
	"io"

	base16enc "github.com/os-artificer/AiT/internal/coder/base16/encode"
	"github.com/os-artificer/AiT/internal/coder/input"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

func runEncode(out io.Writer, args []string) error {
	data, err := input.Read(
		args,
		toolname.CoderCLI(exampleHello),
		pipeEchoHello+toolname.CoderCLI(cmdPath),
		toolname.CoderCLI(cmdPath)+stdinNotesFile,
	)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, base16enc.Encode(data))
	return err
}
