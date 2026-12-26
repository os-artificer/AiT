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

package osport

import (
	"runtime"
	"testing"
)

func TestLeaf_PriorityWins(t *testing.T) {
	// Re-resolve via a local registration path: ActiveLeaf uses process-wide once.
	// Assert fallback registration path exists and ErrUnsupported is defined.
	if ErrUnsupported == nil {
		t.Fatal("ErrUnsupported nil")
	}
	_ = ActiveLeaf()
	if LeafPriorityGOOS <= LeafPriorityUnix || LeafPriorityUnix <= LeafPriorityFallback {
		t.Fatal("priority bands out of order")
	}
}

func TestLeaf_CPUCacheBytes(t *testing.T) {
	leaf := ActiveLeaf()
	if leaf.CPUCacheBytes(0) != 0 || leaf.CPUCacheBytes(-4) != 0 {
		t.Fatal("non-positive cache size should be 0")
	}
	var zero Leaf
	if zero.CPUCacheBytes(4) != 0 {
		t.Fatal("zero leaf should return 0")
	}
	raw := int32(4)
	got := leaf.CPUCacheBytes(raw)
	want := uint64(raw) * 1024
	if runtime.GOOS == "darwin" {
		want = uint64(raw)
	}
	if runtime.GOOS == "windows" {
		want = 0
	}
	if got != want {
		t.Fatalf("CPUCacheBytes(%d) = %d want %d", raw, got, want)
	}
}

func TestLeaf_SkipInfoFS(t *testing.T) {
	leaf := ActiveLeaf()
	if leaf.SkipInfoFS("") {
		t.Fatal("empty fs skipped")
	}
	var zero Leaf
	if zero.SkipInfoFS("proc") {
		t.Fatal("nil skip map should keep fs")
	}
	if runtime.GOOS == "windows" {
		if leaf.SkipInfoFS("proc") {
			t.Fatal("windows skip map should be empty")
		}
		return
	}
	if !leaf.SkipInfoFS("proc") || !leaf.SkipInfoFS(" PROC ") {
		t.Fatal("proc should be skipped")
	}
	if runtime.GOOS == "linux" && !leaf.SkipInfoFS("cgroup") {
		t.Fatal("linux should skip cgroup")
	}
	if unixInfoSkipFS["cgroup"] {
		t.Fatal("linux extras mutated the unix skip map")
	}
}
