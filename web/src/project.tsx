import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
import { getPlan, messageOf, type Plan, type Project } from './api'
import { spent } from './effort'
import { PixelText } from './pixels'
import { Link } from './router'

// What a project's pages share.

/** Loads a project with everything in it. */
export function usePlan(projectKey: string) {
  const [plan, setPlan] = useState<Plan | null>(null)
  const [problem, setProblem] = useState('')
  const load = useCallback(async () => {
    try {
      setPlan(await getPlan(projectKey))
      return true
    } catch (error) {
      setProblem(messageOf(error))
      return false
    }
  }, [projectKey])
  useEffect(() => void load(), [load])
  return { plan, setPlan, problem, setProblem, load }
}

/** Focuses the element with data-row=id once the screen is up to date. */
export function useFocusNext() {
  const area = useRef<HTMLDivElement>(null)
  const next = useRef('')
  useEffect(() => {
    if (!next.current) return
    area.current?.querySelector<HTMLElement>(`[data-row="${next.current}"]`)?.focus()
    next.current = ''
  })
  return { area, focusNext: (id: string) => { next.current = id } }
}

const viewName = (projectKey: string) => `view-${projectKey}`

/** Where to go back to from an item: the project page it was left on. */
export const lastView = (projectKey: string) => sessionStorage.getItem(viewName(projectKey)) ?? `/p/${projectKey}`

const PAGES = { board: 'Board', plan: 'Plan', decisions: 'Decisions', commits: 'Commits' }
type Page = keyof typeof PAGES
type HeadProps = { projectKey: string; project?: Project; page: Page; children?: ReactNode }

export function ProjectHead({ projectKey, project, page, children }: HeadProps) {
  useEffect(() => { document.title = `${projectKey} ${page}` }, [projectKey, page])
  useEffect(() => sessionStorage.setItem(viewName(projectKey), location.pathname + location.search))
  return (
    <>
      <nav className="crumbs" aria-label="You are here"><Link to="/">All projects</Link> / <span>{projectKey}</span></nav>
      <h1><PixelText text={projectKey} size={4} /></h1>
      <p className="project-name">{project?.name}{project && spent(project) && <span className="hint">, time spent: {spent(project)}</span>}</p>
      <div className="row project-bar">
        <nav className="tabs" aria-label="Project pages">
          {(Object.keys(PAGES) as Page[]).map((name) => (
            <Link key={name} to={`/p/${projectKey}${name === 'board' ? '' : `/${name}`}`} className="tab" aria-current={page === name ? 'page' : undefined}>{PAGES[name]}</Link>
          ))}
        </nav>
        {children}
      </div>
    </>
  )
}

/** A problem, with one thing to do about it. */
export function Warning({ text, action, onAction }: { text: string; action: string; onAction: () => void }) {
  return (
    <div className="warning" role="alert">
      <span>{text}</span>
      <button onClick={onAction}>{action}</button>
    </div>
  )
}
