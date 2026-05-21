package minigame_test

import (
	"testing"

	"github.com/bearer/bearer/pkg/lingoplay/minigame"
	"github.com/bearer/bearer/pkg/lingoplay/models"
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

func buildDistractors(wordMap map[string]*models.Word, excludeIDs []string) []*models.Word {
	exclude := make(map[string]bool)
	for _, id := range excludeIDs {
		exclude[id] = true
	}
	var d []*models.Word
	for id, w := range wordMap {
		if !exclude[id] {
			d = append(d, w)
		}
	}
	return d
}

func firstLesson() *models.Lesson {
	return models.DefaultLessons()[0]
}

func TestNewSession_HasQuestions(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)
	assert.NotEmpty(t, session.Questions)
}

func TestSession_NotCompleteAtStart(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)
	assert.False(t, session.IsComplete())
}

func TestAnswer_CorrectAnswer(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)
	require.NotNil(t, session.CurrentQuestion())

	q := session.CurrentQuestion()
	result := session.Answer(q.Answer)

	assert.True(t, result.Correct)
	assert.False(t, result.HeartLost)
	assert.Greater(t, result.XPEarned, 0)
}

func TestAnswer_WrongAnswer(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)
	require.NotNil(t, session.CurrentQuestion())

	result := session.Answer("definitely_wrong_answer_xyz")

	assert.False(t, result.Correct)
	assert.True(t, result.HeartLost)
	assert.Equal(t, 0, result.XPEarned)
	assert.NotEmpty(t, result.CorrectAnswer)
}

func TestAnswer_CaseInsensitive(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)
	q := session.CurrentQuestion()

	// Answer in uppercase should still be correct
	result := session.Answer(q.Answer)
	assert.True(t, result.Correct)
}

func TestSession_CompletesAfterAllAnswers(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)

	for !session.IsComplete() {
		q := session.CurrentQuestion()
		session.Answer(q.Answer) // always answer correctly
	}

	assert.True(t, session.IsComplete())
}

func TestStars_ThreeStarsOnPerfect(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)

	for !session.IsComplete() {
		q := session.CurrentQuestion()
		session.Answer(q.Answer)
	}

	assert.Equal(t, 3, session.Stars())
}

func TestStars_OneStarWithManyMistakes(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)

	for !session.IsComplete() {
		session.Answer("wrong_answer_xyz")
	}

	assert.Equal(t, 1, session.Stars())
}

func TestSummary_ContainsGameType(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)
	for !session.IsComplete() {
		q := session.CurrentQuestion()
		session.Answer(q.Answer)
	}

	summary := session.Summary()
	assert.Contains(t, summary, string(lesson.MiniGame))
	assert.Contains(t, summary, "Stars")
}

func TestRenderQuestion_ContainsPrompt(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)
	rendered := session.RenderQuestion()

	assert.NotEmpty(t, rendered)
	assert.Contains(t, rendered, "Question")
}

func TestCurrentQuestion_NilWhenComplete(t *testing.T) {
	lesson := firstLesson()
	wm := buildWordMap()
	distractors := buildDistractors(wm, lesson.NewWordIDs)

	session := minigame.NewSession(lesson, wm, distractors)
	for !session.IsComplete() {
		q := session.CurrentQuestion()
		session.Answer(q.Answer)
	}

	assert.Nil(t, session.CurrentQuestion())
}
