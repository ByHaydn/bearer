# 🌟 LingoPlay

> **"Oyna, Oku, Öğren – Baskı yok, eğlence var!"**  
> *"Play, Read, Learn – No pressure, just fun!"*

LingoPlay is a **fun, pressure-free, mobile-first English vocabulary learning system** implemented as a Go package. It is designed for children (ages 3–12) and adults alike, with parental controls and adaptive difficulty levels.

---

## ✨ Features

| Feature | Description |
|---|---|
| 📖 **Short Contextual Stories** | 3–5 sentence mini-adventures, each introducing 1–3 new words |
| 🎮 **Mini-Games** | Matching, balloon pop, drag-drop, quiz, puzzle, runner game |
| ⭐ **XP & Levels** | +10 XP per word, +25 XP per mini-game, 500 XP per player level |
| 🔥 **Daily Streaks** | 7-day streak = bonus XP + special animation |
| ❤️ **Hearts System** | 3 hearts; lose one per wrong answer; daily refresh |
| 🎖️ **Badges** | 10 unique achievements (İlk Adım, Renk Ustası, Seri Kahramanı…) |
| 🗺️ **Adventure Map** | Island-based lesson map with locked/unlocked/completed states |
| 👨‍👩‍👧 **Parental Controls** | PIN-protected settings, screen time limits, content filters |
| 🌙 **Silent Mode** | Full reading experience without audio |
| 🌍 **Bilingual** | Turkish ↔ English with optional translation display |

---

## 📦 Package Structure

```
pkg/lingoplay/
├── lingoplay.go          # Top-level package doc & CLI factory
├── README.md             # This file
├── models/
│   ├── user.go           # User profile, settings, XP/level helpers
│   ├── word.go           # Word, WordSet, default vocabulary catalogue
│   └── lesson.go         # Lesson, Sentence, MapPosition, default lessons
├── engine/
│   └── game_engine.go    # XP, hearts, streak, level-up, session state
├── story/
│   └── story_engine.go   # Story session, sentence rendering, word cards
├── minigame/
│   └── minigame.go       # All mini-game types, question builder, scoring
├── badge/
│   └── badge.go          # Badge catalogue, evaluator, renderer
└── cli/
    └── commands.go       # Cobra CLI commands: play, story, progress, badges, map
```

---

## 🚀 Quick Start (CLI)

```bash
# Show the adventure map
go run . lingoplay map

# Read a story (with Turkish translations)
go run . lingoplay story --lesson lesson-0-1 --translations

# Play a full lesson (story + mini-game)
go run . lingoplay play --lesson lesson-1-1

# Check your progress
go run . lingoplay progress

# View your badge collection
go run . lingoplay badges
```

---

## 🎓 Level Structure

| Level | Theme | Words | Mini-Game |
|---|---|---|---|
| **0 – Hello!** | Basic objects (cat, ball, apple…) | 20–30 | Matching |
| **1 – Animals & Colors** | Colors + animals | 40–60 | Balloon Pop |
| **2 – Actions** | Verbs (run, jump, eat…) | 80–120 | Runner Game |
| **3 – Daily Life** | Family, home, school | 150–200 | Drag & Drop |
| **4 – World** | Geography, culture | 250–350 | Quiz + Puzzle |
| **5+ – Creative** | Story writing | 400+ | Story Writer |

---

## 🎖️ Badge Catalogue

| Badge | Emoji | Condition |
|---|---|---|
| İlk Adım | 👣 | Learn your first word |
| Renk Ustası | 🎨 | Learn all 5 color words |
| Seri Kahramanı | 🔥 | 7-day login streak |
| Hikâye Yazarı | ✍️ | Write your own story |
| Kelime Avcısı | 📚 | Learn 10 words |
| Kelime Ustası | 🏆 | Learn 25 words |
| Kusursuz Oyuncu | 💎 | Complete a mini-game with no mistakes |
| Maceraperest | 🗺️ | Reach 2000 XP |
| Hayvan Dostu | 🐾 | Learn all Level 1 animal words |
| Erken Kuş | 🌅 | Complete your first lesson |

---

## 🏆 Player Level Progression

