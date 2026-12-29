//go:build uidisk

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

package serve

import (
	"github.com/os-artificer/AiT/internal/ui/uiconst"

	"github.com/spf13/cobra"
)

const staticDirFlag = "static-dir"

func bindServeFlags(cmd *cobra.Command, listen, staticDir *string) {
	cmd.Flags().StringVar(listen, uiconst.ListenFlag, "", "HTTP listen address (default "+uiconst.DefaultListen+")")
	cmd.Flags().StringVar(staticDir, staticDirFlag, "", "Directory that holds index.html, app.js, and app.css")
}
