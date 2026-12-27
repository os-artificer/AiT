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

package input

import (
	"os"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/toolname"

	"github.com/creack/pty"
)

func TestRead_Argument(t *testing.T) {
	got, err := Read([]string{"hello"})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("got=%q", got)
	}
}

func TestRead_EmptyArgument(t *testing.T) {
	_, err := Read([]string{""})
	if err == nil {
		t.Fatal("expected empty input error")
	}
	if !strings.Contains(err.Error(), "argument") || !strings.Contains(err.Error(), "pipe or redirect") {
		t.Fatalf("empty input explain: %v", err)
	}
}

func TestRead_PipeStdin(t *testing.T) {
	swapPipeStdin(t, "piped")
	got, err := Read(nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "piped" {
		t.Fatalf("got=%q", got)
	}
}

func TestRead_TTYRejects(t *testing.T) {
	swapTTYStdin(t)
	_, err := Read(nil, toolname.CoderCLI("yaml format")+" < data.yaml")
	if err == nil {
		t.Fatal("expected TTY rejection")
	}
	if !strings.Contains(err.Error(), "yaml format") {
		t.Fatalf("err=%v", err)
	}
	if !strings.Contains(err.Error(), "argument") || !strings.Contains(err.Error(), "pipe or redirect") {
		t.Fatalf("tty input explain: %v", err)
	}
}

func swapPipeStdin(t *testing.T, text string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = old
		_ = r.Close()
	})
}

func swapTTYStdin(t *testing.T) {
	t.Helper()
	ptty, tty, err := pty.Open()
	if err != nil {
		t.Fatalf("pty.Open: %v", err)
	}
	old := os.Stdin
	os.Stdin = tty
	t.Cleanup(func() {
		os.Stdin = old
		_ = tty.Close()
		_ = ptty.Close()
	})
}
