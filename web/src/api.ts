// Everything the screens ask the Go program for.

// Must match Project in internal/store/projects.go.
export type Project = {
  key: string
  name: string
  description: string
  repoPath: string
  targetDate: string
  archived: boolean
  lastActivity: string
  /** Time spent on everything in it. */
  myMinutes: number
  agentMinutes: number
}

export type ProjectInput = Pick<Project, 'key' | 'name' | 'description' | 'repoPath' | 'targetDate'>

/** A reply that says no. `field` names the input that has the mistake, if any. */
export class ApiError extends Error {
  field: string
  constructor(message: string, field = '') {
    super(message)
    this.field = field
  }
}

export const messageOf = (problem: unknown) => (problem instanceof ApiError ? problem.message : 'Something went wrong. Try again.')

async function ask<T>(method: string, path: string, body?: unknown): Promise<T> {
  let reply: Response
  try {
    reply = await fetch(path, {
      method,
      headers: body ? { 'Content-Type': 'application/json' } : undefined,
      body: body ? JSON.stringify(body) : undefined,
    })
  } catch {
    throw new ApiError("track-my-builds isn't running. Start it with start.sh and try again.")
  }
  const answer = await reply.json().catch(() => null)
  if (!reply.ok || answer === null) {
    throw new ApiError(answer?.error ?? "track-my-builds didn't answer properly. Check that it is running.", answer?.field)
  }
  return answer as T
}

export const addProject = (input: ProjectInput) => ask<Project>('POST', '/api/projects', input)
export const editProject = (key: string, input: ProjectInput) => ask<Project>('PUT', `/api/projects/${key}`, input)
export const archiveProject = (key: string) => ask<Project>('POST', `/api/projects/${key}/archive`)
export const restoreProject = (key: string) => ask<Project>('POST', `/api/projects/${key}/restore`)

export type ItemType = 'epic' | 'story' | 'feature' | 'task' | 'bug'
export type Status = 'backlog' | 'ready' | 'in_progress' | 'in_review' | 'done' | 'dropped'

// Must match Item and ItemDetail in internal/store/items.go.
export type Item = {
  id: string
  project: string
  type: ItemType
  parent: string
  title: string
  description: string
  doneWhen: string
  status: Status
  priority: string
  size: string
  severity: string
  tags: string[]
  criteriaMet: number
  criteriaTotal: number
  /** How many blockers are open. */
  blocked: number
  /** Time spent on it and everything below it. */
  myMinutes: number
  agentMinutes: number
}
export type ItemDetail = Item & { criteria: { id: number; text: string; met: boolean }[]; blockers: Blocker[]; effort: Effort[]; path: Item[]; children: Item[] }
export type Plan = { project: Project; items: Item[] }

/** Only the fields that are sent change. */
export type ItemChange = Partial<Pick<Item, 'title' | 'description' | 'doneWhen' | 'status' | 'priority' | 'size' | 'severity' | 'tags'>>

export const getPlan = (key: string) => ask<Plan>('GET', `/api/projects/${key}/plan`)
export const addItem = (key: string, item: Pick<Item, 'type' | 'parent' | 'title'>) => ask<Item>('POST', `/api/projects/${key}/items`, item)
export const getItem = (id: string) => ask<ItemDetail>('GET', `/api/items/${id}`)
export const changeItem = (id: string, change: ItemChange) => ask<ItemDetail>('PATCH', `/api/items/${id}`, change)
/** Without a parent it stays where it is. Without `before` it goes last. */
export const moveItem = (id: string, to: { parent?: string; before?: string }) => ask<ItemDetail>('POST', `/api/items/${id}/move`, to)
export const addCriterion = (id: string, text: string) => ask<ItemDetail>('POST', `/api/items/${id}/criteria`, { text })
export const tickCriterion = (id: string, criterion: number, met: boolean) => ask<ItemDetail>('PATCH', `/api/items/${id}/criteria/${criterion}`, { met })
export const removeCriterion = (id: string, criterion: number) => ask<ItemDetail>('DELETE', `/api/items/${id}/criteria/${criterion}`)
export const listTags = () => ask<string[]>('GET', '/api/tags')

// The record. Must match comments.go, decisions.go, blockers.go, effort.go and timeline.go in internal/store.
export type Effort = { id: number; who: string; minutes: number; workedOn: string; note: string }
/** As typed: the time is text such as "1h 30m". */
export type EffortText = { who: string; time: string; workedOn: string; note: string }
export type Blocker = {
  id: number
  kind: string
  reason: string
  causedBy: string
  causedByStatus: Status
  openedAt: string
  /** Empty while it is open. */
  resolvedAt: string
  resolution: string
  openMinutes: number
}
export type Comment = { id: number; author: string; body: string; createdAt: string; editedAt: string }
export type Decision = {
  number: number
  item: string
  title: string
  why: string
  decidedBy: string
  decidedOn: string
  result: string
  checked: string
  considered: string
  wouldChange: string
  /** The number of the decision it replaces, and of the one that replaced it. 0 is none. */
  replaces: number
  replacedBy: number
}
export type Change = { actor: string; subject: string; action: string; field: string; before: string; after: string; about: string }
/** Has one of the four. `resolved` is for a blocker: resolved here, not raised. */
export type Entry = { id: number; at: string; comment?: Comment; decision?: Decision; blocker?: Blocker; resolved: boolean; change?: Change }
// Must match commits.go in internal/store and internal/server.
export type Commit = {
  id: number
  sha: string
  message: string
  committedAt: string
  additions: number
  deletions: number
  pushed: boolean
  items: { id: string; title: string }[]
}
/** `webPage` is the repo on GitHub. Both texts are empty if there is none. */
export type CommitList = { repoPath: string; webPage: string; commits: Commit[] }

