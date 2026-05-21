package models

import "time"

// MiniGameType identifies which mini-game follows a story lesson.
type MiniGameType string

const (
	MiniGameMatching  MiniGameType = "matching"   // word ↔ image matching
	MiniGameBalloon   MiniGameType = "balloon"    // balloon pop with correct word
	MiniGameDragDrop  MiniGameType = "drag_drop"  // drag word to correct slot
	MiniGameQuiz      MiniGameType = "quiz"       // multiple-choice quiz
	MiniGamePuzzle    MiniGameType = "puzzle"     // word-order puzzle
	MiniGameRunGame   MiniGameType = "run_game"   // runner game controlled by answers
)

// Sentence is a single line in a story, with optional highlighted vocabulary.
type Sentence struct {
	Text           string   `json:"text"`           // full sentence text
	HighlightWords []string `json:"highlightWords"` // word IDs to highlight
	Emoji          string   `json:"emoji"`          // decorative emoji for the sentence
}

// Lesson represents a single learning unit: a short story + mini-game.
type Lesson struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Level       int          `json:"level"`       // content level (0–5+)
	Theme       string       `json:"theme"`       // e.g. "animals", "colors", "home"
	Story       []Sentence   `json:"story"`       // 3–5 sentences
	NewWordIDs  []string     `json:"newWordIds"`  // words introduced in this lesson
	ReviewWordIDs []string   `json:"reviewWordIds"` // previously learned words revisited
	MiniGame    MiniGameType `json:"miniGame"`
	RewardXP    int          `json:"rewardXP"`
	MapPosition MapPosition  `json:"mapPosition"` // position on the adventure map
	UnlocksAt   int          `json:"unlocksAt"`   // minimum XP required to unlock
	CreatedAt   time.Time    `json:"createdAt"`
}

// MapPosition describes where a lesson node appears on the adventure map UI.
type MapPosition struct {
	Island int `json:"island"` // which island/region on the map
	Node   int `json:"node"`   // position within the island
}

// DefaultLessons returns the built-in lesson catalogue.
func DefaultLessons() []*Lesson {
	return []*Lesson{
		{
			ID:    "lesson-0-1",
			Title: "The Little Cat and the Ball",
			Level: 0,
			Theme: "animals",
			Story: []Sentence{
				{Text: "The cat is small.", HighlightWords: []string{"w001"}, Emoji: "🐱"},
				{Text: "It sees a ball.", HighlightWords: []string{"w002"}, Emoji: "🏐"},
				{Text: "The cat runs to the ball.", HighlightWords: []string{"w001", "w002"}, Emoji: "🏃‍♂️"},
				{Text: "The ball is blue.", HighlightWords: []string{"w002"}, Emoji: "🎈"},
				{Text: "The cat plays happily.", HighlightWords: []string{"w001"}, Emoji: "😸"},
			},
			NewWordIDs:    []string{"w001", "w002"},
			ReviewWordIDs: []string{},
			MiniGame:      MiniGameMatching,
			RewardXP:      25,
			MapPosition:   MapPosition{Island: 1, Node: 1},
			UnlocksAt:     0,
		},
		{
			ID:    "lesson-0-2",
			Title: "The Red Apple",
			Level: 0,
			Theme: "food",
			Story: []Sentence{
				{Text: "I see an apple.", HighlightWords: []string{"w003"}, Emoji: "🍎"},
				{Text: "The apple is red.", HighlightWords: []string{"w003"}, Emoji: "❤️"},
				{Text: "I eat the apple.", HighlightWords: []string{"w003"}, Emoji: "😋"},
				{Text: "It is sweet!", HighlightWords: []string{}, Emoji: "🍬"},
			},
			NewWordIDs:    []string{"w003"},
			ReviewWordIDs: []string{"w001"},
			MiniGame:      MiniGameDragDrop,
			RewardXP:      25,
			MapPosition:   MapPosition{Island: 1, Node: 2},
			UnlocksAt:     0,
		},
		{
			ID:    "lesson-1-1",
			Title: "The Red Dog",
			Level: 1,
			Theme: "animals-colors",
			Story: []Sentence{
				{Text: "There is a dog.", HighlightWords: []string{"w106"}, Emoji: "🐶"},
				{Text: "The dog is red.", HighlightWords: []string{"w101", "w106"}, Emoji: "🔴"},
				{Text: "The red dog finds a ball.", HighlightWords: []string{"w101", "w106", "w002"}, Emoji: "🏐"},
				{Text: "The dog is happy!", HighlightWords: []string{"w106"}, Emoji: "😄"},
			},
			NewWordIDs:    []string{"w101", "w106"},
			ReviewWordIDs: []string{"w002"},
			MiniGame:      MiniGameBalloon,
			RewardXP:      25,
			MapPosition:   MapPosition{Island: 2, Node: 1},
			UnlocksAt:     200,
		},
		{
			ID:    "lesson-1-2",
			Title: "Blue Bird",
			Level: 1,
			Theme: "animals-colors",
			Story: []Sentence{
				{Text: "A bird is in the sky.", HighlightWords: []string{"w107"}, Emoji: "🐦"},
				{Text: "The bird is blue.", HighlightWords: []string{"w102", "w107"}, Emoji: "🔵"},
				{Text: "It flies high.", HighlightWords: []string{"w107"}, Emoji: "☁️"},
				{Text: "The blue bird sings.", HighlightWords: []string{"w102", "w107"}, Emoji: "🎵"},
			},
			NewWordIDs:    []string{"w102", "w107"},
			ReviewWordIDs: []string{"w101"},
			MiniGame:      MiniGameQuiz,
			RewardXP:      25,
			MapPosition:   MapPosition{Island: 2, Node: 2},
			UnlocksAt:     200,
		},
		{
			ID:    "lesson-1-3",
			Title: "Yellow Sun",
			Level: 1,
			Theme: "nature-colors",
			Story: []Sentence{
				{Text: "The sun is big.", HighlightWords: []string{"w005"}, Emoji: "☀️"},
				{Text: "The sun is yellow.", HighlightWords: []string{"w103", "w005"}, Emoji: "🟡"},
				{Text: "It warms the world.", HighlightWords: []string{}, Emoji: "🌍"},
				{Text: "I love the yellow sun!", HighlightWords: []string{"w103", "w005"}, Emoji: "😍"},
			},
			NewWordIDs:    []string{"w103"},
			ReviewWordIDs: []string{"w005"},
			MiniGame:      MiniGameMatching,
			RewardXP:      25,
			MapPosition:   MapPosition{Island: 2, Node: 3},
			UnlocksAt:     200,
		},
		{
			ID:    "lesson-2-1",
			Title: "Run and Jump!",
			Level: 2,
			Theme: "actions",
			Story: []Sentence{
				{Text: "The cat can run.", HighlightWords: []string{"w201", "w001"}, Emoji: "🏃"},
				{Text: "The dog can jump.", HighlightWords: []string{"w202", "w106"}, Emoji: "🦘"},
				{Text: "They run and jump together.", HighlightWords: []string{"w201", "w202"}, Emoji: "🎉"},
				{Text: "It is so fun!", HighlightWords: []string{}, Emoji: "😄"},
			},
			NewWordIDs:    []string{"w201", "w202"},
			ReviewWordIDs: []string{"w001", "w106"},
			MiniGame:      MiniGameRunGame,
			RewardXP:      30,
			MapPosition:   MapPosition{Island: 3, Node: 1},
			UnlocksAt:     500,
		},
	}
}
