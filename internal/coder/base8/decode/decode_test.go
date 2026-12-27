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

import "testing"

func TestDecode_SpacedAndCompact(t *testing.T) {
	for _, in := range []string{
		"150 145 154 154 157",
		"150145154154157",
		"  150 145 154 154 157\n",
		"15 0",
		"0o150 0o145 0o154 0o154 0o157",
		"0O150145154154157",
	} {
		got, err := Decode([]byte(in))
		if err != nil {
			t.Fatalf("in=%q err=%v", in, err)
		}
		if in == "15 0" {
			if string(got) != "h" {
				t.Fatalf("in=%q got=%q", in, got)
			}
			continue
		}
		if string(got) != "hello" {
			t.Fatalf("in=%q got=%q", in, got)
		}
	}
}

func TestDecode_Invalid(t *testing.T) {
	for _, in := range []string{"!!!!", "77", "400", "0o", "   ", "18"} {
		if _, err := Decode([]byte(in)); err == nil {
			t.Fatalf("expected invalid Base8 error for %q", in)
		}
	}
}
