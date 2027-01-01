import { useCallback, useEffect, useState } from 'react'
import { listDecisions, messageOf, type Decision } from './api'
import { DecisionCard, DecisionDialog, type Writing } from './decisions'
import { ProjectHead, usePlan, Warning } from './project'
import { setQuery, useQuery } from './router'

/** All of a project's decisions, with a search. */
export function DecisionsPage({ projectKey }: { projectKey: string }) {
  const { plan } = usePlan(projectKey) // for the project's name
  const [decisions, setDecisions] = useState<Decision[] | null>(null)
  const [problem, setProblem] = useState('')
  const [writing, setWriting] = useState<Writing | null>(null)
  const search = useQuery().get('q') ?? ''

  const load = useCallback(async () => {
    try {
      setDecisions(await listDecisions(projectKey))
      setProblem('')
    } catch (error) {
      setProblem(messageOf(error))
    }
  }, [projectKey])
  useEffect(() => void load(), [load])

  const found = (decisions ?? []).filter((d) => matches(d, search))
  return (
    <>
      <main>
        <ProjectHead projectKey={projectKey} project={plan?.project} page="decisions">
          {decisions && decisions.length > 0 && <button className="main-button" onClick={() => setWriting({})}>Record a decision</button>}
        </ProjectHead>
        {problem && <Warning text={problem} action="Try again" onAction={load} />}
        {!decisions && !problem && <p>Loading the decisions…</p>}

        {decisions?.length === 0 && (
          <section className="panel empty">
            <p>No decisions yet. Record what you choose and why, so you don't have to work it out again later.</p>
            <button className="main-button" onClick={() => setWriting({})}>Record a decision</button>
          </section>
        )}

        {decisions && decisions.length > 0 && (
          <>
            <input
              className="field search"
              type="search"
              aria-label="Search the decisions"
              placeholder="Search for a word, a number such as D3, or an item"
              value={search}
              onChange={(event) => setQuery({ q: event.target.value })}
            />
            <p className="hint" role="status">{search ? `${found.length} of ${decisions.length} decisions` : `${decisions.length} ${decisions.length === 1 ? 'decision' : 'decisions'}, newest first`}</p>
            <ul className="decision-list">
              {found.map((d) => (
                <li key={d.number} className="panel">
                  <DecisionCard projectKey={projectKey} decision={d} showItem onEdit={() => setWriting({ edit: d })} onReplace={() => setWriting({ replace: d })} />
                </li>
              ))}
            </ul>
          </>
        )}
      </main>

      {writing && (
        <DecisionDialog
          {...writing}
          projectKey={projectKey}
          onClose={() => setWriting(null)}
          onSaved={() => {
            setWriting(null)
            load()
          }}
        />
      )}
    </>
  )
}

/** True if every word is somewhere in the decision. D3 finds only D3, not D31. */
function matches(d: Decision, search: string): boolean {
  const text = [d.title, d.why, d.result, d.checked, d.considered, d.wouldChange].join(' ').toLowerCase()
  return search.toLowerCase().split(/\s+/).filter(Boolean).every((word) =>
    /^d\d+$/.test(word) ? word === `d${d.number}` : text.includes(word) || d.item.toLowerCase() === word)
}
