package badge_test

import (
	"testing"
	"time"

	"github.com/bearer/bearer/pkg/lingoplay/badge"
	"github.com/bearer/bearer/pkg/lingoplay/models"
	"github.com/stretchr/testify/assert"
)

func newTestUser() *models.User {
	return &models.User{
		UID:         "badge-test-001",
		DisplayName: "BadgeTester",
		Hearts:      models.MaxHearts,
		XP:          0,
		Streak:      0,
		LastLoginAt: time.Now(),
		Badges:      []string{},
		Progress:    make(map[string]models.LessonProgress),
	}
}

func TestEvaluate_FirstStepBadge(t *testing.T) {
	user := newTestUser()
	ev := badge.NewEvaluator()

	newBadges := ev.Evaluate(user, badge.Event{
		Type:      badge.EventWordLearned,
		WordCount: 1,
	})

	assert.Contains(t, newBadges, "first_step")
	assert.Contains(t, user.Badges, "first_step")
}

func TestEvaluate_NoDuplicateBadges(t *testing.T) {
	user := newTestUser()
	ev := badge.NewEvaluator()

	ev.Evaluate(user, badge.Event{Type: badge.EventWordLearned, WordCount: 1})
	newBadges := ev.Evaluate(user, badge.Event{Type: badge.EventWordLearned, WordCount: 1})

	assert.NotContains(t, newBadges, "first_step", "badge should not be awarded twice")
}

func TestEvaluate_StreakHeroBadge(t *testing.T) {
	user := newTestUser()
	ev := badge.NewEvaluator()

	newBadges := ev.Evaluate(user, badge.Event{
		Type:   badge.EventLogin,
		Streak: 7,
	})

	assert.Contains(t, newBadges, "streak_hero")
}

func TestEvaluate_StreakHeroNotAwardedBelow7(t *testing.T) {
	user := newTestUser()
	ev := badge.NewEvaluator()

	newBadges := ev.Evaluate(user, badge.Event{
		Type:   badge.EventLogin,
		Streak: 6,
	})

	assert.NotContains(t, newBadges, "streak_hero")
}

func TestEvaluate_EarlyBirdBadge(t *testing.T) {
	user := newTestUser()
	ev := badge.NewEvaluator()

	newBadges := ev.Evaluate(user, badge.Event{
		Type:     badge.EventLessonComplete,
		LessonID: "lesson-0-1",
	})

	assert.Contains(t, newBadges, "early_bird")
}

func TestEvaluate_AdventurerBadgeAt2000XP(t *testing.T) {
	user := newTestUser()
	user.XP = 2000
	ev := badge.NewEvaluator()

	newBadges := ev.Evaluate(user, badge.Event{
		Type: badge.EventWordLearned,
		XP:   2000,
	})

	assert.Contains(t, newBadges, "adventurer")
}

func TestEvaluate_WordCollector10(t *testing.T) {
	user := newTestUser()
	ev := badge.NewEvaluator()

	newBadges := ev.Evaluate(user, badge.Event{
		Type:      badge.EventWordLearned,
		WordCount: 10,
	})

	assert.Contains(t, newBadges, "word_collector_10")
}

func TestEvaluate_ColorMasterBadge(t *testing.T) {
	user := newTestUser()
	// Simulate having learned all 5 color words across lessons
	user.Progress["lesson-1-1"] = models.LessonProgress{
		WordsLearned: []string{"w101", "w102", "w103", "w104", "w105"},
	}
	ev := badge.NewEvaluator()

	newBadges := ev.Evaluate(user, badge.Event{
		Type:   badge.EventWordLearned,
		WordID: "w105",
	})

	assert.Contains(t, newBadges, "color_master")
}

func TestRenderNewBadges_EmptyInput(t *testing.T) {
	result := badge.RenderNewBadges([]string{})
	assert.Empty(t, result)
}

func TestRenderNewBadges_ContainsBadgeName(t *testing.T) {
	result := badge.RenderNewBadges([]string{"first_step"})
	assert.Contains(t, result, "İlk Adım")
	assert.Contains(t, result, "👣")
}

func TestRenderAllBadges_ShowsEarnedAndLocked(t *testing.T) {
	user := newTestUser()
	user.Badges = []string{"first_step"}

	result := badge.RenderAllBadges(user)
	assert.Contains(t, result, "✅")
	assert.Contains(t, result, "🔒")
	assert.Contains(t, result, "İlk Adım")
}
