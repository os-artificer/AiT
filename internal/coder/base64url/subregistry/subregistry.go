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

// Package subregistry collects aitcoder base64url subcommands registered from init hooks.
package subregistry

import "github.com/os-artificer/AiT/internal/coder/cmdkit"

var reg = cmdkit.NewRegistry(registryLabel)

// Command is the extension point for an aitcoder base64url subcommand.
type Command = cmdkit.Command

// Entry is name and short description for parent help.
type Entry = cmdkit.Entry
