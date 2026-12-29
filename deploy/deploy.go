// Package deploy holds the ready files for pipelines and servers, and the guide to them.
package deploy

import "embed"

// Files holds the guides and the files they tell people to copy.
//
//go:embed *.md *.yml *.service *.sh *.ps1
var Files embed.FS
