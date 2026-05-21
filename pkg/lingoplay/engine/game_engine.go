// Package engine implements the core game mechanics for LingoPlay:
// XP accumulation, player level progression, streak tracking,
// heart (life) management, and session state.
package engine

import (
	"errors"
	"fmt"
	"time"

	"github.com/bearer/bearer/pkg/lingoplay/models"
)

// ErrNoHearts is returned when a player attempts an action but has no hearts left.
var ErrNoHearts = errors.New("no hearts remaining – please wait for daily refresh or complete a bonus task")

// ErrLessonLocked is returned when a player tries to access a lesson they haven't unlocked yet.
var ErrLessonLocked = errors.New("lesson is locked – earn more XP to unlock it")

// GameEngine manages all game-state transitions for a single user session.
type GameEngine struct {
	user    *models.User
	wordMap map[string]*models.Word   // wordId → Word
	lessons []*models.Lesson
}

// New creates a GameEngine for the given user, pre-loading the word catalogue
// and lesson list so lookups are O(1) during gameplay.
func New(user *models.User, words []*models.WordSet, lessons []*models.Lesson) *GameEngine {
	wm := make(map[string]*models.Word)
	for _, ws := range words {
		for _, w := range ws.Words {
			wm[w.ID] = w
		}
	}
	return &GameEngine{
		user:    user,
		wordMap: wm,
		lessons: lessons,
	}
}

// User returns the current user state (read-only snapshot).
func (g *GameEngine) User() *models.User {
	return g.user
}

// ---- XP & Level ----

// AwardWordXP grants XP for learning a new word and marks it learned in the lesson.
// Returns the new XP total and whether the player leveled up.
func (g *GameEngine) AwardWordXP(lessonID, wordID string) (newXP int, leveledUp bool, err error) {
	lesson, err := g.findLesson(lessonID)
	if err != nil {
		return 0, false, err
	}

	progress := g.ensureProgress(lessonID)

	// Avoid double-awarding XP for the same word in the same lesson.
	for _, learned := range progress.WordsLearned {
		if learned == wordID {
			return g.user.XP, false, nil
		}
	}

	oldLevel := models.ContentLevelFromXP(g.user.XP)
	g.user.XP += models.XPPerWord
	progress.WordsLearned = append(progress.WordsLearned, wordID)
	progress.save()
	newLevel := models.ContentLevelFromXP(g.user.XP)

	_ = lesson // lesson validated above
	g.user.UpdatedAt = time.Now()
	return g.user.XP, newLevel > oldLevel, nil
}

// AwardMiniGameXP grants XP for completing a mini-game and marks the lesson done.
// Returns the new XP total, whether the player leveled up, and any new badges earned.
func (g *GameEngine) AwardMiniGameXP(lessonID string, stars int) (newXP int, leveledUp bool, newBadges []string, err error) {
	if _, err = g.findLesson(lessonID); err != nil {
		return 0, false, nil, err
	}

	progress := g.ensureProgress(lessonID)
	oldLevel := models.ContentLevelFromXP(g.user.XP)

	g.user.XP += models.XPPerMiniGame
	progress.Completed = true
	progress.Stars = clamp(stars, 1, 3)
	progress.LastPlayedAt = time.Now()
	progress.save()

	newLevel := models.ContentLevelFromXP(g.user.XP)
	g.user.Level = newLevel
	g.user.UpdatedAt = time.Now()

	return g.user.XP, newLevel > oldLevel, nil, nil
}

// ---- Hearts ----

// LoseHeart deducts one heart from the player.
// Returns ErrNoHearts if the player is already at zero.
func (g *GameEngine) LoseHeart() error {
	if g.user.Hearts <= 0 {
		return ErrNoHearts
	}
	g.user.Hearts--
	g.user.UpdatedAt = time.Now()
	return nil
}

// RefillHearts restores the player's hearts to the maximum (daily refresh).
func (g *GameEngine) RefillHearts() {
	g.user.Hearts = models.MaxHearts
	g.user.UpdatedAt = time.Now()
}

