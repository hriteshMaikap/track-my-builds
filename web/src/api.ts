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

export const listProjects = () => ask<Project[]>('GET', '/api/projects')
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
}
export type ItemDetail = Item & { criteria: { id: number; text: string; met: boolean }[]; path: Item[]; children: Item[] }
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
