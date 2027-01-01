import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
import { getPlan, messageOf, type Plan, type Project } from './api'
import { PixelText } from './pixels'
import { Link } from './router'

// What the board and the plan share: both show one project.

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

/** Where to go back to from an item: the board or the plan, as it was left. */
export const lastView = (projectKey: string) => sessionStorage.getItem(viewName(projectKey)) ?? `/p/${projectKey}`

type HeadProps = { projectKey: string; project?: Project; page: 'board' | 'plan'; children?: ReactNode }

export function ProjectHead({ projectKey, project, page, children }: HeadProps) {
  useEffect(() => { document.title = `${projectKey} ${page}` }, [projectKey, page])
  useEffect(() => sessionStorage.setItem(viewName(projectKey), location.pathname + location.search))
  const tab = (name: 'board' | 'plan', to: string) => (
    <Link to={to} className="tab" aria-current={page === name ? 'page' : undefined}>{name === 'board' ? 'Board' : 'Plan'}</Link>
  )
  return (
    <>
      <nav className="crumbs" aria-label="You are here"><Link to="/">All projects</Link> / <span>{projectKey}</span></nav>
      <h1><PixelText text={projectKey} size={4} /></h1>
      <p className="project-name">{project?.name}</p>
      <div className="row project-bar">
        <nav className="tabs" aria-label="Project pages">{tab('board', `/p/${projectKey}`)}{tab('plan', `/p/${projectKey}/plan`)}</nav>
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
