// Package minigame implements the interactive mini-games that follow each
// LingoPlay story lesson. Each game type reinforces vocabulary through
// a different mechanic: matching, balloon pop, drag-drop, quiz, or puzzle.
package minigame

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/bearer/bearer/pkg/lingoplay/models"
)

// Result holds the outcome of a completed mini-game round.
type Result struct {
	Correct     bool   // whether the player's answer was correct
	XPEarned    int    // XP awarded for this answer (0 if wrong)
	HeartLost   bool   // true if a heart was deducted
	Feedback    string // encouraging message to display
	CorrectAnswer string // shown on wrong answer for learning
}

// Question is a single challenge presented to the player during a mini-game.
type Question struct {
	ID       string   // unique question identifier
	Prompt   string   // what the player sees / hears
	Options  []string // answer choices (for quiz / matching)
	Answer   string   // the correct answer value
	WordID   string   // the vocabulary word being tested
	GameType models.MiniGameType
}

// Session manages a complete mini-game session for one lesson.
type Session struct {
	LessonID    string
	GameType    models.MiniGameType
	Questions   []*Question
	Current     int
	Score       int  // correct answers
	HeartsLost  int
	StartedAt   time.Time
	rng         *rand.Rand
}

// NewSession builds a mini-game session from the lesson's word list.
// distractors are other words used as wrong-answer options.
func NewSession(lesson *models.Lesson, wordMap map[string]*models.Word, distractors []*models.Word) *Session {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	questions := buildQuestions(lesson, wordMap, distractors, rng)

	return &Session{
		LessonID:  lesson.ID,
		GameType:  lesson.MiniGame,
		Questions: questions,
		Current:   0,
		StartedAt: time.Now(),
		rng:       rng,
	}
}

// IsComplete returns true when all questions have been answered.
func (s *Session) IsComplete() bool {
	return s.Current >= len(s.Questions)
}

// CurrentQuestion returns the active question, or nil if the session is done.
func (s *Session) CurrentQuestion() *Question {
	if s.IsComplete() {
		return nil
	}
	return s.Questions[s.Current]
}

// Answer evaluates the player's response and advances to the next question.
// Returns a Result describing the outcome.
func (s *Session) Answer(playerAnswer string) Result {
	if s.IsComplete() {
		return Result{Feedback: "Game already complete!"}
	}

	q := s.Questions[s.Current]
	correct := strings.EqualFold(strings.TrimSpace(playerAnswer), strings.TrimSpace(q.Answer))

	var result Result
	if correct {
		result = Result{
			Correct:  true,
			XPEarned: models.XPPerWord,
			Feedback: encouragingSuccess(s.rng),
		}
		s.Score++
	} else {
		result = Result{
			Correct:       false,
			HeartLost:     true,
			Feedback:      encouragingFailure(s.rng),
			CorrectAnswer: q.Answer,
		}
		s.HeartsLost++
	}

	s.Current++
	return result
}

// Stars returns the star rating (1–3) based on performance.
// 3 stars = no mistakes, 2 stars = ≤1 mistake, 1 star = completed.
func (s *Session) Stars() int {
	switch {
	case s.HeartsLost == 0:
		return 3
	case s.HeartsLost <= 1:
		return 2
	default:
		return 1
	}
}

// Summary returns a formatted end-of-game summary string.
func (s *Session) Summary() string {
	stars := s.Stars()
	starStr := strings.Repeat("⭐", stars) + strings.Repeat("☆", 3-stars)
	return fmt.Sprintf(
		"🎮 Mini-Game Complete!\n"+
			"   Type    : %s\n"+
			"   Score   : %d / %d correct\n"+
			"   Stars   : %s\n"+
			"   Hearts  : -%d\n"+
			"   XP      : +%d\n",
		s.GameType,
		s.Score, len(s.Questions),
		starStr,
		s.HeartsLost,
		s.Score*models.XPPerWord,
	)
}

