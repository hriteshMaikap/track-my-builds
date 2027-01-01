import { useEffect, useRef, useState, type FormEvent } from 'react'
import { addDecision, ApiError, editDecision, type Decision } from './api'
import { longDate, today } from './dates'
import { PixelText } from './pixels'
import { Link } from './router'

// How a decision looks and is written, on an item and in the project's list.

const WHO: Record<string, string> = { me: 'me', agent: 'the agent' }

type CardProps = { projectKey: string; decision: Decision; showItem?: boolean; onEdit: () => void; onReplace: () => void }

export function DecisionCard({ projectKey, decision: d, showItem, onEdit, onReplace }: CardProps) {
  const list = (number: number) => `/p/${projectKey}/decisions?q=D${number}`
  const more = [['Result', d.result], ['Checked', d.checked], ['Considered', d.considered], ['Would change it', d.wouldChange]].filter(([, text]) => text)
  return (
    <article className={d.replacedBy ? 'decision is-replaced' : 'decision'} aria-label={`Decision D${d.number}`}>
      <div className="row">
        <h3>D{d.number} {d.title}</h3>
        <span className="buttons">
          <button className="add-button" onClick={onEdit} aria-label={`Edit D${d.number}`}>Edit</button>
          {!d.replacedBy && <button className="add-button" onClick={onReplace} aria-label={`Replace D${d.number}`}>Replace</button>}
        </span>
      </div>
      {d.replacedBy > 0 && <p><strong>No longer in force.</strong> Replaced by <Link to={list(d.replacedBy)}>D{d.replacedBy}</Link>.</p>}
      <p className="written"><strong>Why:</strong> {d.why}</p>
      {more.map(([name, text]) => <p key={name} className="written"><strong>{name}:</strong> {text}</p>)}
      <p className="hint small">
        Decided by {WHO[d.decidedBy]} on {longDate(d.decidedOn)}
        {d.replaces > 0 && <>, replacing <Link to={list(d.replaces)}>D{d.replaces}</Link></>}
        {showItem && d.item && <>, for <Link to={`/i/${d.item}`}>{d.item}</Link></>}
      </p>
    </article>
  )
}

/** What the decision dialog is open for. */
export type Writing = { edit?: Decision; replace?: Decision }

type DialogProps = Writing & {
  projectKey: string
  /** The item a new decision is about, if any. */
  item?: string
  onSaved: (decision: Decision) => void
  onClose: () => void
}

export function DecisionDialog({ projectKey, item = '', edit, replace, onSaved, onClose }: DialogProps) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [error, setError] = useState<ApiError | null>(null)
  const [saving, setSaving] = useState(false)
  useEffect(() => {
    const element = dialog.current!
    element.showModal()
    return () => element.close()
  }, [])

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const typed = new FormData(form)
    const text = (name: string) => String(typed.get(name) ?? '')
    const written = {
      title: text('title'), why: text('why'), decidedBy: text('decidedBy'), decidedOn: text('decidedOn'),
      result: text('result'), checked: text('checked'), considered: text('considered'), wouldChange: text('wouldChange'),
    }
    setSaving(true)
    setError(null)
    try {
      onSaved(edit
        ? await editDecision(projectKey, edit.number, written)
        : await addDecision(projectKey, { ...written, item: replace?.item || item, replaces: replace?.number ?? 0 }))
    } catch (problem) {
      const failure = problem instanceof ApiError ? problem : new ApiError('Something went wrong. Try again.')
      setError(failure)
      setSaving(false)
      const wrong = failure.field ? form.elements.namedItem(failure.field) : null
      if (wrong instanceof HTMLElement) wrong.focus()
    }
  }

  const title = edit ? `Edit D${edit.number}` : replace ? `Replace D${replace.number}` : 'Record a decision'
  const wrong = (field: string) => (error?.field === field ? { 'aria-invalid': true, 'aria-describedby': 'decision-problem' } : {})
  const optional = (name: 'result' | 'checked' | 'considered' | 'wouldChange', label: string) => (
    <label>{label} <textarea className="field" name={name} rows={2} defaultValue={edit?.[name]} /></label>
  )

  return (
    <dialog ref={dialog} onCancel={(event) => { event.preventDefault(); onClose() }} aria-label={title}>
      <form onSubmit={save} noValidate>
        <h2><PixelText text={title} /></h2>
        {replace && <p>"{replace.title}" stays in the list, marked as replaced by this one.</p>}
        <label>What was decided <input name="title" defaultValue={edit?.title} autoComplete="off" autoFocus {...wrong('title')} /></label>
        <label>Why <textarea className="field" name="why" rows={3} defaultValue={edit?.why} {...wrong('why')} /></label>
        <div className="side-by-side">
          <label>
            Decided by
            <select className="field" name="decidedBy" defaultValue={edit?.decidedBy ?? 'me'}>
              <option value="me">Me</option>
              <option value="agent">Agent</option>
            </select>
          </label>
          <label>On <input name="decidedOn" type="date" defaultValue={edit?.decidedOn ?? today()} {...wrong('decidedOn')} /></label>
        </div>
        <details open={!!edit && !!(edit.result || edit.checked || edit.considered || edit.wouldChange)}>
          <summary>More detail (optional)</summary>
          {optional('result', 'What follows from it')}
          {optional('checked', 'What was checked')}
          {optional('considered', 'What else was considered')}
          {optional('wouldChange', 'What would change it')}
        </details>
        <p className="problem" id="decision-problem" role="alert">{error?.message}</p>
        <div className="buttons">
          <button className="main-button" disabled={saving}>{edit ? 'Save' : 'Record it'}</button>
          <button type="button" className="quiet-button" onClick={onClose}>Cancel</button>
        </div>
      </form>
    </dialog>
  )
}
