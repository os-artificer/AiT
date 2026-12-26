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

package hostlogin

import (
	"context"
	"fmt"
	"sync"
)

// LoginList collects login records for one kind (session|login|failed).
type LoginList interface {
	Collect(ctx context.Context, kind string) ([]Record, error)
}

// LoginClear resolves classic login-history files to truncate for kind.
type LoginClear interface {
	ClearTargets(kind string) ([]ClearedTarget, error)
}

type loginListState struct {
	mu    sync.RWMutex
	bound bool
	list  LoginList
}

type loginClearState struct {
	mu    sync.RWMutex
	bound bool
	clear LoginClear
}

var (
	defaultLoginList  = &loginListState{}
	defaultLoginClear = &loginClearState{}
)

type unsupportedLoginList struct{}

func (unsupportedLoginList) Collect(context.Context, string) ([]Record, error) {
	return nil, fmt.Errorf("%w", ErrListUnsupported)
}

type unsupportedLoginClear struct{}

func (unsupportedLoginClear) ClearTargets(string) ([]ClearedTarget, error) {
	return nil, fmt.Errorf("%w", ErrClearUnsupported)
}

// UseLoginList installs the LoginList backend.
// A nil backend installs the facade unsupported implementation (ErrListUnsupported).
func UseLoginList(list LoginList) {
	defaultLoginList.mu.Lock()
	defer defaultLoginList.mu.Unlock()
	defaultLoginList.bound = true
	if list == nil {
		defaultLoginList.list = unsupportedLoginList{}
		return
	}
	defaultLoginList.list = list
}

// UseLoginClear installs the LoginClear backend.
// A nil backend installs the facade unsupported implementation (ErrClearUnsupported).
func UseLoginClear(clear LoginClear) {
	defaultLoginClear.mu.Lock()
	defer defaultLoginClear.mu.Unlock()
	defaultLoginClear.bound = true
	if clear == nil {
		defaultLoginClear.clear = unsupportedLoginClear{}
		return
	}
	defaultLoginClear.clear = clear
}

func activeLoginList() (LoginList, error) {
	defaultLoginList.mu.RLock()
	defer defaultLoginList.mu.RUnlock()
	if !defaultLoginList.bound || defaultLoginList.list == nil {
		return nil, fmt.Errorf("%w", ErrBackendNotBound)
	}
	return defaultLoginList.list, nil
}

func activeLoginClear() (LoginClear, error) {
	defaultLoginClear.mu.RLock()
	defer defaultLoginClear.mu.RUnlock()
	if !defaultLoginClear.bound || defaultLoginClear.clear == nil {
		return nil, fmt.Errorf("%w", ErrBackendNotBound)
	}
	return defaultLoginClear.clear, nil
}
