import { useEffect, useRef } from 'react'
import type { Item } from './api'
import { PixelText } from './pixels'

type Props = { item: Item; hasItemsInside: boolean; onDrop: () => void; onClose: () => void }

/** Asks before dropping an item. */
export function DropDialog({ item, hasItemsInside, onDrop, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const element = dialog.current!
    element.showModal()
    return () => element.close()
  }, [])
  return (
    <dialog ref={dialog} onCancel={(event) => { event.preventDefault(); onClose() }} aria-label={`Drop ${item.id}`}>
      <h2><PixelText text={`Drop ${item.id}`} /></h2>
      <p>Drop "{item.title}"? It leaves the plan, but its history is kept and you can bring it back.</p>
      {hasItemsInside && <p><strong>Anything unfinished inside it is dropped too.</strong> You would bring those back one at a time.</p>}
      <div className="buttons">
        <button className="main-button" onClick={onDrop}>Drop it</button>
        <button className="quiet-button" onClick={onClose} autoFocus>Keep it</button>
      </div>
    </dialog>
  )
}
