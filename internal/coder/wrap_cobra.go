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

package aicoder

import (
	"strings"

	"github.com/os-artificer/AiT/internal/pkg/errhint"
)

func wrapCobraError(args []string, err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), tryMarker) {
		return err
	}

	tries := cobraHelpTries(args)
	if isUnknownCobraError(args, err.Error()) {
		return errhint.WithTry(err, unknownCommandExplain, tries...)
	}
	return errhint.WithTry(err, invalidArgsExplain, tries...)
}
