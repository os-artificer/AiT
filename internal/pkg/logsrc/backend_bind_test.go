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

package logsrc_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/appinit"
	"github.com/os-artificer/AiT/internal/pkg/logsrc"
)

func TestUseLogs_NilIsUnsupported(t *testing.T) {
	logsrc.UseLogs(nil)
	t.Cleanup(appinit.BindForTest)

	_, err := logsrc.Chains()
	if !errors.Is(err, logsrc.ErrLogsUnsupported) {
		t.Fatalf("Chains err=%v want ErrLogsUnsupported", err)
	}

	_, err = logsrc.DefaultResolver().Probe(logsrc.Query{})
	if !errors.Is(err, logsrc.ErrLogsUnsupported) {
		t.Fatalf("Probe err=%v want ErrLogsUnsupported", err)
	}
	if !strings.Contains(err.Error(), "Try:") {
		t.Fatalf("missing Try: %v", err)
	}
}
