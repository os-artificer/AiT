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

package outcap

import (
	"testing"
	"unicode/utf8"
)

func TestWriter_TruncatesAndKeepsUTF8(t *testing.T) {
	w := New(4)
	if _, err := w.Write([]byte("你好")); err != nil {
		t.Fatal(err)
	}
	if !w.Truncated {
		t.Fatal("expected truncated")
	}
	got := w.String()
	if !utf8.ValidString(got) {
		t.Fatalf("invalid utf8 %q", got)
	}
	if got != "你" {
		t.Fatalf("got=%q", got)
	}
}

func TestWriter_KeepsBinaryWhenNotUTF8(t *testing.T) {
	w := New(2)
	if _, err := w.Write([]byte{0xff, 0xfe, 0xfd}); err != nil {
		t.Fatal(err)
	}
	if w.String() != string([]byte{0xff, 0xfe}) {
		t.Fatalf("got=%q", w.String())
	}
}
