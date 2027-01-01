import { useCallback, useEffect, useState } from 'react'
import { archiveProject, getDashboard, messageOf, restoreProject, type Dashboard, type Item, type Project, type ProjectNumbers } from './api'
import { ago, longDate } from './dates'
import { clock, spent } from './effort'
import { Lamp } from './items'
import { PERIODS, useScope, type Scope } from './numbers'
import { PixelText, Score } from './pixels'
import { ProjectDialog } from './ProjectDialog'
import { Warning } from './project'
import { Link, setQuery } from './router'

/** The main dashboard: every project on one screen. */
export function HomePage() {
  const scope = useScope()
  const { period, archived } = scope
  const [board, setBoard] = useState<Dashboard | null>(null) // null until it is loaded
  const [problem, setProblem] = useState('')
  const [dialog, setDialog] = useState<'closed' | 'add' | Project>('closed')

  const load = useCallback(async () => {
    try {
      setBoard(await getDashboard({ period, archived }))
      setProblem('')
    } catch (error) {
      setProblem(messageOf(error))
    }
  }, [period, archived])
  useEffect(() => void load(), [load])
  useEffect(() => { document.title = 'track-my-builds' }, [])

  // N opens "Add project", unless something is being typed.
  const ready = board !== null && dialog === 'closed'
  useEffect(() => {
    if (!ready) return
    const onKey = (event: KeyboardEvent) => {
      const typing = (event.target as HTMLElement).closest('input:not([type=checkbox]), select')
      if (typing || event.key.toLowerCase() !== 'n' || event.ctrlKey || event.metaKey || event.altKey) return
      event.preventDefault()
      setDialog('add')
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [ready])

  async function change(action: Promise<Project>) {
    try {
      await action
      await load()
    } catch (error) {
      setProblem(messageOf(error))
    }
  }

  const addButton = (label: string) => <button className="main-button" onClick={() => setDialog('add')}>{label}</button>
  const empty = board?.projects.length === 0
  return (
    <>
      <header>
        <h1><PixelText text="track-my-builds" /></h1>
        {board && !empty && addButton('Add project')}
      </header>

      <main>
        {problem && <Warning text={problem} action="Try again" onAction={load} />}
        {!board && !problem && <p>Loading your projects…</p>}

        {board && (!empty || board.archived > 0) && (
          <div className="row scope">
            <div className="switch" role="group" aria-label="Features and time in">
              {PERIODS.map(({ value, name }) => (
                <button key={value} aria-pressed={period === value} onClick={() => setQuery({ period: value === 'all' ? '' : value })}>{name}</button>
              ))}
            </div>
            {board.archived > 0 && (
              <label className="check">
                <input type="checkbox" checked={archived} onChange={(event) => setQuery({ archived: event.target.checked ? '1' : '' })} />
                Include archived ({board.archived})
              </label>
            )}
          </div>
        )}

        {board && empty && (
          <section className="panel empty">
            <h2><PixelText text={board.archived ? 'No active projects' : 'No projects yet'} size={4} /></h2>
            <p>Plan what you are building, record what happens, and see where your time goes.</p>
            {addButton(board.archived ? 'Add project' : 'Add your first project')}
          </section>
        )}

        {board && !empty && (
          <>
            <Totals board={board} scope={scope} />
            <Next items={board.next} />
            <h2 className="section" id="projects"><PixelText text="Projects" /></h2>
            <ul className="projects">
              {[...board.projects.filter((p) => !p.archived), ...board.projects.filter((p) => p.archived)].map((p) => (
                <ProjectPanel key={p.key} project={p} scope={scope} onEdit={() => setDialog(p)} onArchive={() => change(p.archived ? restoreProject(p.key) : archiveProject(p.key))} />
              ))}
            </ul>
          </>
        )}
      </main>

      <footer><kbd>N</kbd> Add project</footer>

      {dialog !== 'closed' && (
        <ProjectDialog
          project={dialog === 'add' ? undefined : dialog}
          onClose={() => setDialog('closed')}
          onSaved={() => {
            setDialog('closed')
            load()
          }}
        />
      )}
    </>
  )
}

function Totals({ board, scope }: { board: Dashboard; scope: Scope }) {
  const { total, projects } = board
  const active = projects.filter((p) => !p.archived).length
  return (
    <div className="scoreboard">
      <Score to="#projects" value={two(active)} label={active === 1 ? 'Active project' : 'Active projects'} detail={projects.length > active ? `plus ${projects.length - active} archived` : 'listed below'} />
      <Score to={scope.behind('features')} value={two(total.featuresDelivered)} label={total.featuresDelivered === 1 ? 'Feature delivered' : 'Features delivered'} detail={scope.words} />
      {/* My time and the agent's are never added together. */}
      <Score to={scope.behind('effort')} value={hours(total.myMinutes)} label="My time" detail={`agent ${clock(total.agentMinutes)}, ${scope.words}`} />
      <Score to={scope.behind('blocked')} value={two(total.blocked)} label={total.blocked === 1 ? 'Blocked item' : 'Blocked items'} detail="right now" />
    </div>
  )
}

const two = (count: number) => String(count).padStart(2, '0')
/** Minutes, short enough for the scoreboard. Opening it gives the exact time. */
const hours = (minutes: number) => (minutes < 6000 ? clock(minutes) : `${Math.round(minutes / 60)}h`)

function Next({ items }: { items: Item[] }) {
  return (
    <section className="panel next" aria-label="Pick up next">
      <h2><PixelText text="Pick up next" /></h2>
      {items.length === 0 && <p className="hint">Nothing is in progress or ready. Open a project and move a task to Ready.</p>}
      <ol>
        {items.map((item) => (
          <li key={item.id}>
            <Lamp status={item.status} />
            <span><Link to={`/i/${item.id}`}>{item.title}</Link> <span className="hint small">{item.id}{item.priority !== 'medium' && `, ${item.priority}`}</span></span>
          </li>
        ))}
      </ol>
    </section>
  )
}

type PanelProps = { project: ProjectNumbers; scope: Scope; onEdit: () => void; onArchive: () => void }

function ProjectPanel({ project: p, scope, onEdit, onArchive }: PanelProps) {
  const { numbers: n } = p
  const during = scope.period === 'all' ? '' : ` ${scope.words}`
  return (
    <li className="panel">
      <div className="row">
        <PixelText text={p.key} size={4} />
        <span className="hint">{p.archived ? 'archived' : `active ${ago(p.lastActivity)}`}</span>
      </div>
      <h3><Link to={`/p/${p.key}`}>{p.name}</Link></h3>
      {p.description && <p>{p.description}</p>}
      {p.featuresTotal > 0 ? (
        <div>
          <p><Link to={`/p/${p.key}?show=feature`}>{p.featuresDone} of {p.featuresTotal} features</Link>{during && <Link to={scope.behind('features', p.key)} className="aside">{n.featuresDelivered}{during}</Link>}</p>
          <div className="meter" aria-hidden="true"><div style={{ width: `${(100 * p.featuresDone) / p.featuresTotal}%` }} /></div>
        </div>
      ) : <p className="hint">No features planned yet</p>}
      <p>
        {spent(n) ? <Link to={scope.behind('effort', p.key)}>{spent(n)}{during}</Link> : <span className="hint">No time logged{during}</span>}
      </p>
      {n.blocked > 0 && <p><Link to={scope.behind('blocked', p.key)} className="tag blocked">{n.blocked} blocked</Link></p>}
      {p.targetDate && <p className="hint">Target {longDate(p.targetDate)}</p>}
      <div className="buttons">
        <button className="quiet-button" onClick={onEdit} aria-label={`Edit ${p.name}`}>Edit</button>
        <button className="quiet-button" onClick={onArchive} aria-label={`${p.archived ? 'Bring back' : 'Archive'} ${p.name}`}>{p.archived ? 'Bring back' : 'Archive'}</button>
      </div>
    </li>
  )
}
