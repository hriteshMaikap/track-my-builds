import { useCallback, useEffect, useState } from 'react'
import { archiveProject, listProjects, messageOf, restoreProject, type Project } from './api'
import { PixelText, Score } from './pixels'
import { ProjectDialog } from './ProjectDialog'
import { Link } from './router'

/** The landing page: every project. */
export function HomePage() {
  const [projects, setProjects] = useState<Project[] | null>(null) // null until they are loaded
  const [problem, setProblem] = useState('')
  const [dialog, setDialog] = useState<'closed' | 'add' | Project>('closed')

  const load = useCallback(() => {
    setProblem('')
    listProjects().then(setProjects, (error) => setProblem(messageOf(error)))
  }, [])
  useEffect(load, [load])
  useEffect(() => { document.title = 'track-my-builds' }, [])

  // N opens "Add project", unless something is being typed.
  const ready = projects !== null && dialog === 'closed'
  useEffect(() => {
    if (!ready) return
    const onKey = (event: KeyboardEvent) => {
      if (event.key.toLowerCase() !== 'n' || event.ctrlKey || event.metaKey || event.altKey) return
      event.preventDefault()
      setDialog('add')
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [ready])

  /** Puts a changed project in the list, which stays ordered by activity. */
  function keep(changed: Project) {
    setProjects((all) =>
      [changed, ...(all ?? []).filter((p) => p.key !== changed.key)].sort((a, b) => b.lastActivity.localeCompare(a.lastActivity)),
    )
  }

  async function change(action: Promise<Project>) {
    setProblem('')
    try {
      keep(await action)
    } catch (error) {
      setProblem(messageOf(error))
    }
  }

  const active = projects?.filter((p) => !p.archived) ?? []
  const archived = projects?.filter((p) => p.archived) ?? []
  const addButton = (label: string) => (
    <button className="main-button" onClick={() => setDialog('add')}>{label}</button>
  )

  return (
    <>
      <header>
        <h1><PixelText text="track-my-builds" /></h1>
        {active.length > 0 && addButton('Add project')}
      </header>

      <main>
        {problem && (
          <div className="warning" role="alert">
            <span>{problem}</span>
            {projects === null && <button onClick={load}>Try again</button>}
          </div>
        )}
        {projects === null && !problem && <p>Loading your projects…</p>}

        {projects !== null && active.length === 0 && (
          <section className="panel empty">
            <h2><PixelText text={archived.length ? 'No active projects' : 'No projects yet'} size={4} /></h2>
            <p>Plan what you are building, record what happens, and see where your time goes.</p>
            {addButton(archived.length ? 'Add project' : 'Add your first project')}
          </section>
        )}

        {active.length > 0 && (
          <>
            <div className="scoreboard">
              <Score value={String(active.length).padStart(2, '0')} label={active.length === 1 ? 'Active project' : 'Active projects'} detail={archived.length ? `plus ${archived.length} archived` : 'none archived'} />
            </div>
            <h2 className="section"><PixelText text="Projects" /></h2>
            <ul className="projects">
              {active.map((p) => (
                <li key={p.key} className="panel">
                  <div className="row">
                    <PixelText text={p.key} size={4} />
                    <span className="hint">{ago(p.lastActivity)}</span>
                  </div>
                  <h3><Link to={`/p/${p.key}/plan`}>{p.name}</Link></h3>
                  {p.description && <p>{p.description}</p>}
                  <p className="hint">{p.targetDate ? `Target ${longDate(p.targetDate)}` : 'No target date'}</p>
                  <div className="buttons">
                    <button className="quiet-button" onClick={() => setDialog(p)} aria-label={`Edit ${p.name}`}>Edit</button>
                    <button className="quiet-button" onClick={() => change(archiveProject(p.key))} aria-label={`Archive ${p.name}`}>Archive</button>
                  </div>
                </li>
              ))}
            </ul>
          </>
        )}

        {archived.length > 0 && (
          <details className="panel">
            <summary>Archived projects ({archived.length})</summary>
            <ul>
              {archived.map((p) => (
                <li key={p.key} className="row archived">
                  <span>{p.key} {p.name}</span>
                  <button className="quiet-button" onClick={() => change(restoreProject(p.key))} aria-label={`Bring back ${p.name}`}>Bring back</button>
                </li>
              ))}
            </ul>
          </details>
        )}
      </main>

      <footer><kbd>N</kbd> Add project</footer>

      {dialog !== 'closed' && (
        <ProjectDialog
          project={dialog === 'add' ? undefined : dialog}
          onClose={() => setDialog('closed')}
          onSaved={(saved) => {
            keep(saved)
            setDialog('closed')
          }}
        />
      )}
    </>
  )
}

/** A moment as "today", "yesterday" or "5 days ago", counted in local days. */
function ago(moment: string): string {
  const midnight = (date: Date) => new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()
  const days = Math.round((midnight(new Date()) - midnight(new Date(moment))) / 86_400_000)
  return days <= 0 ? 'today' : days === 1 ? 'yesterday' : `${days} days ago`
}

/** "2027-03-31" as "31 March 2027". */
function longDate(day: string): string {
  return new Date(`${day}T00:00`).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric' })
}
