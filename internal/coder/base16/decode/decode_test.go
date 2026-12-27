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

func TestDecode_TrimsSpace(t *testing.T) {
	got, err := Decode([]byte("  68656C6C6F\n"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("got=%q", got)
	}
}

func TestDecode_Invalid(t *testing.T) {
	for _, in := range []string{"!!!!", "68656c6c6", "0x68656c6c6f"} {
		if _, err := Decode([]byte(in)); err == nil {
			t.Fatalf("expected invalid Base16 error for %q", in)
		}
	}
}
