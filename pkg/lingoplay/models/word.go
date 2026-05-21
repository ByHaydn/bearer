package models

// WordCategory groups vocabulary by theme, matching the level structure.
type WordCategory string

const (
	WordCategoryBasic     WordCategory = "basic"      // Level 0 – single words, objects
	WordCategoryAnimals   WordCategory = "animals"    // Level 1 – animals & colors
	WordCategoryActions   WordCategory = "actions"    // Level 2 – verbs & movement
	WordCategoryDailyLife WordCategory = "daily_life" // Level 3 – family, home, school
	WordCategoryWorld     WordCategory = "world"      // Level 4 – geography, culture
	WordCategoryCreative  WordCategory = "creative"   // Level 5+ – storytelling
)

// Word represents a single vocabulary entry in LingoPlay.
type Word struct {
	ID           string       `json:"id"`
	English      string       `json:"english"`       // the English word
	Turkish      string       `json:"turkish"`       // Turkish translation (optional display)
	Category     WordCategory `json:"category"`
	Level        int          `json:"level"`         // content level this word belongs to
	ImageURL     string       `json:"imageUrl"`      // illustration asset path
	AudioURL     string       `json:"audioUrl"`      // TTS or recorded pronunciation
	ExampleSentence string   `json:"exampleSentence"` // short contextual sentence
	Color        string       `json:"color"`         // highlight color hex for UI
	Emoji        string       `json:"emoji"`         // emoji representation for quick visual
}

// WordSet is a named collection of words used in a lesson or mini-game.
type WordSet struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Words []*Word `json:"words"`
}

// DefaultWordSets returns the built-in vocabulary sets for each level.
// In production these would be loaded from a database or content file.
func DefaultWordSets() []*WordSet {
	return []*WordSet{
		{
			ID:   "level0-basics",
			Name: "Hello! – Basic Objects",
			Words: []*Word{
				{ID: "w001", English: "cat", Turkish: "kedi", Category: WordCategoryBasic, Level: 0, Emoji: "🐱", Color: "#8338EC"},
				{ID: "w002", English: "ball", Turkish: "top", Category: WordCategoryBasic, Level: 0, Emoji: "🏐", Color: "#00B4D8"},
				{ID: "w003", English: "apple", Turkish: "elma", Category: WordCategoryBasic, Level: 0, Emoji: "🍎", Color: "#FF6B6B"},
				{ID: "w004", English: "tree", Turkish: "ağaç", Category: WordCategoryBasic, Level: 0, Emoji: "🌳", Color: "#06D6A0"},
				{ID: "w005", English: "sun", Turkish: "güneş", Category: WordCategoryBasic, Level: 0, Emoji: "☀️", Color: "#FFD166"},
			},
		},
		{
			ID:   "level1-animals-colors",
			Name: "Animals & Colors",
			Words: []*Word{
				{ID: "w101", English: "red", Turkish: "kırmızı", Category: WordCategoryAnimals, Level: 1, Emoji: "🔴", Color: "#FF0000"},
				{ID: "w102", English: "blue", Turkish: "mavi", Category: WordCategoryAnimals, Level: 1, Emoji: "🔵", Color: "#0000FF"},
				{ID: "w103", English: "yellow", Turkish: "sarı", Category: WordCategoryAnimals, Level: 1, Emoji: "🟡", Color: "#FFD166"},
				{ID: "w104", English: "green", Turkish: "yeşil", Category: WordCategoryAnimals, Level: 1, Emoji: "🟢", Color: "#06D6A0"},
				{ID: "w105", English: "purple", Turkish: "mor", Category: WordCategoryAnimals, Level: 1, Emoji: "🟣", Color: "#8338EC"},
				{ID: "w106", English: "dog", Turkish: "köpek", Category: WordCategoryAnimals, Level: 1, Emoji: "🐶", Color: "#FF9F1C"},
				{ID: "w107", English: "bird", Turkish: "kuş", Category: WordCategoryAnimals, Level: 1, Emoji: "🐦", Color: "#00B4D8"},
				{ID: "w108", English: "frog", Turkish: "kurbağa", Category: WordCategoryAnimals, Level: 1, Emoji: "🐸", Color: "#06D6A0"},
				{ID: "w109", English: "butterfly", Turkish: "kelebek", Category: WordCategoryAnimals, Level: 1, Emoji: "🦋", Color: "#8338EC"},
			},
		},
		{
			ID:   "level2-actions",
			Name: "Actions & Movement",
			Words: []*Word{
				{ID: "w201", English: "run", Turkish: "koşmak", Category: WordCategoryActions, Level: 2, Emoji: "🏃", Color: "#FF6B6B"},
				{ID: "w202", English: "jump", Turkish: "zıplamak", Category: WordCategoryActions, Level: 2, Emoji: "🦘", Color: "#FFD166"},
				{ID: "w203", English: "eat", Turkish: "yemek", Category: WordCategoryActions, Level: 2, Emoji: "🍽️", Color: "#FF9F1C"},
				{ID: "w204", English: "sleep", Turkish: "uyumak", Category: WordCategoryActions, Level: 2, Emoji: "😴", Color: "#8338EC"},
				{ID: "w205", English: "play", Turkish: "oynamak", Category: WordCategoryActions, Level: 2, Emoji: "🎮", Color: "#00B4D8"},
				{ID: "w206", English: "swim", Turkish: "yüzmek", Category: WordCategoryActions, Level: 2, Emoji: "🏊", Color: "#0077B6"},
				{ID: "w207", English: "fly", Turkish: "uçmak", Category: WordCategoryActions, Level: 2, Emoji: "✈️", Color: "#48CAE4"},
			},
		},
		{
			ID:   "level3-daily-life",
			Name: "Daily Life",
			Words: []*Word{
				{ID: "w301", English: "family", Turkish: "aile", Category: WordCategoryDailyLife, Level: 3, Emoji: "👨‍👩‍👧‍👦", Color: "#FF9F1C"},
				{ID: "w302", English: "house", Turkish: "ev", Category: WordCategoryDailyLife, Level: 3, Emoji: "🏠", Color: "#FFD166"},
				{ID: "w303", English: "school", Turkish: "okul", Category: WordCategoryDailyLife, Level: 3, Emoji: "🏫", Color: "#00B4D8"},
				{ID: "w304", English: "book", Turkish: "kitap", Category: WordCategoryDailyLife, Level: 3, Emoji: "📚", Color: "#8338EC"},
				{ID: "w305", English: "friend", Turkish: "arkadaş", Category: WordCategoryDailyLife, Level: 3, Emoji: "🤝", Color: "#06D6A0"},
			},
		},
	}
}
