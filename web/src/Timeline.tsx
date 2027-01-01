import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { addComment, editComment, getTimeline, messageOf, type Change, type Comment, type Entry, type ItemDetail, type Status } from './api'
import { BlockerText } from './blockers'
import { exactly, lasted } from './dates'
import { DecisionCard, DecisionDialog, type Writing } from './decisions'
import { sendOnCtrlEnter, STATUS_NAMES } from './items'
import { PixelText } from './pixels'

const SHOWN = 12 // entries before "Show more"
const WHO: Record<string, string> = { me: 'Me', agent: 'Agent' }

/** Everything that happened to an item, newest first, with a place to add to it. */
export function Timeline({ item }: { item: ItemDetail }) {
  const [entries, setEntries] = useState<Entry[] | null>(null)
  const [problem, setProblem] = useState('')
  const [showChanges, setShowChanges] = useState(true)
  const [showAll, setShowAll] = useState(false)
  const [writing, setWriting] = useState<Writing | null>(null)

  const load = useCallback(async () => {
    try {
      setEntries(await getTimeline(item.id))
      setProblem('')
    } catch (error) {
      setProblem(messageOf(error))
    }
  }, [item.id])
  useEffect(() => void load(), [load, item]) // every change to the item adds to its history

  async function comment(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const typed = new FormData(form)
    try {
      await addComment(item.id, String(typed.get('author')), String(typed.get('body')))
      form.reset()
      await load()
    } catch (error) {
      setProblem(messageOf(error)) // what was typed is still there
    }
  }

  const chosen = (entries ?? []).filter((entry) => showChanges || !entry.change)
  const shown = showAll ? chosen : chosen.slice(0, SHOWN)
  return (
    <section className="panel">
      <div className="row">
        <h2><PixelText text="Timeline" /></h2>
        <label className="check">
          <input type="checkbox" checked={showChanges} onChange={(event) => setShowChanges(event.target.checked)} />
          Show changes
        </label>
      </div>

      <form className="comment-form" onSubmit={comment}>
        <textarea className="field" name="body" rows={2} aria-label="Write a comment" placeholder="Write a comment" onKeyDown={sendOnCtrlEnter} />
        <div className="buttons">
          <select className="field" name="author" aria-label="Comment by">
            <option value="me">By me</option>
            <option value="agent">By the agent</option>
          </select>
          <button className="main-button">Add comment</button>
          <button type="button" className="quiet-button" onClick={() => setWriting({})}>Record a decision</button>
        </div>
      </form>
      {problem && <p className="problem" role="alert">{problem}</p>}

      {entries && chosen.length === 0 && <p className="hint">No comments, decisions or blockers yet.</p>}
      <ol className="timeline">
        {shown.map((entry) => (
          <li key={entry.id} className={entry.change ? 'change' : ''}>
            {entry.comment && <CommentEntry comment={entry.comment} onSaved={load} />}
            {entry.decision && (
              <DecisionCard
                projectKey={item.project}
                decision={entry.decision}
                onEdit={() => setWriting({ edit: entry.decision })}
                onReplace={() => setWriting({ replace: entry.decision })}
              />
            )}
            {entry.blocker && (
              <article className={entry.resolved ? 'blocker is-resolved' : 'blocker'} aria-label={entry.resolved ? 'Blocker resolved' : 'Blocker raised'}>
                <p>
                  <strong>{entry.resolved ? `Unblocked after ${lasted(entry.blocker.openMinutes)}` : 'Blocked'}</strong> <time className="hint small">{exactly(entry.at)}</time>
                </p>
                {entry.resolved
                  ? <><p className="written">{entry.blocker.resolution}</p><p className="hint small">It was: {entry.blocker.reason}</p></>
                  : <BlockerText blocker={entry.blocker} />}
              </article>
            )}
            {entry.change && <><span>{describe(entry.change)}</span> <time className="hint small">{exactly(entry.at)}</time></>}
          </li>
        ))}
      </ol>
      {chosen.length > shown.length && <button className="add-button" onClick={() => setShowAll(true)}>Show {chosen.length - shown.length} more</button>}

      {writing && (
        <DecisionDialog
          {...writing}
          projectKey={item.project}
          item={item.id}
          onClose={() => setWriting(null)}
          onSaved={() => {
            setWriting(null)
            load()
          }}
        />
      )}
    </section>
  )
}

function CommentEntry({ comment, onSaved }: { comment: Comment; onSaved: () => Promise<void> }) {
  const [editing, setEditing] = useState(false)
  const [problem, setProblem] = useState('')

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    try {
      await editComment(comment.id, String(new FormData(event.currentTarget).get('body')))
      await onSaved()
      setProblem('')
      setEditing(false)
    } catch (error) {
      setProblem(messageOf(error))
    }
  }

  return (
    <article className="comment" aria-label={`Comment by ${WHO[comment.author]}`}>
      <div className="row">
        <span><strong>{WHO[comment.author]}</strong> <time className="hint small">{exactly(comment.createdAt)}{comment.editedAt && ', edited'}</time></span>
        {!editing && <button className="add-button" onClick={() => setEditing(true)} aria-label="Edit this comment">Edit</button>}
      </div>
      {editing ? (
        <form onSubmit={save}>
          <textarea className="field" name="body" rows={3} defaultValue={comment.body} aria-label="Comment" autoFocus onKeyDown={sendOnCtrlEnter} />
          {problem && <p className="problem" role="alert">{problem}</p>}
          <div className="buttons">
            <button className="main-button">Save</button>
            <button type="button" className="quiet-button" onClick={() => { setEditing(false); setProblem('') }}>Cancel</button>
          </div>
        </form>
      ) : <p className="written">{comment.body}</p>}
    </article>
  )
}

const FIELDS: Record<string, string> = {
  title: 'Title', priority: 'Priority', size: 'Size', severity: 'Severity', tags: 'Tags', status: 'Status',
}

/** One change in words. */
function describe({ actor, subject, action, field, before, after, about }: Change): string {
  const by = actor === 'agent' ? ' (by the agent)' : ''
  if (subject === 'criterion') {
    if (action === 'created') return `Criterion added: ${after}${by}`
    if (action === 'removed') return `Criterion removed: ${before}${by}`
    return `${after === 'yes' ? 'Criterion met' : 'Criterion not met any more'}: ${about}${by}`
  }
  if (subject === 'effort') {
    if (action === 'created') return `Time logged: ${after}`
    if (action === 'removed') return `Time removed: ${before}`
    return `Time corrected: ${before} → ${after}`
  }
  if (subject === 'commit_link') return action === 'created' ? `Commit linked: ${after}${by}` : `Commit unlinked: ${before}${by}`
  if (action === 'created') return `Created${by}`
  if (field === 'parent') return `Moved from ${before} to ${after}${by}`
  if (field === 'position') return `Moved from place ${before} to ${after}${by}`
  if (field === 'description') return `Description ${before ? (after ? 'changed' : 'removed') : 'written'}${by}`
  if (field === 'done_when') return `"Done when" ${before ? (after ? 'changed' : 'removed') : 'written'}${by}`
  const show = (value: string) => (field === 'status' ? STATUS_NAMES[value as Status] : value) || 'not set'
  return `${FIELDS[field] ?? field}: ${show(before)} → ${show(after)}${by}`
}
