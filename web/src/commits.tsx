import { useCallback, useEffect, useState } from 'react'
import { linkCommit, listItemCommits, messageOf, refreshCommits, unlinkCommit, type Commit, type CommitList, type Item, type ItemDetail } from './api'
import { exactly } from './dates'
import { FormDialog } from './FormDialog'
import { PixelText } from './pixels'
import { Link } from './router'

const SHOWN = 5 // commits on an item before "Show more"

/**
 * Loads commits, then reads what is new in the repo and loads them again if
 * anything is. Coming back to this window does the same, because that is when
 * there is likely to be a new commit.
 */
export function useCommits(projectKey: string, get: () => Promise<CommitList>) {
  const [list, setList] = useState<CommitList | null>(null)
  const [problem, setProblem] = useState('')
  const [reading, setReading] = useState(false)

  const load = useCallback(async () => setList(await get()), [get])
  const refresh = useCallback(async () => {
    setReading(true)
    try {
      await load() // what is known already shows at once
      if ((await refreshCommits(projectKey)).changed) await load()
      setProblem('')
    } catch (error) {
      setProblem(messageOf(error))
    }
    setReading(false)
  }, [projectKey, load])

  useEffect(() => {
    void refresh()
    window.addEventListener('focus', refresh)
    return () => window.removeEventListener('focus', refresh)
  }, [refresh])

  /** Runs a change to a link, then shows the result or why it was refused. */
  async function change(action: Promise<unknown>) {
    try {
      await action
      await load()
      setProblem('')
    } catch (error) {
      setProblem(messageOf(error))
    }
  }
  return { list, problem, reading, refresh, change }
}

type CardProps = { commit: Commit; webPage: string; onLink?: () => void; onUnlink: (item: string) => void }

/** One commit: what it says, when, how big, and the items it is linked to. */
export function CommitCard({ commit: c, webPage, onLink, onUnlink }: CardProps) {
  const [title, ...rest] = c.message.split('\n')
  const more = rest.join('\n').trim()
  const short = c.sha.slice(0, 7)
  return (
    <article className="commit" aria-label={`Commit ${short}`}>
      <p><strong>{title || 'No message'}</strong></p>
      <p className="hint small">
        {c.pushed && webPage
          ? <a href={`${webPage}/commit/${c.sha}`} target="_blank" rel="noreferrer" aria-label={`${short} on GitHub`}>{short} ↗</a>
          : short}
        , {exactly(c.committedAt)}, +{c.additions} −{c.deletions} {c.additions + c.deletions === 1 ? 'line' : 'lines'}, {c.pushed ? 'pushed' : <span className="not-pushed">not pushed</span>}
      </p>
      {more && <details><summary>Rest of the message</summary><p className="written">{more}</p></details>}
      {c.items.length > 0 && (
        <ul className="links">
          {c.items.map((item) => (
            <li key={item.id}>
              <Link to={`/i/${item.id}`}>{item.id} {item.title}</Link>
              <button className="add-button" aria-label={`Unlink ${short} from ${item.id}`} onClick={() => onUnlink(item.id)}>Unlink</button>
            </li>
          ))}
        </ul>
      )}
      {onLink && <button className={c.items.length ? 'add-button' : 'quiet-button'} onClick={onLink} aria-label={`Link ${short} to an item`}>{c.items.length ? '+ Link another item' : 'Link to an item'}</button>}
    </article>
  )
}

/** The commits of an item and of everything inside it. */
export function CommitsPanel({ item, onChanged }: { item: ItemDetail; onChanged: () => void }) {
  const get = useCallback(() => listItemCommits(item.id), [item.id])
  const { list, problem, change } = useCommits(item.project, get)
  const [showAll, setShowAll] = useState(false)
  if (!list || (!list.repoPath && list.commits.length === 0)) return null // the project's Commits page explains how to begin

  const shown = showAll ? list.commits : list.commits.slice(0, SHOWN)
  return (
    <section className="panel" aria-label="Commits">
      <h2><PixelText text="Commits" /></h2>
      {problem && <p className="problem" role="alert">{problem}</p>}
      {list.commits.length === 0 && <p className="hint">None yet. Write {item.id} in a commit message and it shows up here.</p>}
      <ul className="commits">
        {shown.map((c) => (
          <li key={c.id}>
            <CommitCard commit={c} webPage={list.webPage} onUnlink={async (id) => { await change(unlinkCommit(c.id, id)); onChanged() }} />
          </li>
        ))}
      </ul>
      {list.commits.length > shown.length && <button className="add-button" onClick={() => setShowAll(true)}>Show {list.commits.length - shown.length} more</button>}
    </section>
  )
}

type DialogProps = { commit: Commit; items: Item[]; onSaved: () => void; onClose: () => void }

/** Asks which item a commit belongs to. Work in progress is offered first. */
export function LinkDialog({ commit, items, onSaved, onClose }: DialogProps) {
  const [search, setSearch] = useState('')
  const words = search.toLowerCase().split(/\s+/).filter(Boolean)
  const order = ['in_progress', 'in_review', 'ready', 'done', 'backlog', 'dropped']
  const isIt = (i: Item) => i.id === search.trim().toUpperCase()
  const found = items
    .filter((i) => (i.type === 'task' || i.type === 'bug' || words.length > 0) && !commit.items.some((linked) => linked.id === i.id))
    .filter((i) => words.every((word) => `${i.id} ${i.title}`.toLowerCase().includes(word)))
    .sort((a, b) => Number(isIt(b)) - Number(isIt(a)) || order.indexOf(a.status) - order.indexOf(b.status))
    .slice(0, 6)
  return (
    <FormDialog title="Link commit" button="Link" save={(typed) => linkCommit(commit.id, typed('chosen') || typed('item'))} onSaved={onSaved} onClose={onClose}>
      {(wrong) => (
        <>
          <p>{commit.message.split('\n')[0]}</p>
          <label>Which item? <input name="item" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Its ID, or a word in its title" autoComplete="off" {...wrong('item')} /><span className="hint">Enter links the first one below.</span></label>
          <ul className="choices">
            {/* A submit button sends its own value, so choosing is one click. */}
            {found.map((i) => <li key={i.id}><button name="chosen" value={i.id}><span className="hint">{i.id}</span> {i.title}</button></li>)}
          </ul>
        </>
      )}
    </FormDialog>
  )
}
