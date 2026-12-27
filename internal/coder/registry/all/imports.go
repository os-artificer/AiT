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

// Package all blank-imports every top-level aitcoder command registrar.
package all

import (
	_ "github.com/os-artificer/AiT/internal/coder/base16"
	_ "github.com/os-artificer/AiT/internal/coder/base2"
	_ "github.com/os-artificer/AiT/internal/coder/base32"
	_ "github.com/os-artificer/AiT/internal/coder/base64"
	_ "github.com/os-artificer/AiT/internal/coder/base64url"
	_ "github.com/os-artificer/AiT/internal/coder/base8"
	_ "github.com/os-artificer/AiT/internal/coder/bin"
	_ "github.com/os-artificer/AiT/internal/coder/hex"
	_ "github.com/os-artificer/AiT/internal/coder/json"
	_ "github.com/os-artificer/AiT/internal/coder/oct"
	_ "github.com/os-artificer/AiT/internal/coder/url"
	_ "github.com/os-artificer/AiT/internal/coder/version"
	_ "github.com/os-artificer/AiT/internal/coder/yaml"
)
