// Package smobotctl holds the agent-facing documents embedded in the binary.
package smobotctl

import "embed"

// Skills holds the agent skills, one directory per skill under skills/, each
// with a SKILL.md and optionally reference files beside it.
//
//go:embed skills
var Skills embed.FS

// LLMs is the llms.txt overview served by `smobotctl skill show --llms`.
//
//go:embed llms.txt
var LLMs string
