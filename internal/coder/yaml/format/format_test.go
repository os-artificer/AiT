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

func TestFormat_EmptyDocument(t *testing.T) {
	if _, err := Format([]byte("")); err == nil {
		t.Fatal("expected empty YAML error")
	}
}

func TestFormat_ExtraDocument(t *testing.T) {
	if _, err := Format([]byte("a: 1\n---\nb: 2\n")); err == nil {
		t.Fatal("expected extra YAML document error")
	}
}

func TestFormat_SingleDocument(t *testing.T) {
	got, err := Format([]byte("b: 1\na: 2\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 {
		t.Fatal("empty formatted YAML")
	}
}

func TestFormat_NullDocument(t *testing.T) {
	got, err := Format([]byte("null\n"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "null\n" {
		t.Fatalf("got=%q", got)
	}
}

func TestFormat_TildeDocument(t *testing.T) {
	got, err := Format([]byte("~\n"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "null\n" {
		t.Fatalf("got=%q", got)
	}
}
