// Package api holds the OpenAPI 3.1 contract of each Harmattan service.
package api

import "embed"

// Files holds practice.json, live.json and receive.json.
//
//go:embed *.json
var Files embed.FS
