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

package creds

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/os-artificer/AiT/internal/pkg/config"
	"github.com/os-artificer/AiT/internal/pkg/platform"
)

func TestProviderAPIKey_RoundTripConfig(t *testing.T) {
	UseFileBackend(t)

	const key = "secret-deep"
	if err := SetDeepseekAPIKey(key); err != nil {
		t.Fatal(err)
	}

	got, err := GetProviderAPIKey(config.ProviderDeepseek)
	if err != nil || got != key {
		t.Fatalf("ai path get=%q err=%v", got, err)
	}
	if alias, err := GetDeepseekAPIKey(); err != nil || alias != key {
		t.Fatalf("alias get=%q err=%v", alias, err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	pc, ok := cfg.Provider(config.ProviderDeepseek)
	if !ok || pc.APIKey != key {
		t.Fatalf("config api_key=%q ok=%v", pc.APIKey, ok)
	}

	path, err := platform.ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "api_key:") || !strings.Contains(string(raw), key) {
		t.Fatalf("config.yaml missing api_key: %s", raw)
	}
}

func TestProviderAPIKey_Missing(t *testing.T) {
	UseFileBackend(t)

	if _, err := GetProviderAPIKey(config.ProviderDeepseek); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestProviderAPIKey_Minimax(t *testing.T) {
	UseFileBackend(t)

	const key = "mini-secret"
	if err := SetProviderAPIKey(config.ProviderMinimax, key); err != nil {
		t.Fatal(err)
	}
	got, err := GetProviderAPIKey(config.ProviderMinimax)
	if err != nil || got != key {
		t.Fatalf("got=%q err=%v", got, err)
	}
}
