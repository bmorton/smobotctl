// Package smobotctl holds the agent-facing documents embedded in the binary.
package smobotctl

import _ "embed"

// Skill is the agent skill served by `smobotctl skill show`.
//
//go:embed skills/smobotctl/SKILL.md
var Skill string

// LLMs is the llms.txt overview served by `smobotctl skill show --llms`.
//
//go:embed llms.txt
var LLMs string
