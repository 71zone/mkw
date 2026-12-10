// Package skills embeds the agent skill that mkw installs.
package skills

import _ "embed"

// MKW is the SKILL.md for the mkw skill.
//
//go:embed mkw/SKILL.md
var MKW string
