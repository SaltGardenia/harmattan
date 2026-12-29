// Package docs holds the documents that become Harmattan's documentation pages.
package docs

import "embed"

// Files holds the guides, the exercises and the pictures. docs/adr and docs/research stay out: they are for people who change Harmattan.
//
//go:embed *.md exercises images
var Files embed.FS
