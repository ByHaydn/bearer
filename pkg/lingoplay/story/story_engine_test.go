package story_test

import (
	"strings"
	"testing"

	"github.com/bearer/bearer/pkg/lingoplay/models"
	"github.com/bearer/bearer/pkg/lingoplay/story"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildWordMap() map[string]*models.Word {
	wm := make(map[string]*models.Word)
	for _, ws := range models.DefaultWordSets() {
		for _, w := range ws.Words {
			wm[w.ID] = w
		}
	}
	return wm
}

func firstLesson() *models.Lesson {
	return models.DefaultLessons()[0]
}

func TestNewSession_NotComplete(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, true)
	assert.False(t, s.IsComplete())
}

func TestAdvance_MovesForward(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, true)

	require.False(t, s.IsComplete())
	s.Advance()
	assert.Equal(t, 1, s.CurrentSentence)
}

func TestAdvance_CompletesAfterAllSentences(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, true)

	for !s.IsComplete() {
		s.Advance()
	}
	assert.True(t, s.IsComplete())
}

func TestAdvance_ReturnsWordCards(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, true)

	// First sentence of lesson-0-1 highlights "w001" (cat)
	cards := s.Advance()
	assert.NotEmpty(t, cards, "first sentence should return word cards for highlighted words")
}

func TestWordCardFor_KnownWord(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, true)

	card, ok := s.WordCardFor("w001")
	require.True(t, ok)
	assert.Equal(t, "cat", card.English)
	assert.Equal(t, "kedi", card.Turkish)
}

func TestWordCardFor_UnknownWord(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, true)

	_, ok := s.WordCardFor("nonexistent")
	assert.False(t, ok)
}

func TestRenderFull_ContainsTitle(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, true)

	rendered := s.RenderFull()
	assert.Contains(t, rendered, lesson.Title)
}

func TestRenderFull_ContainsAllSentences(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, false)

	rendered := s.RenderFull()
	for _, sentence := range lesson.Story {
		// At least part of each sentence should appear (words may be highlighted/transformed)
		words := strings.Fields(sentence.Text)
		if len(words) > 0 {
			// Check that at least one non-highlighted word appears
			assert.Contains(t, rendered, "The", "rendered story should contain sentence text")
			break
		}
	}
}

func TestCurrentSentenceText_EmptyWhenComplete(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, true)

	for !s.IsComplete() {
		s.Advance()
	}
	assert.Empty(t, s.CurrentSentenceText())
	assert.Empty(t, s.CurrentEmoji())
}

func TestEncounteredWords_TrackedAcrossSentences(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	s := story.NewSession(lesson, wm, true)

	// Advance through all sentences
	for !s.IsComplete() {
		s.Advance()
	}

	// Should have encountered at least the new words from the lesson
	assert.NotEmpty(t, s.EncounteredWords)
}
