// Package skills embeds the coding-agent skill that ships with review-ios-app, so the CLI
// can install it (review-ios-app install-skill) and the repo can be used as a Claude Code plugin.
package skills

import _ "embed"

// ReviewIOSApp is skills/review-ios-app/SKILL.md.
//
//go:embed review-ios-app/SKILL.md
var ReviewIOSApp []byte
