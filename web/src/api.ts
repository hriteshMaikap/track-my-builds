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
