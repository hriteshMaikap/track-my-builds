import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { ApiError } from './api'
import { PixelText } from './pixels'

type Props<Saved> = {
  title: string
  button: string
  cancel?: string
  /** Saves what was typed, or throws an ApiError. */
  save: (typed: (name: string) => string) => Promise<Saved>
  onSaved: (saved: Saved) => void
  onClose: () => void
  /** The fields. Spread `wrong(name)` on each, so that a mistake is marked. */
  children: (wrong: (field: string) => object) => ReactNode
}

/** A dialog that saves what is typed and shows why if it can't. */
export function FormDialog<Saved>({ title, button, cancel = 'Cancel', save, onSaved, onClose, children }: Props<Saved>) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [error, setError] = useState<ApiError | null>(null)
  const [saving, setSaving] = useState(false)
  useEffect(() => {
    const element = dialog.current!
    element.showModal()
    element.querySelector<HTMLElement>('textarea, input')!.focus() // not a link in the text above it
    return () => element.close()
  }, [])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const typed = new FormData(form, (event.nativeEvent as SubmitEvent).submitter) // with the value of the button that was used
    setSaving(true)
    setError(null)
    try {
      onSaved(await save((name) => String(typed.get(name) ?? '')))
    } catch (problem) {
      const failure = problem instanceof ApiError ? problem : new ApiError('Something went wrong. Try again.')
      setError(failure)
      setSaving(false)
      const wrong = failure.field ? form.elements.namedItem(failure.field) : null
      if (wrong instanceof HTMLElement) {
        wrong.closest('details')?.setAttribute('open', '') // it can't be reached while hidden
        wrong.focus()
      }
    }
  }

  return (
    <dialog ref={dialog} onCancel={(event) => { event.preventDefault(); onClose() }} aria-label={title}>
      <form onSubmit={submit} noValidate>
        <h2><PixelText text={title} /></h2>
        {children((field) => (error?.field === field ? { 'aria-invalid': true, 'aria-describedby': 'form-problem' } : {}))}
        <p className="problem" id="form-problem" role="alert">{error?.message}</p>
        <div className="buttons">
          <button className="main-button" disabled={saving}>{button}</button>
          <button type="button" className="quiet-button" onClick={onClose}>{cancel}</button>
        </div>
      </form>
    </dialog>
  )
}
