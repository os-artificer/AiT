//go:build !uidisk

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

package assets

import "embed"

//go:embed static/index.html static/app.js static/app.css
var staticFS embed.FS

var (
	indexHTML = mustRead("static/index.html")
	appJS     = mustRead("static/app.js")
	appCSS    = mustRead("static/app.css")
)

type embedSource struct{}

// Open returns the embedded UI files.
// staticDir is ignored in the default build. The returned source reads the files compiled into this package.
func Open(staticDir string) (Source, error) {
	_ = staticDir
	return embedSource{}, nil
}

func (embedSource) IndexHTML() ([]byte, error) {
	return indexHTML, nil
}

func (embedSource) Script() ([]byte, error) {
	return appJS, nil
}

func (embedSource) Style() ([]byte, error) {
	return appCSS, nil
}
