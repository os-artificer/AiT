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
	"fmt"
	"strings"

	"github.com/os-artificer/AiT/internal/pkg/config"
)

// SetProviderAPIKey stores the API key for provider in config.yaml (ai.providers.<id>.api_key).
// provider must be a known ID such as deepseek or minimax.
// Returns config Load/Save errors, or an unknown-provider error.
func SetProviderAPIKey(provider, key string) error {
	if !config.IsKnownProvider(provider) {
		return fmt.Errorf("unknown provider %q", provider)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if err := cfg.SetKey("ai.providers."+provider+".api_key", key); err != nil {
		return err
	}
	return config.Save(cfg)
}

// GetProviderAPIKey returns the API key for provider from config.yaml.
// Returns ErrNotFound when the key is unset, or config Load errors.
func GetProviderAPIKey(provider string) (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}

	pc, ok := cfg.Provider(provider)
	if !ok {
		return "", ErrNotFound
	}

	key := strings.TrimSpace(pc.APIKey)
	if key == "" {
		return "", ErrNotFound
	}
	return key, nil
}

// SetDeepseekAPIKey stores the Deepseek API key in config.yaml (alias for ai.providers.deepseek.api_key).
// Returns config Load/Save errors from the underlying provider backend.
func SetDeepseekAPIKey(key string) error {
	return SetProviderAPIKey(config.ProviderDeepseek, key)
}

// GetDeepseekAPIKey returns the Deepseek API key from config.yaml.
// Returns the key string, or ErrNotFound / config Load errors.
func GetDeepseekAPIKey() (string, error) {
	return GetProviderAPIKey(config.ProviderDeepseek)
}
