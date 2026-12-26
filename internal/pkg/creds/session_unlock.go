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

// SetSessionUnlock stores password or key passphrase for sessionID in the local unlock file.
// Returns path, read, or write errors.
func SetSessionUnlock(sessionID, secret string) error {
	items, err := loadSessionUnlocks()
	if err != nil {
		return err
	}

	items[sessionID] = secret
	return saveSessionUnlocks(items)
}

// GetSessionUnlock returns stored unlock material for sessionID.
// Returns the secret, ErrNotFound when unset, or path/read errors.
func GetSessionUnlock(sessionID string) (string, error) {
	items, err := loadSessionUnlocks()
	if err != nil {
		return "", err
	}

	secret, ok := items[sessionID]
	if !ok || secret == "" {
		return "", ErrNotFound
	}
	return secret, nil
}

// DeleteSessionUnlock removes unlock material for sessionID from the local unlock file.
// Missing entries are ignored. Returns path, read, or write errors.
func DeleteSessionUnlock(sessionID string) error {
	items, err := loadSessionUnlocks()
	if err != nil {
		return err
	}

	if _, ok := items[sessionID]; !ok {
		return nil
	}

	delete(items, sessionID)
	return saveSessionUnlocks(items)
}
