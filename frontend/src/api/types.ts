interface Entity {
  ID: string
  CreatedAt: string
  UpdatedAt: string
}
export interface Profile extends Entity {
  Nickname: string
  Avatar: string
  Timezone: string
  Preference: string
  Minutes: number
  TokenBudget: number
}
export interface TokenPrices {
  input: number
  cache_read: number | null
  output: number | null
}
export interface PriceTarget {
  Provider: string
  Name: string
  URL: string
  Kind: string
}
export interface ModelPrice extends Entity, PriceTarget {
  Saved: boolean
  Quote: {
    Source: 'official' | 'directory' | 'builtin' | 'ai'
    SourceURL: string
    Currency: 'USD' | 'CNY'
    Original: TokenPrices
    CNY: TokenPrices
    ExchangeRate: number
    ExchangeDate: string
    Peak?: TokenPrices
    Tiers?: { Above: number; Rates: TokenPrices }[]
    Evidence?: string
  }
}
export interface Model extends Entity {
  PriceID: string
  Kind: string
  Provider: string
  Catalog: boolean
  Extra: Record<string, string> | null
  HasSecondaryKey: boolean
  URL: string
  Name: string
  HasKey: boolean
  Enabled: boolean
  Price: number
  InputPrice: number | null
  CachedInputPrice: number | null
  OutputPrice: number | null
}
export interface UsageCosts {
  InputCost: number | null
  CachedInputCost: number | null
  OutputCost: number | null
  OtherCost: number | null
  UnpricedTokens: number
  Cost: number
}
export interface UsageTotals extends UsageCosts {
  Key: string
  Calls: number
  Failed: number
  Estimated: number
  Unknown: number
  Unpriced: number
  Tokens: number
  InputTokens: number | null
  OutputTokens: number | null
  CacheRead: number | null
  CacheWrite: number | null
}
export interface UsageReport {
  From: string
  Through: string
  Models: string[]
  Daily: UsageTotals[]
  Groups: UsageTotals[]
  Recent: Usage[]
}
export interface Usage extends Entity, UsageCosts {
  Quality: string
  Tokens: number
  Purpose: string
  ErrorKind: string
  Millis: number
  Model: string
  Status: string
}
export interface Library extends Entity {
  Name: string
  Description: string
}
export interface Material extends Entity {
  LibraryID: string
  Family: string
  Name: string
  Format: string
  Folder: string
  Tags: string
  Status: string
  Problem: string
  Version: number
  Count: number
  Size: number
  Favorite: boolean
}
export interface Passage extends Entity {
  DocumentID: string
  Number: number
  Page: number
  Offset: number
  Heading: string
  Text: string
}
export interface Concept {
  ID: string
  Name: string
  Explanation: string
  Source: number
  Requires: string[]
}
export interface Chapter {
  Title: string
  Summary: string
  Difficulty: string
  Start: number
  End: number
  Minutes: number
  Concepts: Concept[]
}
export interface Course extends Entity {
  DocumentID: string
  Title: string
  Goal: string
  Start: number
  End: number
  Chapters: Chapter[]
  Published: boolean
  Revision: number
}
export interface Plan extends Entity {
  CourseID: string
  Title: string
  Minutes: number
  Threshold: number
  Timezone: string
}
export interface Task extends Entity {
  PlanID: string
  CourseID: string
  Date: string
  Status: string
  Chapter: number
  Minutes: number
  Position: number
  Seconds: number
  Reviewed: boolean
  Concepts: string[]
}
export interface Schedule {
  Plan: Plan
  Tasks: Task[]
}
export interface Mark extends Entity {
  TaskID: string
  Kind: string
  Quote: string
  Note: string
  Position: number
}
export interface Citation {
  DocumentID: string
  Name: string
  Heading: string
  Version: number
  Number: number
  Page: number
  Excerpt: string
}
export interface Message extends Entity {
  ThreadID: string
  Topic: string
  Scope: string
  Question: string
  Answer: string
  Feedback: string
  Favorite: boolean
  Interrupted: boolean
  InterruptionReason?: string
  Sources: Citation[]
}
export interface Question {
  ID: string
  Kind: string
  Prompt: string
  Concept: string
  Explanation: string
  Quote: string
  Source: number
  Options: string[]
  Correct: number[]
  Invalid: boolean
  Favorite: boolean
  Pending: boolean
  Feedback: string
}
export interface Paper extends Entity {
  TaskID: string
  CourseID: string
  DocumentID: string
  Title: string
  Difficulty: string
  Status: string
  Threshold: number
  Attempt: number
  Right: number
  Total: number
  Version: number
  Practice: boolean
  Passed: boolean
  Score: number
  Questions: Question[]
  Answers: Record<string, number[]>
  Revisions: { At: string; Score: number; Reason: string }[]
}
export interface Generation extends Entity {
  TaskID?: string
  ScopeID: string
  TaskType: 'course' | 'paper'
  Status: string
  ResultID: string
  Problem: string
}
export interface Workspace {
  UserID: string
  Username: string
  RegisteredAt: string
  Generations: Generation[]
  Email: string
  Profile: Profile
  Models: Model[]
  ModelPrices: ModelPrice[]
  Usage: Usage[]
  Libraries: Library[]
  Documents: Material[]
  Courses: Course[]
  Plans: Plan[]
  Tasks: Task[]
  Marks: Mark[]
  Messages: Message[]
  Papers: Paper[]
}
