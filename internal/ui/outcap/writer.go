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

// Package outcap caps captured external command output.
package outcap

// Writer stores at most max bytes and discards the rest.
type Writer struct {
	max int
	buf []byte
	// Truncated is true when Write discarded bytes past the cap.
	Truncated bool
}

// Write stores p until the configured byte cap is reached.
// p is the next output chunk. Write always reports len(p) and a nil error so the child process can finish.
// Bytes beyond the cap are discarded and Truncated is set.
func (w *Writer) Write(p []byte) (int, error) {
	remain := w.max - len(w.buf)
	if remain <= 0 {
		w.Truncated = true
		return len(p), nil
	}
	if len(p) > remain {
		w.buf = append(w.buf, p[:remain]...)
		w.Truncated = true
		return len(p), nil
	}
	w.buf = append(w.buf, p...)
	return len(p), nil
}

// String returns the bytes stored so far, without discarded overflow.
// When Truncated is set, an incomplete trailing UTF-8 rune is dropped so valid text stays text.
func (w *Writer) String() string {
	if !w.Truncated {
		return string(w.buf)
	}
	return string(trimIncompleteRune(w.buf))
}