// EarnHeart adds one heart (e.g. from completing a bonus task), up to the max.
func (g *GameEngine) EarnHeart() {
	if g.user.Hearts < models.MaxHearts {
		g.user.Hearts++
		g.user.UpdatedAt = time.Now()
	}
}

// ---- Streak ----

// RecordLogin updates the player's daily streak.
// If the player logged in yesterday, the streak increments.
// If they missed a day, the streak resets to 1.
// A 7-day streak awards bonus XP.
// Returns the new streak count and whether a streak bonus was awarded.
func (g *GameEngine) RecordLogin() (streak int, bonusAwarded bool) {
	now := time.Now()
	last := g.user.LastLoginAt

	// Normalise to calendar day boundaries.
	today := truncateToDay(now)
	lastDay := truncateToDay(last)

	daysSince := int(today.Sub(lastDay).Hours() / 24)

	switch daysSince {
	case 0:
		// Same day – no change.
	case 1:
		// Consecutive day – increment streak.
		g.user.Streak++
	default:
		// Missed one or more days – reset.
		g.user.Streak = 1
	}

	g.user.LastLoginAt = now
	g.user.UpdatedAt = now

	// Award streak bonus every 7 days.
	if g.user.Streak > 0 && g.user.Streak%7 == 0 {
		g.user.XP += models.StreakBonusXP
		return g.user.Streak, true
	}

	return g.user.Streak, false
}

// ---- Lesson Access ----

// AvailableLessons returns all lessons the player has unlocked based on their XP.
func (g *GameEngine) AvailableLessons() []*models.Lesson {
	var available []*models.Lesson
	for _, l := range g.lessons {
		if g.user.XP >= l.UnlocksAt {
			available = append(available, l)
		}
	}
	return available
}

// LessonStatus returns a human-readable status string for a lesson.
func (g *GameEngine) LessonStatus(lessonID string) string {
	progress, ok := g.user.Progress[lessonID]
	if !ok {
		return "not started"
	}
	if progress.Completed {
		return fmt.Sprintf("completed (%d ⭐)", progress.Stars)
	}
	return fmt.Sprintf("in progress (%d words learned)", len(progress.WordsLearned))
}

// PlayerSummary returns a formatted summary of the player's current state.
func (g *GameEngine) PlayerSummary() string {
	playerLevel := models.PlayerLevelFromXP(g.user.XP)
	contentLevel := models.ContentLevelFromXP(g.user.XP)
	hearts := ""
	for i := 0; i < g.user.Hearts; i++ {
		hearts += "❤️ "
	}
	for i := g.user.Hearts; i < models.MaxHearts; i++ {
		hearts += "🖤 "
	}

	return fmt.Sprintf(
		"👤 %s\n"+
			"🏆 Player Level : %s\n"+
			"📖 Content Level: %d\n"+
			"⭐ XP           : %d\n"+
			"🔥 Streak       : %d days\n"+
			"💖 Hearts       : %s\n"+
			"🎖️  Badges       : %d earned\n",
		g.user.DisplayName,
		playerLevel,
		contentLevel,
		g.user.XP,
		g.user.Streak,
		hearts,
		len(g.user.Badges),
	)
}

// ---- helpers ----

func (g *GameEngine) findLesson(id string) (*models.Lesson, error) {
	for _, l := range g.lessons {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, fmt.Errorf("lesson %q not found", id)
}

// ensureProgress returns a pointer to a LessonProgress that is kept in sync
// with the user's Progress map. Callers must call saveProgress after mutating.
func (g *GameEngine) ensureProgress(lessonID string) *lessonProgressRef {
	if g.user.Progress == nil {
		g.user.Progress = make(map[string]models.LessonProgress)
	}
	p, ok := g.user.Progress[lessonID]
	if !ok {
		p = models.LessonProgress{}
	}
	return &lessonProgressRef{user: g.user, lessonID: lessonID, Progress: p}
}

// lessonProgressRef is a helper that writes back to the user's Progress map on mutation.
type lessonProgressRef struct {
	user     *models.User
	lessonID string
	models.LessonProgress
}

func (r *lessonProgressRef) save() {
	r.user.Progress[r.lessonID] = r.LessonProgress
}

func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
