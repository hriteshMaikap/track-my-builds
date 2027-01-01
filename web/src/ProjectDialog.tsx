import { useEffect, useRef, useState, type FormEvent } from 'react'
import { addProject, ApiError, editProject, type Project } from './api'
import { PixelText } from './pixels'

type Props = {
  /** The project to edit. Without one, the dialog adds a new project. */
  project?: Project
  onSaved: (project: Project) => void
  onClose: () => void
}

export function ProjectDialog({ project, onSaved, onClose }: Props) {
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
    const input = {
      key: text('key'),
      name: text('name'),
      description: text('description'),
      repoPath: text('repoPath'),
      targetDate: text('targetDate'),
    }

    setSaving(true)
    setError(null)
    try {
      onSaved(project ? await editProject(project.key, input) : await addProject(input))
    } catch (problem) {
      const failure = problem instanceof ApiError ? problem : new ApiError('Something went wrong. Try again.')
      setError(failure)
      setSaving(false)
      if (failure.field) form.querySelector<HTMLInputElement>(`[name=${failure.field}]`)?.focus()
    }
  }

  const wrong = (field: string) => (error?.field === field ? { 'aria-invalid': true, 'aria-describedby': 'problem' } : {})

  return (
    <dialog ref={dialog} onCancel={(event) => { event.preventDefault(); onClose() }} aria-label={project ? 'Edit project' : 'Add project'}>
      <form onSubmit={save} noValidate>
        <h2><PixelText text={project ? 'Edit project' : 'Add project'} /></h2>

        <label>
          Name
          <input name="name" defaultValue={project?.name} autoComplete="off" autoFocus {...wrong('name')} />
        </label>

        {project ? (
          <p className="hint">Its key is {project.key}, which can't be changed.</p>
        ) : (
          <label>
            Key
            <input name="key" className="capitals" maxLength={5} autoComplete="off" {...wrong('key')} />
            <span className="hint">2 to 5 letters. IDs will look like LOOM-12. It can't be changed later.</span>
          </label>
        )}

        <label>
          What it is for <span className="hint">(optional)</span>
          <input name="description" defaultValue={project?.description} autoComplete="off" />
        </label>
        <label>
          Repo folder <span className="hint">(optional)</span>
          <input name="repoPath" defaultValue={project?.repoPath} placeholder="C:\code\my-app" autoComplete="off" {...wrong('repoPath')} />
        </label>
        <label>
          Target date <span className="hint">(optional)</span>
          <input name="targetDate" type="date" defaultValue={project?.targetDate} {...wrong('targetDate')} />
        </label>

        <p className="problem" id="problem" role="alert">{error?.message}</p>
        <div className="buttons">
          <button className="main-button" disabled={saving}>{project ? 'Save' : 'Add project'}</button>
          <button type="button" className="quiet-button" onClick={onClose}>Cancel</button>
        </div>
      </form>
    </dialog>
  )
}
