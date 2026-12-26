//go:build linux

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

package linux

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteCPUMax_AboveOneCore(t *testing.T) {
	dir := t.TempDir()
	if err := WriteCPUMax(dir, 150); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "cpu.max"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "150000 100000\n" {
		t.Fatalf("cpu.max=%q", data)
	}
}

func TestWriteIOMax_AndMemoryMax(t *testing.T) {
	dir := t.TempDir()
	if err := WriteMemoryMax(dir, 4096); err != nil {
		t.Fatal(err)
	}
	if err := WriteIOMax(dir, 8, 1, 10, 0); err != nil {
		t.Fatal(err)
	}
	io, err := os.ReadFile(filepath.Join(dir, "io.max"))
	if err != nil {
		t.Fatal(err)
	}
	if string(io) != "8:1 rbps=10 wbps=max\n" {
		t.Fatalf("io.max=%q", io)
	}
}

// KP5 Windows Job Object portion retired with PAL Windows contraction.

func TestWriteCPUMax_FakeSysfs(t *testing.T) {
	dir := t.TempDir()
	if err := WriteCPUMax(dir, 50); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "cpu.max"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "50000 100000\n" {
		t.Fatalf("cpu.max=%q", data)
	}
}
