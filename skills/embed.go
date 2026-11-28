// Package skills embeds the skills that ship with the skigard binary.
package skills

import "embed"

// Bundled is installed by `skigard init` on a new home. The other directories here are examples, not bundled.
//
//go:embed all:skigard
var Bundled embed.FS

// BundledName is the directory (and skill name) inside Bundled.
const BundledName = "skigard"
