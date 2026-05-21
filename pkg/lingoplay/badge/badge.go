// Package badge implements the LingoPlay achievement and badge system.
// Badges are awarded automatically when a player meets specific milestones,
// keeping motivation high without creating pressure.
package badge

import (
	"fmt"
	"strings"

	"github.com/bearer/bearer/pkg/lingoplay/models"
)

// Badge defines a single achievement that can be earned.
type Badge struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Emoji       string `json:"emoji"`
	// Check returns true if the user has met the conditions for this badge.
	Check func(user *models.User, event Event) bool `json:"-"`
}

// Event carries context about what just happened (used to evaluate badge conditions).
type Event struct {
	Type      EventType
	LessonID  string
	WordID    string
	WordCount int // total words learned so far
	Streak    int
	XP        int
}

// EventType classifies the action that triggered a badge check.
type EventType string

const (
	EventWordLearned    EventType = "word_learned"
	EventLessonComplete EventType = "lesson_complete"
	EventLogin          EventType = "login"
	EventMiniGame       EventType = "mini_game"
	EventStoryWritten   EventType = "story_written"
)

// AllBadges is the complete catalogue of earnable badges.
var AllBadges = []*Badge{
	{
		ID:          "first_step",
		Name:        "İlk Adım",
		Description: "Learn your very first word!",
		Emoji:       "👣",
		Check: func(u *models.User, e Event) bool {
			return e.Type == EventWordLearned && e.WordCount == 1
		},
	},
	{
		ID:          "color_master",
		Name:        "Renk Ustası",
		Description: "Learn 5 color words.",
		Emoji:       "🎨",
		Check: func(u *models.User, e Event) bool {
			if e.Type != EventWordLearned {
				return false
			}
			colorWords := map[string]bool{
				"w101": true, "w102": true, "w103": true, "w104": true, "w105": true,
			}
			count := 0
			for _, prog := range u.Progress {
				for _, wid := range prog.WordsLearned {
					if colorWords[wid] {
						count++
					}
				}
			}
			return count >= 5
		},
	},
	{
		ID:          "streak_hero",
		Name:        "Seri Kahramanı",
		Description: "Log in 7 days in a row!",
		Emoji:       "🔥",
		Check: func(u *models.User, e Event) bool {
			return e.Type == EventLogin && e.Streak >= 7
		},
	},
	{
		ID:          "story_writer",
		Name:        "Hikâye Yazarı",
		Description: "Write your own story!",
		Emoji:       "✍️",
		Check: func(u *models.User, e Event) bool {
			return e.Type == EventStoryWritten
		},
	},
	{
		ID:          "word_collector_10",
		Name:        "Kelime Avcısı",
		Description: "Learn 10 words.",
		Emoji:       "📚",
		Check: func(u *models.User, e Event) bool {
			return e.Type == EventWordLearned && e.WordCount >= 10
		},
	},
	{
		ID:          "word_collector_25",
		Name:        "Kelime Ustası",
		Description: "Learn 25 words.",
		Emoji:       "🏆",
		Check: func(u *models.User, e Event) bool {
			return e.Type == EventWordLearned && e.WordCount >= 25
		},
	},
	{
		ID:          "perfect_game",
		Name:        "Kusursuz Oyuncu",
		Description: "Complete a mini-game with no mistakes!",
		Emoji:       "💎",
		Check: func(u *models.User, e Event) bool {
			return e.Type == EventMiniGame && e.XP >= models.XPPerMiniGame
		},
	},
	{
		ID:          "adventurer",
		Name:        "Maceraperest",
		Description: "Reach 2000 XP.",
		Emoji:       "🗺️",
		Check: func(u *models.User, e Event) bool {
			return u.XP >= 2000
		},
	},
	{
		ID:          "animal_friend",
		Name:        "Hayvan Dostu",
		Description: "Learn all animal words in Level 1.",
		Emoji:       "🐾",
		Check: func(u *models.User, e Event) bool {
			animalWords := []string{"w106", "w107", "w108", "w109"}
			learned := collectAllLearnedWords(u)
			for _, aw := range animalWords {
				if !learned[aw] {
					return false
				}
			}
			return true
		},
	},
	{
		ID:          "early_bird",
		Name:        "Erken Kuş",
		Description: "Complete your first lesson!",
		Emoji:       "🌅",
		Check: func(u *models.User, e Event) bool {
			return e.Type == EventLessonComplete
		},
	},
}

// Evaluator checks which new badges a user has earned after an event.
type Evaluator struct {
	badges []*Badge
}

// NewEvaluator creates an Evaluator with the full badge catalogue.
func NewEvaluator() *Evaluator {
	return &Evaluator{badges: AllBadges}
}

// Evaluate checks all badges and returns any newly earned badge IDs.
// It also updates the user's badge list in-place.
func (ev *Evaluator) Evaluate(user *models.User, event Event) []string {
	var newBadges []string
	existing := make(map[string]bool, len(user.Badges))
	for _, b := range user.Badges {
		existing[b] = true
	}

	for _, badge := range ev.badges {
		if existing[badge.ID] {
			continue // already earned
		}
		if badge.Check(user, event) {
			user.Badges = append(user.Badges, badge.ID)
			newBadges = append(newBadges, badge.ID)
		}
	}
	return newBadges
}

// RenderNewBadges returns a formatted celebration string for newly earned badges.
func RenderNewBadges(badgeIDs []string) string {
	if len(badgeIDs) == 0 {
		return ""
	}
	lookup := make(map[string]*Badge, len(AllBadges))
	for _, b := range AllBadges {
		lookup[b.ID] = b
	}

	var sb strings.Builder
	sb.WriteString("\n🎖️  NEW BADGE(S) EARNED!\n")
	sb.WriteString(strings.Repeat("═", 40) + "\n")
	for _, id := range badgeIDs {
		if b, ok := lookup[id]; ok {
			sb.WriteString(fmt.Sprintf("  %s  %s\n     %s\n", b.Emoji, b.Name, b.Description))
		}
	}
	sb.WriteString(strings.Repeat("═", 40) + "\n")
	return sb.String()
}

// RenderAllBadges returns a formatted list of all badges with earned/unearned status.
func RenderAllBadges(user *models.User) string {
	earned := make(map[string]bool, len(user.Badges))
	for _, b := range user.Badges {
		earned[b] = true
	}

	var sb strings.Builder
	sb.WriteString("🎖️  Badge Collection\n")
	sb.WriteString(strings.Repeat("─", 50) + "\n")
	for _, b := range AllBadges {
		if earned[b.ID] {
			sb.WriteString(fmt.Sprintf("  ✅ %s %s\n     %s\n", b.Emoji, b.Name, b.Description))
		} else {
			sb.WriteString(fmt.Sprintf("  🔒 %s %s\n     %s\n", b.Emoji, b.Name, b.Description))
		}
	}
	sb.WriteString(strings.Repeat("─", 50) + "\n")
	sb.WriteString(fmt.Sprintf("  Earned: %d / %d\n", len(user.Badges), len(AllBadges)))
	return sb.String()
}

// ---- helpers ----

func collectAllLearnedWords(u *models.User) map[string]bool {
	result := make(map[string]bool)
	for _, prog := range u.Progress {
		for _, wid := range prog.WordsLearned {
			result[wid] = true
		}
	}
	return result
}
