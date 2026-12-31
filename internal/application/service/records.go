package service

import (
	"time"

	"learnmind/internal/models/pricing"
)

// Record is the common ownership boundary. All object reads start with Scope.
type Record struct {
	ID        string `gorm:"primaryKey"`
	Owner     string `gorm:"index" json:"-"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
type Profile struct {
	Record
	Nickname, Avatar, Timezone, Preference string
	Minutes                                int
	TokenBudget                            int
}
type ModelPrice struct {
	Record
	pricing.Target `gorm:"embedded"`
	Quote          pricing.Quote `gorm:"serializer:json"`
	Saved          bool
}
type Model struct {
	PriceID string
	quote   *pricing.Quote
	Record
	Kind, Provider, URL, Name string
	// Catalog distinguishes stable IDs from the original free-text labels.
	Catalog         bool
	Extra           map[string]string `gorm:"serializer:json"`
	Secret          string            `json:"-"`
	SecondarySecret string            `json:"-"`
	HasSecondaryKey bool
	HasKey, Enabled bool
	// Legacy flat rate in yuan per million tokens. New configurations use
	// nullable rates so an explicit free tier is distinct from an unset price.
	Price                                     float64
	InputPrice, CachedInputPrice, OutputPrice *float64
}

// Cost components are snapshots. No historical charge is recomputed
// from the learner's current model configuration.
type UsageCosts struct {
	InputCost, CachedInputCost, OutputCost, OtherCost *float64
	UnpricedTokens                                    int64
}
type Usage struct {
	UsageCosts
	Record
	Purpose, Model, Status, Template, ErrorKind string
	Quality                                     string
	// NULL distinguishes unavailable breakdowns (including legacy records) from reported zeroes.
	InputTokens, OutputTokens, CacheRead, CacheWrite *int
	Tokens                                           int
	Millis                                           int64
	Cost                                             float64
}
type Library struct {
	Record
	Name        string
	Description string
}
type Document struct {
	Record
	EmbeddingModelKey                                              string `json:"-"`
	LibraryID, Family, Name, Format, Folder, Tags, Status, Problem string
	Version, Size, Count                                           int
	Favorite                                                       bool
	Digest                                                         string `json:"-"`
	Original                                                       []byte `json:"-"`
	Pages                                                          string `json:"-"`
}
type Passage struct {
	Record
	DocumentID           string `gorm:"index"`
	Number, Page, Offset int
	Heading, Text        string
}
type Concept struct {
	ID, Name, Explanation string
	Source                int
	Requires              []string
}
type Chapter struct {
	Title, Summary, Difficulty string
	Start, End, Minutes        int
	Concepts                   []Concept
}
type Course struct {
	Record
	DocumentID, Title, Goal string
	Start, End              int
	Chapters                []Chapter `gorm:"serializer:json"`
	Published               bool
	Revision                int
}
type Plan struct {
	Stamp string `gorm:"-" json:",omitempty"`
	Record
	CourseID, Title, Timezone string
	Minutes, Threshold        int
	Confirmed                 bool
}
type Task struct {
	Record
	PlanID, CourseID, Date, Status      string
	Chapter, Minutes, Position, Seconds int
	Reviewed                            bool
	CompletedAt                         *time.Time
	Concepts                            []string `gorm:"serializer:json"`
}
type Annotation struct {
	Record
	TaskID, Kind, Quote, Note string
	Position                  int
}
type Reference struct {
	DocumentID, Name, Heading string
	Version, Number, Page     int
	Excerpt                   string
}
type Conversation struct {
	Record
	ThreadID, Topic                   string
	Scope, Question, Answer, Feedback string
	Favorite, Interrupted             bool
	InterruptionReason                string
	Sources                           []Reference `gorm:"serializer:json"`
}
type Question struct {
	VersionID                                     string
	OptionIDs                                     []string
	ID, Kind, Prompt, Concept, Explanation, Quote string
	Options                                       []string
	Correct                                       []int
	Source                                        int
	Invalid, Favorite, Pending                    bool
	Feedback                                      string
}
type Revision struct {
	At     time.Time
	Score  float64
	Reason string
	Passed bool
}
type Paper struct {
	Record
	TaskID, CourseID, DocumentID, Title, Difficulty, Status string
	Threshold, Attempt, Right, Total                        int
	Version                                                 int
	Practice, Passed                                        bool
	Score                                                   float64
	SubmittedAt                                             *time.Time
	Concepts                                                []string         `gorm:"serializer:json"`
	Questions                                               []Question       `gorm:"serializer:json"`
	Answers                                                 map[string][]int `gorm:"serializer:json"`
	Revisions                                               []Revision       `gorm:"serializer:json"`
}

func (p Paper) Public() Paper {
	if p.Status != "graded" {
		p.Questions = append([]Question(nil), p.Questions...)
		for i := range p.Questions {
			q := &p.Questions[i]
			q.Correct = nil
			q.VersionID = ""
			q.OptionIDs = nil
			q.Invalid = false
			q.Pending = false
			q.Feedback = ""
			q.Explanation = ""
			q.Quote = ""
			q.Source = 0
			q.Concept = ""
		}
	}
	return p
}

type Workspace struct {
	UserID       string
	Username     string
	RegisteredAt time.Time
	Generations  []Generation
	Email        string
	Profile      Profile
	Models       []Model
	ModelPrices  []ModelPrice
	Usage        []Usage
	Libraries    []Library
	Documents    []Document
	Courses      []Course
	Plans        []Plan
	Tasks        []Task
	Marks        []Annotation
	Messages     []Conversation
	Papers       []Paper
}
