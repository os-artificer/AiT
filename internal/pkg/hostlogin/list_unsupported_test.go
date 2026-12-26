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
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestListWith_ErrListUnsupportedShortCircuits(t *testing.T) {
	collect := func(context.Context, string) ([]Record, error) {
		return nil, fmt.Errorf("%w", ErrListUnsupported)
	}
	_, err := ListWith(context.Background(), Query{Kind: KindAll, Limit: 10}, collect, time.Now())
	if !errors.Is(err, ErrListUnsupported) {
		t.Fatalf("err=%v want ErrListUnsupported", err)
	}
	if errors.Is(err, ErrAllSourcesFailed) {
		t.Fatal("must not upgrade to ErrAllSourcesFailed")
	}
}
