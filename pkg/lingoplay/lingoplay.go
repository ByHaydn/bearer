// Package lingoplay is the top-level package for the LingoPlay English
// learning system. It wires together the models, game engine, story renderer,
// mini-game logic, and badge evaluator into a cohesive application.
//
// Architecture overview:
//
//	┌─────────────────────────────────────────────────────────┐
//	│                      LingoPlay                          │
//	│                                                         │
//	│  ┌──────────┐  ┌──────────┐  ┌──────────┐             │
//	│  │  models  │  │  engine  │  │  story   │             │
//	│  │  User    │  │  XP/lvl  │  │  Session │             │
//	│  │  Word    │  │  Hearts  │  │  Render  │             │
//	│  │  Lesson  │  │  Streak  │  │  Cards   │             │
//	│  └──────────┘  └──────────┘  └──────────┘             │
//	│                                                         │
//	│  ┌──────────┐  ┌──────────┐  ┌──────────┐             │
//	│  │ minigame │  │  badge   │  │   cli    │             │
//	│  │ Matching │  │ Evaluate │  │ Commands │             │
//	│  │ Balloon  │  │ Render   │  │ play     │             │
//	│  │ Quiz     │  │ Catalogue│  │ story    │             │
//	│  └──────────┘  └──────────┘  └──────────┘             │
//	└─────────────────────────────────────────────────────────┘
//
// Design principles (from the LingoPlay spec):
//   - Gamification: XP, badges, levels, story map, streaks
//   - Short contextual stories: 3–5 sentences, 1–3 new words each
//   - Visual-first UI: large fonts, coloured highlights, animations
//   - Silent mode: reading without audio is fully supported
//   - Parental controls: time limits, progress reports, content filters
//   - No pressure: failure messages are encouraging, not punishing
package lingoplay

import (
	"github.com/bearer/bearer/pkg/lingoplay/cli"
	"github.com/spf13/cobra"
)

// Version is the current LingoPlay package version.
const Version = "0.1.0"

// NewCLI returns the root cobra command for the LingoPlay CLI.
// Register it with your application's root command to expose
// the lingoplay subcommand group.
//
// Example:
//
//	rootCmd.AddCommand(lingoplay.NewCLI())
func NewCLI() *cobra.Command {
	return cli.NewLingoPlayCommand()
}