export const listCommits = (key: string) => ask<CommitList>('GET', `/api/projects/${key}/commits`)
export const listItemCommits = (id: string) => ask<CommitList>('GET', `/api/items/${id}/commits`)
/** Reads what is new in the repo. */
export const refreshCommits = (key: string) => ask<{ changed: boolean }>('POST', `/api/projects/${key}/commits/refresh`)
export const linkCommit = (commit: number, item: string) => ask<{ linked: boolean }>('POST', `/api/commits/${commit}/items`, { item })
export const unlinkCommit = (commit: number, item: string) => ask<{ linked: boolean }>('DELETE', `/api/commits/${commit}/items/${item}`)

// The dashboard. Must match internal/store/dashboard.go.
export type NumberName = 'features' | 'effort' | 'blocked' | 'bugs'
export type Numbers = { featuresDelivered: number; myMinutes: number; agentMinutes: number; blocked: number }
/** `numbers` are of the chosen period, and the two feature counts of all time. */
export type ProjectNumbers = Project & { numbers: Numbers; featuresDone: number; featuresTotal: number }
export type Dashboard = { since: string; total: Numbers; projects: ProjectNumbers[]; archived: number; next: Item[] }
/** An item that a number counts. `at` is when it was delivered, blocked or reported. */
export type Counted = {
  id: string
  title: string
  type: ItemType
  status: Status
  project: string
  at: string
  myMinutes: number
  agentMinutes: number
  reason: string
}
type Asked = { period: string; archived: boolean; project?: string }

const asQuery = ({ period, archived, project = '' }: Asked) => new URLSearchParams({ period, project, archived: archived ? '1' : '' })
export const getDashboard = (asked: Asked) => ask<Dashboard>('GET', `/api/dashboard?${asQuery(asked)}`)
export const getCounted = (number: NumberName, asked: Asked) => ask<Counted[]>('GET', `/api/dashboard/${number}?${asQuery(asked)}`)

// One project's dashboard. Must match internal/store/project_numbers.go.
export type StoryEffort = { id: string; title: string; status: Status; myMinutes: number; agentMinutes: number }
/** The usual time of `tasks` finished tasks, once there are `needed`. */
export type SizeEffort = { size: string; tasks: number; needed: number; myMinutes: number; agentMinutes: number }
export type ProjectDashboard = {
  featuresDone: number
  featuresTotal: number
  myMinutes: number
  agentMinutes: number
  commits: number
  openBugs: number
  blocked: number
  stories: StoryEffort[]
  sizes: SizeEffort[]
}
export const getProjectNumbers = (key: string) => ask<ProjectDashboard>('GET', `/api/projects/${key}/numbers`)

// Must match internal/store/burndown.go.
export type BurndownDay = { day: string; left: number; added: number; reopened: number; finished: number; dropped: number }
export type Pace = { from: number; target: string; behind: number }
export type Burndown = { days: BurndownDay[]; pace: Pace | null }
/** Of the whole project, or of the story with this ID. */
export const getBurndown = (key: string, story: string) => ask<Burndown>('GET', `/api/projects/${key}/burndown${story && `?story=${encodeURIComponent(story)}`}`)

export type DecisionText = Omit<Decision, 'number' | 'item' | 'replaces' | 'replacedBy'>

export const getTimeline = (id: string) => ask<Entry[]>('GET', `/api/items/${id}/timeline`)
export const addComment = (id: string, author: string, body: string) => ask<Comment>('POST', `/api/items/${id}/comments`, { author, body })
export const editComment = (comment: number, body: string) => ask<Comment>('PATCH', `/api/comments/${comment}`, { body })
export const addBlocker = (id: string, kind: string, reason: string, causedBy: string) => ask<ItemDetail>('POST', `/api/items/${id}/blockers`, { kind, reason, causedBy })
export const resolveBlocker = (id: string, blocker: number, resolution: string) => ask<ItemDetail>('POST', `/api/items/${id}/blockers/${blocker}/resolve`, { resolution })
export const logEffort = (id: string, effort: EffortText) => ask<ItemDetail>('POST', `/api/items/${id}/effort`, effort)
export const correctEffort = (id: string, entry: number, effort: EffortText) => ask<ItemDetail>('PUT', `/api/items/${id}/effort/${entry}`, effort)
export const removeEffort = (id: string, entry: number) => ask<ItemDetail>('DELETE', `/api/items/${id}/effort/${entry}`)
export const listDecisions = (key: string) => ask<Decision[]>('GET', `/api/projects/${key}/decisions`)
export const addDecision = (key: string, decision: DecisionText & { item: string; replaces: number }) => ask<Decision>('POST', `/api/projects/${key}/decisions`, decision)
export const editDecision = (key: string, number: number, decision: DecisionText) => ask<Decision>('PUT', `/api/projects/${key}/decisions/${number}`, decision)