// RenderQuestion returns a formatted string for the current question,
// suitable for CLI display.
func (s *Session) RenderQuestion() string {
	q := s.CurrentQuestion()
	if q == nil {
		return ""
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n🎮 [%s] Question %d / %d\n", s.GameType, s.Current+1, len(s.Questions)))
	sb.WriteString(strings.Repeat("─", 40) + "\n")
	sb.WriteString(fmt.Sprintf("   %s\n\n", q.Prompt))

	if len(q.Options) > 0 {
		for i, opt := range q.Options {
			sb.WriteString(fmt.Sprintf("   %c) %s\n", 'A'+i, opt))
		}
	}
	sb.WriteString(strings.Repeat("─", 40) + "\n")
	return sb.String()
}

// ---- question builders ----

func buildQuestions(lesson *models.Lesson, wordMap map[string]*models.Word, distractors []*models.Word, rng *rand.Rand) []*Question {
	var questions []*Question

	switch lesson.MiniGame {
	case models.MiniGameMatching:
		questions = buildMatchingQuestions(lesson, wordMap, distractors, rng)
	case models.MiniGameBalloon:
		questions = buildBalloonQuestions(lesson, wordMap, distractors, rng)
	case models.MiniGameQuiz:
		questions = buildQuizQuestions(lesson, wordMap, distractors, rng)
	case models.MiniGameDragDrop:
		questions = buildDragDropQuestions(lesson, wordMap, rng)
	case models.MiniGamePuzzle:
		questions = buildPuzzleQuestions(lesson, wordMap, rng)
	case models.MiniGameRunGame:
		questions = buildRunGameQuestions(lesson, wordMap, distractors, rng)
	default:
		questions = buildQuizQuestions(lesson, wordMap, distractors, rng)
	}

	// Shuffle question order for variety.
	rng.Shuffle(len(questions), func(i, j int) {
		questions[i], questions[j] = questions[j], questions[i]
	})
	return questions
}

// buildMatchingQuestions: "Match the word to its picture/emoji"
func buildMatchingQuestions(lesson *models.Lesson, wordMap map[string]*models.Word, distractors []*models.Word, rng *rand.Rand) []*Question {
	var qs []*Question
	for _, wid := range lesson.NewWordIDs {
		w, ok := wordMap[wid]
		if !ok {
			continue
		}
		options := buildOptions(w.English, distractors, 3, rng)
		qs = append(qs, &Question{
			ID:       fmt.Sprintf("match-%s", wid),
			Prompt:   fmt.Sprintf("What is this? %s", w.Emoji),
			Options:  options,
			Answer:   w.English,
			WordID:   wid,
			GameType: models.MiniGameMatching,
		})
	}
	return qs
}

// buildBalloonQuestions: "Pop the balloon with the correct word!"
func buildBalloonQuestions(lesson *models.Lesson, wordMap map[string]*models.Word, distractors []*models.Word, rng *rand.Rand) []*Question {
	var qs []*Question
	for _, wid := range lesson.NewWordIDs {
		w, ok := wordMap[wid]
		if !ok {
			continue
		}
		options := buildOptions(w.English, distractors, 3, rng)
		qs = append(qs, &Question{
			ID:       fmt.Sprintf("balloon-%s", wid),
			Prompt:   fmt.Sprintf("🎈 Pop the balloon that says \"%s\" (%s)", w.Turkish, w.Emoji),
			Options:  options,
			Answer:   w.English,
			WordID:   wid,
			GameType: models.MiniGameBalloon,
		})
	}
	return qs
}

// buildQuizQuestions: multiple-choice "What does X mean?"
func buildQuizQuestions(lesson *models.Lesson, wordMap map[string]*models.Word, distractors []*models.Word, rng *rand.Rand) []*Question {
	var qs []*Question
	for _, wid := range lesson.NewWordIDs {
		w, ok := wordMap[wid]
		if !ok {
			continue
		}
		options := buildOptions(w.English, distractors, 3, rng)
		qs = append(qs, &Question{
			ID:       fmt.Sprintf("quiz-%s", wid),
			Prompt:   fmt.Sprintf("What is the English word for \"%s\" %s?", w.Turkish, w.Emoji),
			Options:  options,
			Answer:   w.English,
			WordID:   wid,
			GameType: models.MiniGameQuiz,
		})
	}
	return qs
}

// buildDragDropQuestions: "Complete the sentence by choosing the right word"
func buildDragDropQuestions(lesson *models.Lesson, wordMap map[string]*models.Word, rng *rand.Rand) []*Question {
	var qs []*Question
	for i, sentence := range lesson.Story {
		if len(sentence.HighlightWords) == 0 {
			continue
		}
		// Pick the first highlighted word as the blank.
		wid := sentence.HighlightWords[0]
		w, ok := wordMap[wid]
		if !ok {
			continue
		}
		// Replace the word with a blank in the sentence.
		blanked := strings.ReplaceAll(sentence.Text, w.English, "______")
		qs = append(qs, &Question{
			ID:       fmt.Sprintf("drag-%d-%s", i, wid),
			Prompt:   fmt.Sprintf("Fill in the blank: \"%s\" %s", blanked, sentence.Emoji),
			Options:  nil, // free-text answer for drag-drop
			Answer:   w.English,
			WordID:   wid,
			GameType: models.MiniGameDragDrop,
		})
	}
	return qs
}

// buildPuzzleQuestions: "Put the words in the right order"
func buildPuzzleQuestions(lesson *models.Lesson, wordMap map[string]*models.Word, rng *rand.Rand) []*Question {
	var qs []*Question
	for i, sentence := range lesson.Story {
		if len(strings.Fields(sentence.Text)) < 3 {
			continue
		}
		words := strings.Fields(sentence.Text)
		shuffled := make([]string, len(words))
		copy(shuffled, words)
		rng.Shuffle(len(shuffled), func(a, b int) { shuffled[a], shuffled[b] = shuffled[b], shuffled[a] })

		qs = append(qs, &Question{
			ID:       fmt.Sprintf("puzzle-%d", i),
			Prompt:   fmt.Sprintf("🧩 Arrange these words into a sentence: %s", strings.Join(shuffled, " | ")),
			Options:  nil,
			Answer:   sentence.Text,
			GameType: models.MiniGamePuzzle,
		})
	}
	return qs
}

// buildRunGameQuestions: action-word questions for the runner mini-game
func buildRunGameQuestions(lesson *models.Lesson, wordMap map[string]*models.Word, distractors []*models.Word, rng *rand.Rand) []*Question {
	var qs []*Question
	for _, wid := range lesson.NewWordIDs {
		w, ok := wordMap[wid]
		if !ok {
			continue
		}
		options := buildOptions(w.English, distractors, 3, rng)
		qs = append(qs, &Question{
			ID:       fmt.Sprintf("run-%s", wid),
			Prompt:   fmt.Sprintf("🏃 Your character needs to \"%s\"! Which word means that? %s", w.Turkish, w.Emoji),
			Options:  options,
			Answer:   w.English,
			WordID:   wid,
			GameType: models.MiniGameRunGame,
		})
	}
	return qs
}

// buildOptions creates a shuffled list of answer options including the correct answer
// and (count) distractors drawn from the distractor pool.
func buildOptions(correct string, distractors []*models.Word, count int, rng *rand.Rand) []string {
	options := []string{correct}
	pool := make([]*models.Word, len(distractors))
	copy(pool, distractors)
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })

	for _, d := range pool {
		if d.English == correct {
			continue
		}
		options = append(options, d.English)
		if len(options) >= count+1 {
			break
		}
	}

	rng.Shuffle(len(options), func(i, j int) { options[i], options[j] = options[j], options[i] })
	return options
}

// ---- feedback messages ----

var successMessages = []string{
	"🎉 Excellent! Keep it up!",
	"⭐ Amazing! You're a star!",
	"🚀 Fantastic! You're on fire!",
	"🌟 Brilliant! Well done!",
	"🎊 Perfect! You nailed it!",
}

var failureMessages = []string{
	"💪 Keep trying! You can do it!",
	"😊 Almost! Don't give up!",
	"🌈 No worries – try again!",
	"🤗 Good effort! Let's keep going!",
	"✨ Every mistake is a step forward!",
}

func encouragingSuccess(rng *rand.Rand) string {
	return successMessages[rng.Intn(len(successMessages))]
}

func encouragingFailure(rng *rand.Rand) string {
	return failureMessages[rng.Intn(len(failureMessages))]
}
