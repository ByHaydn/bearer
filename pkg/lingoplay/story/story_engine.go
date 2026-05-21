// Package story renders LingoPlay lessons as interactive story sessions.
// Each session walks the player through 3–5 sentences, highlights vocabulary,
// and tracks which new words have been encountered.
package story

import (
	"fmt"
	"strings"

	"github.com/bearer/bearer/pkg/lingoplay/models"
)

// HighlightStyle controls how highlighted words are rendered in text output.
type HighlightStyle int

const (
	// HighlightStyleBracket wraps highlighted words in [brackets].
	HighlightStyleBracket HighlightStyle = iota
	// HighlightStyleUpper renders highlighted words in UPPERCASE.
	HighlightStyleUpper
	// HighlightStyleEmoji wraps highlighted words with a star emoji.
	HighlightStyleEmoji
)

// WordCard is the pop-up information shown when a player taps a highlighted word.
type WordCard struct {
	WordID  string `json:"wordId"`
	English string `json:"english"`
	Turkish string `json:"turkish"` // shown only if ShowTranslations is true
	Emoji   string `json:"emoji"`
	Color   string `json:"color"`
	AudioURL string `json:"audioUrl"`
}

// StorySession holds the runtime state of a player reading through a lesson story.
type StorySession struct {
	Lesson           *models.Lesson
	WordMap          map[string]*models.Word
	CurrentSentence  int
	EncounteredWords []string // word IDs seen so far in this session
	ShowTranslations bool
	Style            HighlightStyle
}

// NewSession creates a new StorySession for the given lesson.
func NewSession(lesson *models.Lesson, wordMap map[string]*models.Word, showTranslations bool) *StorySession {
	return &StorySession{
		Lesson:           lesson,
		WordMap:          wordMap,
		CurrentSentence:  0,
		EncounteredWords: []string{},
		ShowTranslations: showTranslations,
		Style:            HighlightStyleEmoji,
	}
}

// IsComplete returns true when all sentences have been presented.
func (s *StorySession) IsComplete() bool {
	return s.CurrentSentence >= len(s.Lesson.Story)
}

// CurrentSentenceText returns the rendered text of the current sentence,
// with highlighted words styled according to the session's HighlightStyle.
func (s *StorySession) CurrentSentenceText() string {
	if s.IsComplete() {
		return ""
	}
	sentence := s.Lesson.Story[s.CurrentSentence]
	return s.renderSentence(sentence)
}

// CurrentEmoji returns the emoji for the current sentence.
func (s *StorySession) CurrentEmoji() string {
	if s.IsComplete() {
		return ""
	}
	return s.Lesson.Story[s.CurrentSentence].Emoji
}

// Advance moves to the next sentence and records any newly encountered words.
// Returns the word cards for words highlighted in the sentence just completed.
func (s *StorySession) Advance() []*WordCard {
	if s.IsComplete() {
		return nil
	}

	sentence := s.Lesson.Story[s.CurrentSentence]
	var cards []*WordCard

	for _, wid := range sentence.HighlightWords {
		if !s.alreadyEncountered(wid) {
			s.EncounteredWords = append(s.EncounteredWords, wid)
		}
		if w, ok := s.WordMap[wid]; ok {
			card := &WordCard{
				WordID:  w.ID,
				English: w.English,
				Emoji:   w.Emoji,
				Color:   w.Color,
				AudioURL: w.AudioURL,
			}
			if s.ShowTranslations {
				card.Turkish = w.Turkish
			}
			cards = append(cards, card)
		}
	}

	s.CurrentSentence++
	return cards
}

// WordCardFor returns the WordCard for a specific word ID (e.g. when tapped).
func (s *StorySession) WordCardFor(wordID string) (*WordCard, bool) {
	w, ok := s.WordMap[wordID]
	if !ok {
		return nil, false
	}
	card := &WordCard{
		WordID:  w.ID,
		English: w.English,
		Emoji:   w.Emoji,
		Color:   w.Color,
		AudioURL: w.AudioURL,
	}
	if s.ShowTranslations {
		card.Turkish = w.Turkish
	}
	return card, true
}

// RenderFull returns the complete story as a formatted multi-line string,
// suitable for CLI display or accessibility read-aloud.
func (s *StorySession) RenderFull() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📖  %s\n", s.Lesson.Title))
	sb.WriteString(strings.Repeat("─", 50) + "\n")

	for i, sentence := range s.Lesson.Story {
		rendered := s.renderSentence(sentence)
		sb.WriteString(fmt.Sprintf("  %d. %s %s\n", i+1, rendered, sentence.Emoji))
	}

	sb.WriteString(strings.Repeat("─", 50) + "\n")
	sb.WriteString(fmt.Sprintf("🆕 New words: %s\n", s.newWordSummary()))
	return sb.String()
}

// ---- internal helpers ----

func (s *StorySession) renderSentence(sentence models.Sentence) string {
	text := sentence.Text
	for _, wid := range sentence.HighlightWords {
		w, ok := s.WordMap[wid]
		if !ok {
			continue
		}
		var replacement string
		switch s.Style {
		case HighlightStyleBracket:
			replacement = fmt.Sprintf("[%s]", w.English)
		case HighlightStyleUpper:
			replacement = strings.ToUpper(w.English)
		case HighlightStyleEmoji:
			replacement = fmt.Sprintf("✨%s✨", w.English)
		}
		text = strings.ReplaceAll(text, w.English, replacement)
	}
	return text
}

func (s *StorySession) newWordSummary() string {
	var parts []string
	for _, wid := range s.Lesson.NewWordIDs {
		if w, ok := s.WordMap[wid]; ok {
			if s.ShowTranslations {
				parts = append(parts, fmt.Sprintf("%s %s (%s)", w.Emoji, w.English, w.Turkish))
			} else {
				parts = append(parts, fmt.Sprintf("%s %s", w.Emoji, w.English))
			}
		}
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

func (s *StorySession) alreadyEncountered(wordID string) bool {
	for _, id := range s.EncounteredWords {
		if id == wordID {
			return true
		}
	}
	return false
}
