// Package cli provides the LingoPlay command-line interface commands.
// These commands allow players to interact with the learning system
// directly from the terminal – useful for development, testing, and
// accessibility scenarios where a full mobile UI is not available.
package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/bearer/bearer/pkg/lingoplay/badge"
	"github.com/bearer/bearer/pkg/lingoplay/engine"
	"github.com/bearer/bearer/pkg/lingoplay/minigame"
	"github.com/bearer/bearer/pkg/lingoplay/models"
	"github.com/bearer/bearer/pkg/lingoplay/story"
	"github.com/spf13/cobra"
)

// NewLingoPlayCommand returns the root cobra command for LingoPlay.
func NewLingoPlayCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lingoplay",
		Short: "LingoPlay – Fun, pressure-free English learning",
		Long: `
🌟 LingoPlay – Oyna, Oku, Öğren!
   "Play, Read, Learn – No pressure, just fun!"

   A gamified English vocabulary learning system with:
   • Short contextual stories (3–5 sentences)
   • Interactive mini-games (matching, quiz, balloon pop…)
   • XP, streaks, hearts, and badges
   • Parental controls and progress tracking
`,
	}

	cmd.AddCommand(
		newPlayCommand(),
		newProgressCommand(),
		newStoryCommand(),
		newBadgesCommand(),
		newMapCommand(),
	)

	return cmd
}

// ---- play command ----

func newPlayCommand() *cobra.Command {
	var lessonID string
	var showTranslations bool

	cmd := &cobra.Command{
		Use:   "play",
		Short: "Play a lesson (story + mini-game)",
		Long:  "Read a story lesson and complete the mini-game to earn XP and badges.",
		Example: `  lingoplay play --lesson lesson-0-1
  lingoplay play --lesson lesson-1-1 --translations`,
		RunE: func(cmd *cobra.Command, args []string) error {
			user := demoUser()
			wordSets := models.DefaultWordSets()
			lessons := models.DefaultLessons()

			ge := engine.New(user, wordSets, lessons)
			ge.RecordLogin()

			// Find the requested lesson.
			var targetLesson *models.Lesson
			for _, l := range lessons {
				if l.ID == lessonID {
					targetLesson = l
					break
				}
			}
			if targetLesson == nil {
				return fmt.Errorf("lesson %q not found – run 'lingoplay map' to see available lessons", lessonID)
			}

			// Build word map.
			wordMap := buildWordMap(wordSets)

			// ── Story phase ──
			fmt.Println(banner())
			session := story.NewSession(targetLesson, wordMap, showTranslations)
			fmt.Println(session.RenderFull())

			fmt.Println("\nPress ENTER to start the mini-game...")
			waitForEnter()

			// ── Mini-game phase ──
			distractors := collectDistractors(wordMap, targetLesson.NewWordIDs)
			gameSession := minigame.NewSession(targetLesson, wordMap, distractors)
			evaluator := badge.NewEvaluator()

			reader := bufio.NewReader(os.Stdin)
			for !gameSession.IsComplete() {
				fmt.Print(gameSession.RenderQuestion())

				q := gameSession.CurrentQuestion()
				var prompt string
				if len(q.Options) > 0 {
					prompt = "Your answer (A/B/C/D): "
				} else {
					prompt = "Your answer: "
				}
				fmt.Print(prompt)

				input, _ := reader.ReadString('\n')
				input = strings.TrimSpace(input)

				// Map letter choice to option value.
				answer := resolveAnswer(input, q.Options)

				result := gameSession.Answer(answer)
				fmt.Println("\n" + result.Feedback)
				if !result.Correct {
					fmt.Printf("   ✏️  Correct answer: %s\n", result.CorrectAnswer)
					if err := ge.LoseHeart(); err != nil {
						fmt.Println("   💔 " + err.Error())
					}
				}
				fmt.Println()
			}

			// ── Award XP ──
			_, leveledUp, _, _ := ge.AwardMiniGameXP(lessonID, gameSession.Stars())
			fmt.Println(gameSession.Summary())

			if leveledUp {
				fmt.Println("🎊 LEVEL UP! You've unlocked new lessons!")
			}

			// ── Badge check ──
			wordCount := countLearnedWords(user)
			newBadges := evaluator.Evaluate(user, badge.Event{
				Type:      badge.EventLessonComplete,
				LessonID:  lessonID,
				WordCount: wordCount,
				Streak:    user.Streak,
				XP:        user.XP,
			})
			if len(newBadges) > 0 {
				fmt.Println(badge.RenderNewBadges(newBadges))
			}

			fmt.Println(ge.PlayerSummary())
			return nil
		},
	}

	cmd.Flags().StringVarP(&lessonID, "lesson", "l", "lesson-0-1", "Lesson ID to play")
	cmd.Flags().BoolVarP(&showTranslations, "translations", "t", true, "Show Turkish translations")
	return cmd
}

