// Package models defines the core data structures for LingoPlay,
// a fun, pressure-free, mobile-first English learning application.
package models

import "time"

// PlayerLevel represents the named progression tiers a user can reach.
type PlayerLevel string

const (
	PlayerLevelBeginner    PlayerLevel = "Başlangıç"    // 0–499 XP
	PlayerLevelNovice      PlayerLevel = "Çaylak"       // 500–999 XP
	PlayerLevelTraveler    PlayerLevel = "Gezgin"       // 1000–1999 XP
	PlayerLevelAdventurer  PlayerLevel = "Maceraperest" // 2000–3999 XP
	PlayerLevelMaster      PlayerLevel = "Usta"         // 4000+ XP
)

// XPPerWord is the experience points awarded for learning a new word.
const XPPerWord = 10

// XPPerMiniGame is the experience points awarded for completing a mini-game.
const XPPerMiniGame = 25

// XPPerLevel is the XP threshold for advancing to the next player level.
const XPPerLevel = 500

// MaxHearts is the maximum number of hearts (lives) a player can hold.
const MaxHearts = 3

// StreakBonusXP is the bonus XP awarded for a 7-day login streak.
const StreakBonusXP = 2

// User represents a LingoPlay player profile stored in the system.
type User struct {
	UID         string            `json:"uid"`
	DisplayName string            `json:"displayName"`
	Avatar      string            `json:"avatar"`
	Level       int               `json:"level"`       // lesson/content level (0–5+)
	XP          int               `json:"xp"`          // total experience points
	Hearts      int               `json:"hearts"`      // current lives (0–3)
	Streak      int               `json:"streak"`      // consecutive login days
	LastLoginAt time.Time         `json:"lastLoginAt"`
	Badges      []string          `json:"badges"`      // badge IDs earned
	Progress    map[string]LessonProgress `json:"progress"` // lessonId → progress
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
	ParentalPin string            `json:"parentalPin,omitempty"` // hashed PIN for parental controls
	Settings    UserSettings      `json:"settings"`
}

// UserSettings holds per-user preferences and parental control options.
type UserSettings struct {
	SoundEnabled       bool   `json:"soundEnabled"`
	DarkMode           bool   `json:"darkMode"`
	ShowTranslations   bool   `json:"showTranslations"`   // show Turkish meanings
	ScreenTimeLimitMin int    `json:"screenTimeLimitMin"` // 0 = unlimited
	ContentFilter      string `json:"contentFilter"`      // "all", "kids"
	FontSize           string `json:"fontSize"`           // "normal", "large", "xlarge"
	Language           string `json:"language"`           // UI language, e.g. "tr", "en"
}

// LessonProgress tracks a user's completion state for a single lesson.
type LessonProgress struct {
	Completed    bool     `json:"completed"`
	WordsLearned []string `json:"wordsLearned"` // word IDs mastered in this lesson
	Stars        int      `json:"stars"`        // 1–3 stars based on performance
	LastPlayedAt time.Time `json:"lastPlayedAt"`
}

// PlayerLevelFromXP returns the named player level for a given XP total.
func PlayerLevelFromXP(xp int) PlayerLevel {
	switch {
	case xp >= 4000:
		return PlayerLevelMaster
	case xp >= 2000:
		return PlayerLevelAdventurer
	case xp >= 1000:
		return PlayerLevelTraveler
	case xp >= 500:
		return PlayerLevelNovice
	default:
		return PlayerLevelBeginner
	}
}

// ContentLevelFromXP returns the numeric content level (0–5+) for a given XP.
// Each content level unlocks new story themes and vocabulary sets.
func ContentLevelFromXP(xp int) int {
	switch {
	case xp >= 4000:
		return 5
	case xp >= 2000:
		return 4
	case xp >= 1000:
		return 3
	case xp >= 500:
		return 2
	case xp >= 200:
		return 1
	default:
		return 0
	}
}
