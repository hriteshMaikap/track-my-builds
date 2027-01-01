import { useCallback, useState } from 'react'
import { listCommits, unlinkCommit, type Commit } from './api'
import { CommitCard, LinkDialog, useCommits } from './commits'
import { ProjectDialog } from './ProjectDialog'
import { ProjectHead, usePlan, Warning } from './project'
import { setQuery, useQuery } from './router'

const SHOWN = 30 // commits before "Show more"

/** A project's commits, and the ones that aren't linked to any item. */
export function CommitsPage({ projectKey }: { projectKey: string }) {
  const { plan, load: loadPlan } = usePlan(projectKey)
  const get = useCallback(() => listCommits(projectKey), [projectKey])
  const { list, problem, reading, refresh, change } = useCommits(projectKey, get)
  const [linking, setLinking] = useState<Commit | null>(null)
  const [editing, setEditing] = useState(false)
  const [showAll, setShowAll] = useState(false)
  const onlyLoose = useQuery().get('show') === 'unlinked'

  const loose = (list?.commits ?? []).filter((c) => c.items.length === 0)
  const chosen = onlyLoose ? loose : list?.commits ?? []
  const shown = showAll ? chosen : chosen.slice(0, SHOWN)
  const noRepo = list && !list.repoPath
  return (
    <>
      <main>
        <ProjectHead projectKey={projectKey} project={plan?.project} page="commits">
          {list && !noRepo && (
            <div className="board-tools">
              <div className="switch" role="group" aria-label="What to show">
                <button aria-pressed={!onlyLoose} onClick={() => setQuery({ show: '' })}>All {list.commits.length}</button>
                <button aria-pressed={onlyLoose} onClick={() => setQuery({ show: 'unlinked' })}>Not linked {loose.length}</button>
              </div>
              <button className="quiet-button" onClick={refresh}>Refresh</button>
            </div>
          )}
        </ProjectHead>
        {problem && <Warning text={problem} action={list ? 'Change the folder' : 'Try again'} onAction={list && plan ? () => setEditing(true) : refresh} />}
        {!list && !problem && <p>Loading the commits…</p>}

        {noRepo && (
          <section className="panel empty">
            <p>Connect this project to its repo folder on this computer to see its commits next to the work they belong to.</p>
            <button className="main-button" disabled={!plan} onClick={() => setEditing(true)}>Connect a repo</button>
          </section>
        )}
        {list && !noRepo && chosen.length === 0 && !problem && (
          <section className="panel empty">
            <p>{reading ? 'Reading the repo…' : list.commits.length === 0 ? 'This repo has no commits yet.' : 'Every commit is linked to an item.'}</p>
          </section>
        )}

        {chosen.length > 0 && (
          <>
            <p className="hint">Write an ID such as {projectKey}-12 in a commit message, and the commit is linked to that item.</p>
            <ul className="commit-list">
              {shown.map((c) => (
                <li key={c.id} className="panel">
                  <CommitCard commit={c} webPage={list!.webPage} onLink={() => setLinking(c)} onUnlink={(item) => change(unlinkCommit(c.id, item))} />
                </li>
              ))}
            </ul>
            {chosen.length > shown.length && <button className="add-button" onClick={() => setShowAll(true)}>Show {chosen.length - shown.length} more</button>}
          </>
        )}
      </main>

      {linking && plan && (
        <LinkDialog commit={linking} items={plan.items} onClose={() => setLinking(null)} onSaved={() => { setLinking(null); refresh() }} />
      )}
      {editing && plan && (
        <ProjectDialog project={plan.project} onClose={() => setEditing(false)} onSaved={() => { setEditing(false); loadPlan(); refresh() }} />
      )}
    </>
  )
}
