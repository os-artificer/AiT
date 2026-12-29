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

func TestDecode_Default(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"hello%3F", "hello?"},
		{"hello%3f", "hello?"},
		{"a+b", "a+b"},
		{"foo%2Fbar", "foo/bar"},
		{"%FF", "\xff"},
		{"hello%3F\n", "hello?\n"},
	}
	for _, tc := range cases {
		got, err := Decode([]byte(tc.in), false)
		if err != nil {
			t.Fatalf("in=%q err=%v", tc.in, err)
		}
		if string(got) != tc.want {
			t.Fatalf("in=%q got=%q want=%q", tc.in, got, tc.want)
		}
	}
}

func TestDecode_Form(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"hello+world", "hello world"},
		{"%7E%2A", "~*"},
		{"%2B", "+"},
		{"a=hello+world&b=x", "a=hello world&b=x"},
	}
	for _, tc := range cases {
		got, err := Decode([]byte(tc.in), true)
		if err != nil {
			t.Fatalf("in=%q err=%v", tc.in, err)
		}
		if string(got) != tc.want {
			t.Fatalf("in=%q got=%q want=%q", tc.in, got, tc.want)
		}
	}
}

func TestDecode_Invalid(t *testing.T) {
	for _, in := range []string{"%", "%2", "%GG"} {
		if _, err := Decode([]byte(in), false); err == nil {
			t.Fatalf("in=%q expected error", in)
		}
		if _, err := Decode([]byte(in), true); err == nil {
			t.Fatalf("form in=%q expected error", in)
		}
	}
}
