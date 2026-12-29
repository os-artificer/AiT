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

package encode

import "testing"

func TestEncode_Component(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"hello?", "hello%3F"},
		{"a/b c", "a%2Fb%20c"},
		{"!'()*", "%21%27%28%29%2A"},
		{"~", "~"},
		{"你好", "%E4%BD%A0%E5%A5%BD"},
		{"a+b", "a%2Bb"},
		{"hello%3F", "hello%253F"},
		{"hello world", "hello%20world"},
	}
	for _, tc := range cases {
		got := Encode([]byte(tc.in), false, false)
		if got != tc.want {
			t.Fatalf("in=%q got=%q want=%q", tc.in, got, tc.want)
		}
	}
}

func TestEncode_KeepReserved(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"https://example.com/a b", "https://example.com/a%20b"},
		{"http://[::1]/a b", "http://[::1]/a%20b"},
		{"a=1&b=hello world", "a=1&b=hello%20world"},
		{"a+b", "a+b"},
		{"foo%2Fbar", "foo%252Fbar"},
	}
	for _, tc := range cases {
		got := Encode([]byte(tc.in), true, false)
		if got != tc.want {
			t.Fatalf("in=%q got=%q want=%q", tc.in, got, tc.want)
		}
	}
}

func TestEncode_Form(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"hello world", "hello+world"},
		{"~*", "%7E*"},
		{"a=1", "a%3D1"},
		{"a+b", "a%2Bb"},
	}
	for _, tc := range cases {
		got := Encode([]byte(tc.in), false, true)
		if got != tc.want {
			t.Fatalf("in=%q got=%q want=%q", tc.in, got, tc.want)
		}
	}
}