// ---- progress command ----

func newProgressCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "progress",
		Short: "Show your learning progress",
		RunE: func(cmd *cobra.Command, args []string) error {
			user := demoUser()
			wordSets := models.DefaultWordSets()
			lessons := models.DefaultLessons()
			ge := engine.New(user, wordSets, lessons)

			fmt.Println(banner())
			fmt.Println(ge.PlayerSummary())

			fmt.Println("\n📋 Lesson Progress:")
			fmt.Println(strings.Repeat("─", 50))
			for _, l := range lessons {
				status := ge.LessonStatus(l.ID)
				locked := ""
				if user.XP < l.UnlocksAt {
					locked = fmt.Sprintf(" 🔒 (requires %d XP)", l.UnlocksAt)
				}
				fmt.Printf("  %-30s %s%s\n", l.Title, status, locked)
			}
			fmt.Println(strings.Repeat("─", 50))
			return nil
		},
	}
}

// ---- story command ----

func newStoryCommand() *cobra.Command {
	var lessonID string
	var showTranslations bool

	cmd := &cobra.Command{
		Use:   "story",
		Short: "Read a lesson story (no mini-game)",
		Example: `  lingoplay story --lesson lesson-1-1
  lingoplay story --lesson lesson-0-1 --translations=false`,
		RunE: func(cmd *cobra.Command, args []string) error {
			wordSets := models.DefaultWordSets()
			lessons := models.DefaultLessons()
			wordMap := buildWordMap(wordSets)

			var targetLesson *models.Lesson
			for _, l := range lessons {
				if l.ID == lessonID {
					targetLesson = l
					break
				}
			}
			if targetLesson == nil {
				return fmt.Errorf("lesson %q not found", lessonID)
			}

			fmt.Println(banner())
			session := story.NewSession(targetLesson, wordMap, showTranslations)
			fmt.Println(session.RenderFull())

			// Show word cards for all new words.
			fmt.Println("\n📖 Vocabulary Cards:")
			fmt.Println(strings.Repeat("─", 40))
			for _, wid := range targetLesson.NewWordIDs {
				if card, ok := session.WordCardFor(wid); ok {
					if showTranslations {
						fmt.Printf("  %s  %-15s → %s\n", card.Emoji, card.English, card.Turkish)
					} else {
						fmt.Printf("  %s  %s\n", card.Emoji, card.English)
					}
				}
			}
			fmt.Println(strings.Repeat("─", 40))
			return nil
		},
	}

	cmd.Flags().StringVarP(&lessonID, "lesson", "l", "lesson-0-1", "Lesson ID to read")
	cmd.Flags().BoolVarP(&showTranslations, "translations", "t", true, "Show Turkish translations")
	return cmd
}

// ---- badges command ----

func newBadgesCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "badges",
		Short: "View your badge collection",
		RunE: func(cmd *cobra.Command, args []string) error {
			user := demoUser()
			fmt.Println(banner())
			fmt.Println(badge.RenderAllBadges(user))
			return nil
		},
	}
}

// ---- map command ----

func newMapCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "map",
		Short: "Show the adventure map with all lessons",
		RunE: func(cmd *cobra.Command, args []string) error {
			user := demoUser()
			lessons := models.DefaultLessons()

			fmt.Println(banner())
			fmt.Println("🗺️  Adventure Map")
			fmt.Println(strings.Repeat("═", 60))

			currentIsland := -1
			for _, l := range lessons {
				if l.MapPosition.Island != currentIsland {
					currentIsland = l.MapPosition.Island
					islandName := islandName(currentIsland)
					fmt.Printf("\n  🏝️  Island %d – %s\n", currentIsland, islandName)
					fmt.Println("  " + strings.Repeat("─", 55))
				}

				status := "🔒 Locked"
				if user.XP >= l.UnlocksAt {
					if prog, ok := user.Progress[l.ID]; ok && prog.Completed {
						status = fmt.Sprintf("✅ Done (%s)", strings.Repeat("⭐", prog.Stars))
					} else {
						status = "▶️  Available"
					}
				}

				fmt.Printf("    Node %d: %-35s %s\n", l.MapPosition.Node, l.Title, status)
				fmt.Printf("           Level %d | %d XP reward | %s\n",
					l.Level, l.RewardXP, l.MiniGame)
			}

			fmt.Println("\n" + strings.Repeat("═", 60))
			fmt.Printf("  Your XP: %d | Run 'lingoplay play --lesson <id>' to start!\n", user.XP)
			return nil
		},
	}
}

// ---- helpers ----

func banner() string {
	return `
╔══════════════════════════════════════════════════╗
║  🌟 LingoPlay – Oyna, Oku, Öğren!               ║
║     "Play, Read, Learn – No pressure, just fun!" ║
╚══════════════════════════════════════════════════╝`
}

func islandName(island int) string {
	names := map[int]string{
		1: "Hello Island 👋",
		2: "Color & Animal Cove 🎨🐾",
		3: "Action Valley 🏃",
		4: "Daily Life Town 🏠",
		5: "World Explorer 🌍",
	}
	if n, ok := names[island]; ok {
		return n
	}
	return fmt.Sprintf("Island %d", island)
}

// demoUser returns a sample user for CLI demonstration purposes.
// In production this would be loaded from persistent storage.
func demoUser() *models.User {
	return &models.User{
		UID:         "demo-user-001",
		DisplayName: "LingoPlayer",
		Avatar:      "🦊",
		Level:       0,
		XP:          0,
		Hearts:      models.MaxHearts,
		Streak:      1,
		LastLoginAt: time.Now().Add(-25 * time.Hour),
		Badges:      []string{},
		Progress:    make(map[string]models.LessonProgress),
		CreatedAt:   time.Now().Add(-7 * 24 * time.Hour),
		UpdatedAt:   time.Now(),
		Settings: models.UserSettings{
			SoundEnabled:     true,
			DarkMode:         false,
			ShowTranslations: true,
			ContentFilter:    "kids",
			FontSize:         "large",
			Language:         "tr",
		},
	}
}

func buildWordMap(wordSets []*models.WordSet) map[string]*models.Word {
	wm := make(map[string]*models.Word)
	for _, ws := range wordSets {
		for _, w := range ws.Words {
			wm[w.ID] = w
		}
	}
	return wm
}

func collectDistractors(wordMap map[string]*models.Word, excludeIDs []string) []*models.Word {
	exclude := make(map[string]bool, len(excludeIDs))
	for _, id := range excludeIDs {
		exclude[id] = true
	}
	var distractors []*models.Word
	for id, w := range wordMap {
		if !exclude[id] {
			distractors = append(distractors, w)
		}
	}
	return distractors
}

func countLearnedWords(user *models.User) int {
	seen := make(map[string]bool)
	for _, prog := range user.Progress {
		for _, wid := range prog.WordsLearned {
			seen[wid] = true
		}
	}
	return len(seen)
}

func resolveAnswer(input string, options []string) string {
	if len(options) == 0 {
		return input
	}
	// Map A→options[0], B→options[1], etc.
	upper := strings.ToUpper(strings.TrimSpace(input))
	if len(upper) == 1 && upper[0] >= 'A' && int(upper[0]-'A') < len(options) {
		return options[upper[0]-'A']
	}
	// Accept direct text answer too.
	return input
}

func waitForEnter() {
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n') //nolint:errcheck
}
