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

// Package input reads aitcoder command text from a positional argument or piped stdin.
package input

import (
	"os"

	"github.com/os-artificer/AiT/internal/pkg/errhint"
	"github.com/os-artificer/AiT/internal/pkg/terminal"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

// Read returns command input from args or piped stdin.
// args is the leftover positional argv after flags. A single argument is used as the text.
// With no argument, stdin is read when it is not a TTY. tries are the errhint Try lines for this command.
// Returns errhint when stdin is a TTY, the input is empty, or more than one argument is given.
func Read(args []string, tries ...string) ([]byte, error) {
	if len(tries) == 0 {
		tries = []string{toolname.CoderCLI(helpTry)}
	}
	if len(args) > 1 {
		return nil, errhint.WithTryMsg(tooManyArgsMsg, tooManyArgsExplain, tries...)
	}
	if len(args) == 1 {
		return argumentBytes(args[0], tries...)
	}
	if terminal.IsTerminalFile(os.Stdin) {
		return nil, errhint.WithTryMsg(ttyInputMsg, ttyInputExplain, tries...)
	}
	return readStdin(os.Stdin, tries...)
}
