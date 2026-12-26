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

package registry

import "github.com/spf13/cobra"

// AttachRoot adds all registered commands to root in Order ascending.
// root receives the top-level Cobra commands. d is passed to each NewCobra.
// A nil root panics. AttachRoot returns nothing after the commands are added.
func AttachRoot(root *cobra.Command, d Deps) {
	for _, c := range sortedRegistered() {
		root.AddCommand(c.NewCobra(d))
	}
}