| XP Range | Player Title |
|---|---|
| 0–499 | Başlangıç (Beginner) |
| 500–999 | Çaylak (Novice) |
| 1000–1999 | Gezgin (Traveler) |
| 2000–3999 | Maceraperest (Adventurer) |
| 4000+ | Usta (Master) |

---

## 🎨 Design Principles

### Color Palette
- **Primary (Turkuaz):** `#00B4D8` – energy and learning
- **Reward (Sarı):** `#FFD166` – XP and achievements  
- **Highlight (Mor):** `#8338EC` – new vocabulary words
- **Background Light:** `#FFF8E7` (cream)
- **Background Dark:** `#1F1F1F` (dark grey)

### Typography
- **Headings:** Comic Neue / Nunito (rounded, friendly)
- **Body:** Nunito 18–20pt (high readability)
- **Word highlights:** Bold + colour-coded per word group

### No-Pressure Philosophy
- Wrong answers show **encouraging messages**, never harsh feedback
- Heart loss is **visually minimal** – no dramatic animations
- Streaks reset **gently** with a "Welcome back!" message
- All mini-games can be **replayed** without penalty

---

## 🔧 Integration

```go
import "github.com/bearer/bearer/pkg/lingoplay/cli"

// Add LingoPlay commands to your existing Cobra root command:
rootCmd.AddCommand(cli.NewLingoPlayCommand())
```

### Using the Game Engine Directly

```go
import (
    "github.com/bearer/bearer/pkg/lingoplay/engine"
    "github.com/bearer/bearer/pkg/lingoplay/models"
)

user := &models.User{
    UID:         "user-123",
    DisplayName: "Ali",
    Hearts:      models.MaxHearts,
    Progress:    make(map[string]models.LessonProgress),
}

ge := engine.New(user, models.DefaultWordSets(), models.DefaultLessons())

// Record daily login (updates streak)
streak, bonusAwarded := ge.RecordLogin()

// Award XP for learning a word
newXP, leveledUp, _ := ge.AwardWordXP("lesson-0-1", "w001")

// Lose a heart on wrong answer
if err := ge.LoseHeart(); err != nil {
    // Handle no hearts remaining
}

fmt.Println(ge.PlayerSummary())
```

### Running a Story Session

```go
import "github.com/bearer/bearer/pkg/lingoplay/story"

session := story.NewSession(lesson, wordMap, showTranslations)
fmt.Println(session.RenderFull())

// Step through sentence by sentence:
for !session.IsComplete() {
    fmt.Println(session.CurrentSentenceText(), session.CurrentEmoji())
    wordCards := session.Advance() // returns vocabulary cards for highlighted words
    for _, card := range wordCards {
        fmt.Printf("%s %s → %s\n", card.Emoji, card.English, card.Turkish)
    }
}
```

### Running a Mini-Game

```go
import "github.com/bearer/bearer/pkg/lingoplay/minigame"

gameSession := minigame.NewSession(lesson, wordMap, distractors)
for !gameSession.IsComplete() {
    fmt.Print(gameSession.RenderQuestion())
    // ... get player input ...
    result := gameSession.Answer(playerInput)
    fmt.Println(result.Feedback)
}
fmt.Println(gameSession.Summary())
stars := gameSession.Stars() // 1–3
```

---

## 📱 Mobile Frontend Recommendations

While this package provides the Go backend/logic layer, the recommended mobile stack is:

| Layer | Technology |
|---|---|
| Mobile UI | Flutter (iOS + Android) |
| Animations | Lottie files + Flutter Animations |
| Backend | Firebase (Firestore + Auth + Cloud Functions) |
| TTS | Google TTS (Android) / AVSpeechSynthesizer (iOS) |
| Speech Recognition | Google Speech-to-Text (optional, Level 3+) |
| AI Story Generation | OpenAI GPT-4 (fine-tuned for children's content) |
| Analytics | Firebase Analytics + Mixpanel |

---

## 🔒 Privacy & Safety

- **COPPA compliant**: minimal data collection, parental consent required
- **Parental PIN**: protects settings and progress reports
- **Content filter**: "kids" mode restricts vocabulary to age-appropriate content
- **Screen time limits**: configurable per-user daily limits
- **No social features** without explicit parental opt-in

---

*LingoPlay v0.1.0 – Built with ❤️ for young learners everywhere.*
