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
		"01101000 01100101 01101100 01101100 01101111",
		"0110100001100101011011000110110001101111",
		"  01101000 01100101 01101100 01101100 01101111\n",
		"0110100 0",
		"0b01101000 0b01100101 0b01101100 0b01101100 0b01101111",
		"0B0110100001100101011011000110110001101111",
	} {
		got, err := Decode([]byte(in))
		if err != nil {
			t.Fatalf("in=%q err=%v", in, err)
		}
		if in == "0110100 0" {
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
	for _, in := range []string{"!!!!", "1101000", "0b", "   ", "0110100a"} {
		if _, err := Decode([]byte(in)); err == nil {
			t.Fatalf("expected invalid Base2 error for %q", in)
		}
	}
}
