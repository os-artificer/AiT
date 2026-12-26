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

package tooldispatch_test

import (
	"context"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/tooldispatch"
	"github.com/os-artificer/AiT/internal/pkg/toolname"
)

// TestExecToolbox_RejectsCoder covers CD11 for the Agent toolbox whitelist.
func TestExecToolbox_RejectsCoder(t *testing.T) {
	err := tooldispatch.ExecToolbox(context.Background(), []string{toolname.Coder, "base64", "encode", "hello"}, discard{}, discard{})
	if err == nil || !strings.Contains(err.Error(), "unknown toolbox binary") {
		t.Fatalf("err=%v", err)
	}
}
