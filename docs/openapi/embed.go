// Package openapi embeds all modular OpenAPI YAML specifications and the interactive Swagger UI.
package openapi

import "embed"

// FS embeds index.html, common.yaml, versions.json, and all per-module YAML files under modules/.
//
//go:embed index.html common.yaml versions.json modules/*.yaml
var FS embed.FS
