package engine_test

import (
	"testing"
	"time"

	"github.com/bearer/bearer/pkg/lingoplay/engine"
	"github.com/bearer/bearer/pkg/lingoplay/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestUser() *models.User {
	return &models.User{
		UID:         "test-001",
		DisplayName: "TestPlayer",
		Hearts:      models.MaxHearts,
		XP:          0,
		Streak:      0,
		LastLoginAt: time.Now().Add(-25 * time.Hour), // yesterday
		Badges:      []string{},
		Progress:    make(map[string]models.LessonProgress),
	}
}

func newTestEngine(user *models.User) *engine.GameEngine {
	return engine.New(user, models.DefaultWordSets(), models.DefaultLessons())
}

// ---- XP tests ----

func TestAwardWordXP_IncreasesXP(t *testing.T) {
	user := newTestUser()
	ge := newTestEngine(user)

	newXP, _, err := ge.AwardWordXP("lesson-0-1", "w001")
	require.NoError(t, err)
	assert.Equal(t, models.XPPerWord, newXP)
}

func TestAwardWordXP_NoDuplicateXP(t *testing.T) {
	user := newTestUser()
	ge := newTestEngine(user)

	xp1, _, _ := ge.AwardWordXP("lesson-0-1", "w001")
	xp2, _, _ := ge.AwardWordXP("lesson-0-1", "w001") // same word again
	assert.Equal(t, xp1, xp2, "XP should not be awarded twice for the same word in the same lesson")
}

func TestAwardWordXP_UnknownLesson(t *testing.T) {
	user := newTestUser()
	ge := newTestEngine(user)

	_, _, err := ge.AwardWordXP("nonexistent-lesson", "w001")
	assert.Error(t, err)
}

func TestAwardMiniGameXP_CompletesLesson(t *testing.T) {
	user := newTestUser()
	ge := newTestEngine(user)

	newXP, _, _, err := ge.AwardMiniGameXP("lesson-0-1", 3)
	require.NoError(t, err)
	assert.Equal(t, models.XPPerMiniGame, newXP)

	progress := user.Progress["lesson-0-1"]
	assert.True(t, progress.Completed)
	assert.Equal(t, 3, progress.Stars)
}

func TestAwardMiniGameXP_StarsClampedTo3(t *testing.T) {
	user := newTestUser()
	ge := newTestEngine(user)

	_, _, _, err := ge.AwardMiniGameXP("lesson-0-1", 99)
	require.NoError(t, err)
	assert.Equal(t, 3, user.Progress["lesson-0-1"].Stars)
}

// ---- Hearts tests ----

func TestLoseHeart_DecreasesHearts(t *testing.T) {
	user := newTestUser()
	ge := newTestEngine(user)

	err := ge.LoseHeart()
	require.NoError(t, err)
	assert.Equal(t, models.MaxHearts-1, user.Hearts)
}

func TestLoseHeart_ErrorAtZero(t *testing.T) {
	user := newTestUser()
	user.Hearts = 0
	ge := newTestEngine(user)

	err := ge.LoseHeart()
	assert.ErrorIs(t, err, engine.ErrNoHearts)
}

func TestRefillHearts_RestoresToMax(t *testing.T) {
	user := newTestUser()
	user.Hearts = 0
	ge := newTestEngine(user)

	ge.RefillHearts()
	assert.Equal(t, models.MaxHearts, user.Hearts)
}

func TestEarnHeart_DoesNotExceedMax(t *testing.T) {
	user := newTestUser()
	user.Hearts = models.MaxHearts
	ge := newTestEngine(user)

	ge.EarnHeart()
	assert.Equal(t, models.MaxHearts, user.Hearts)
}

// ---- Streak tests ----

func TestRecordLogin_IncreasesStreak(t *testing.T) {
	user := newTestUser()
	// LastLoginAt is already set to yesterday in newTestUser()
	ge := newTestEngine(user)

	streak, _ := ge.RecordLogin()
	assert.Equal(t, 1, streak)
}

func TestRecordLogin_ResetsStreakAfterMissedDay(t *testing.T) {
	user := newTestUser()
	user.Streak = 5
	user.LastLoginAt = time.Now().Add(-48 * time.Hour) // 2 days ago
	ge := newTestEngine(user)

	streak, _ := ge.RecordLogin()
	assert.Equal(t, 1, streak, "streak should reset to 1 after missing a day")
}

func TestRecordLogin_BonusAt7Days(t *testing.T) {
	user := newTestUser()
	user.Streak = 6
	user.LastLoginAt = time.Now().Add(-25 * time.Hour)
	ge := newTestEngine(user)

	streak, bonus := ge.RecordLogin()
	assert.Equal(t, 7, streak)
	assert.True(t, bonus, "should award streak bonus at 7 days")
}

// ---- Level helpers ----

func TestPlayerLevelFromXP(t *testing.T) {
	cases := []struct {
		xp    int
		level models.PlayerLevel
	}{
		{0, models.PlayerLevelBeginner},
		{499, models.PlayerLevelBeginner},
		{500, models.PlayerLevelNovice},
		{1000, models.PlayerLevelTraveler},
		{2000, models.PlayerLevelAdventurer},
		{4000, models.PlayerLevelMaster},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.level, models.PlayerLevelFromXP(tc.xp),
			"XP=%d should give level %s", tc.xp, tc.level)
	}
}

// ---- Available lessons ----

func TestAvailableLessons_ReturnsUnlockedOnly(t *testing.T) {
	user := newTestUser()
	user.XP = 0
	ge := newTestEngine(user)

	available := ge.AvailableLessons()
	for _, l := range available {
		assert.LessOrEqual(t, l.UnlocksAt, user.XP,
			"lesson %s should not be available at %d XP", l.ID, user.XP)
	}
}

// ---- Player summary ----

func TestPlayerSummary_ContainsDisplayName(t *testing.T) {
	user := newTestUser()
	ge := newTestEngine(user)

	summary := ge.PlayerSummary()
	assert.Contains(t, summary, user.DisplayName)
	assert.Contains(t, summary, "XP")
	assert.Contains(t, summary, "Hearts")
}
