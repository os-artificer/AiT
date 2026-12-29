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

func TestDecode_Prefixed(t *testing.T) {
	for _, in := range []string{"0xfa", "0XFA", "0x68656c6c6f", "0x68 0x65 0x6c 0x6c 0x6f"} {
		got, err := Decode([]byte(in))
		if err != nil {
			t.Fatalf("in=%q err=%v", in, err)
		}
		if in == "0xfa" || in == "0XFA" {
			if len(got) != 1 || got[0] != 0xfa {
				t.Fatalf("in=%q got=%v", in, got)
			}
			continue
		}
		if string(got) != "hello" {
			t.Fatalf("in=%q got=%q", in, got)
		}
	}
}

func TestDecode_Invalid(t *testing.T) {
	for _, in := range []string{"!!!!", "68656c6c6", "0x", "68 65 6c 6c 6f", "0x68 65"} {
		if _, err := Decode([]byte(in)); err == nil {
			t.Fatalf("expected invalid Base16 error for %q", in)
		}
	}
}
