import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
import { getPlan, getProjectNumbers, messageOf, type Plan, type Project, type ProjectDashboard } from './api'
import { longDate } from './dates'
import { clock, spent } from './effort'
import { hours, two } from './numbers'
import { PixelText, Score } from './pixels'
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

/** Loads the numbers of a project's dashboard. Call `reload` after a change. */
export function useNumbers(projectKey: string) {
  const [numbers, setNumbers] = useState<ProjectDashboard | null>(null)
  const [problem, setProblem] = useState('')
  const latest = useRef(0) // so that a slow, older answer can't replace a newer one
  const reload = useCallback(async () => {
    const turn = ++latest.current
    try {
      const fresh = await getProjectNumbers(projectKey)
      if (turn !== latest.current) return
      setNumbers(fresh)
      setProblem('')
    } catch (error) {
      if (turn === latest.current) setProblem(messageOf(error))
    }
  }, [projectKey])
  useEffect(() => void reload(), [reload])
  return { numbers, problem, reload }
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

const PAGES = { board: 'Board', progress: 'Progress', plan: 'Plan', decisions: 'Decisions', commits: 'Commits' }
type Page = keyof typeof PAGES
/** The dashboard's two pages pass `numbers`, which is null until they are loaded. */
type HeadProps = { projectKey: string; project?: Project; page: Page; numbers?: ProjectDashboard | null; children?: ReactNode }

export function ProjectHead({ projectKey, project, page, numbers, children }: HeadProps) {
  useEffect(() => { document.title = `${projectKey} ${page}` }, [projectKey, page])
  useEffect(() => sessionStorage.setItem(viewName(projectKey), location.pathname + location.search))
  return (
    <>
      <nav className="crumbs" aria-label="You are here"><Link to="/">All projects</Link> / <span>{projectKey}</span></nav>
      <h1><PixelText text={projectKey} size={4} /></h1>
      <p className="project-name">
        {project?.name}
        {numbers === undefined
          ? project && spent(project) && <span className="hint">, time spent: {spent(project)}</span>
          : numbers && <>, <Link to={`/p/${projectKey}/commits`}>{numbers.commits} {numbers.commits === 1 ? 'commit' : 'commits'}</Link></>}
      </p>
      {numbers !== undefined && <ProjectScores projectKey={projectKey} targetDate={project?.targetDate} numbers={numbers} />}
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

/** Dashes hold the places until the numbers are loaded, so that nothing moves. */
function ProjectScores({ projectKey, targetDate, numbers: n }: { projectKey: string; targetDate?: string; numbers: ProjectDashboard | null }) {
  const behind = (number: string) => `/behind/${number}?project=${projectKey}`
  return (
    <div className="scoreboard project-scores">
      <Score to={behind('features')} value={n ? `${n.featuresDone}/${n.featuresTotal}` : '--'} label="Features delivered" detail={targetDate ? `target ${longDate(targetDate)}` : 'no target date'} />
      <Score to={behind('effort')} value={n ? hours(n.myMinutes) : '--'} label="My time" detail={n ? `agent ${clock(n.agentMinutes)}` : 'agent'} />
      <Score to={behind('bugs')} value={n ? two(n.openBugs) : '--'} label={n?.openBugs === 1 ? 'Open bug' : 'Open bugs'} detail="right now" />
      <Score to={behind('blocked')} value={n ? two(n.blocked) : '--'} label={n?.blocked === 1 ? 'Blocked item' : 'Blocked items'} detail="right now" />
    </div>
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
