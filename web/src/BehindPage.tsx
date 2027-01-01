import { useEffect, useState } from 'react'
import { getCounted, messageOf, type Counted, type NumberName } from './api'
import { exactly } from './dates'
import { clock, spent } from './effort'
import { Lamp } from './items'
import { useScope } from './numbers'
import { PixelText } from './pixels'
import { Warning } from './project'
import { go, goBack, Link } from './router'

const TITLES: Record<NumberName, string> = { features: 'Features delivered', effort: 'Time spent', blocked: 'Blocked items', bugs: 'Open bugs' }
const isNumber = (name: string): name is NumberName => name in TITLES

/** The items that a number on the dashboard counts. */
export function BehindPage({ name }: { name: string }) {
  const { period, words, archived, project, home } = useScope()
  const [list, setList] = useState<Counted[] | null>(null)
  const [problem, setProblem] = useState('')
  const title = isNumber(name) ? TITLES[name] : ''

  useEffect(() => {
    document.title = title || 'track-my-builds'
    if (!isNumber(name)) return
    getCounted(name, { period, archived, project }).then(setList, (error) => setProblem(messageOf(error)))
  }, [name, title, period, archived, project])
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => { if (event.key === 'Escape') goBack(home) }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [home])

  if (!title) return <main><p>There is no number here. <Link to="/">Go to all projects</Link></p></main>
  const now = name === 'blocked' || name === 'bugs' // whatever the period
  const sum = (of: 'myMinutes' | 'agentMinutes') => (list ?? []).reduce((total, c) => total + c[of], 0)
  return (
    <>
      <main>
        <nav className="crumbs" aria-label="You are here"><Link to={home}>All projects</Link>{project && <> / <Link to={`/p/${project}`}>{project}</Link></>}</nav>
        <h1><PixelText text={title} /></h1>
        {problem && <Warning text={problem} action="Back" onAction={() => go(home)} />}
        {!list && !problem && <p>Loading…</p>}
        {list && (
          <>
            <p className="behind-total">
              {name === 'effort' ? `Me ${clock(sum('myMinutes'))}, agent ${clock(sum('agentMinutes'))}` : list.length}
              <span className="hint">, {now ? 'right now' : words}{project ? `, in ${project}` : archived ? ', with archived projects' : ''}</span>
            </p>
            {list.length > 0 && (
              <ul className="panel behind">
                {list.map((c) => (
                  <li key={c.id}>
                    <span className="hint">{c.id}</span>
                    <span>
                      <Link to={`/i/${c.id}`}>{c.title}</Link>
                      {c.reason && <span className="written why">{c.reason}</span>}
                    </span>
                    {name === 'effort' ? <span>{spent(c)}</span> : <span className="hint">{name === 'blocked' && 'since '}{name === 'bugs' && 'reported '}{exactly(c.at)}</span>}
                    {name !== 'features' && <Lamp status={c.status} />}
                  </li>
                ))}
              </ul>
            )}
          </>
        )}
      </main>
      <footer><kbd>Esc</kbd> Back</footer>
    </>
  )
}
