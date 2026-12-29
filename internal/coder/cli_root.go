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

import "os"

// Execute runs the aitcoder CLI on os.Stdout and os.Stderr.
// args are the arguments after the program name. Empty args print help.
// Returns an unknown-command hint, a command error, or a write error from help or version.
func Execute(args []string) error {
	return ExecuteWriters(args, os.Stdout, os.Stderr)
}
