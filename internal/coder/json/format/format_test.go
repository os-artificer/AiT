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

import "testing"

func TestFormat_TrailingToken(t *testing.T) {
	if _, err := Format([]byte(`{"a":1}{"b":2}`), false); err == nil {
		t.Fatal("expected trailing JSON error")
	}
}

func TestFormat_Pretty(t *testing.T) {
	got, err := Format([]byte(`{"b":1,"a":2}`), false)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) == `{"b":1,"a":2}` {
		t.Fatalf("pretty=%s", got)
	}
}
