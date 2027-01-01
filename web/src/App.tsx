import { BehindPage } from './BehindPage'
import { BoardPage } from './BoardPage'
import { CommitsPage } from './CommitsPage'
import { DecisionsPage } from './DecisionsPage'
import { HomePage } from './HomePage'
import { ItemPage } from './ItemPage'
import { PixelText } from './pixels'
import { PlanPage } from './PlanPage'
import { ProgressPage } from './ProgressPage'
import { Link, usePath } from './router'

/** Chooses the page for the address. */
export function App() {
  const path = usePath()
  if (path === '/') return <HomePage />

  const [, place, name = '', page] = path.split('/')
  const id = name.toUpperCase()
  return (
    <>
      <header>
        <Link to="/" className="home-link"><PixelText text="track-my-builds" /></Link>
      </header>
      {place === 'p' && id && page === 'plan' ? <PlanPage key={id} projectKey={id} />
        : place === 'p' && id && page === 'progress' ? <ProgressPage key={id} projectKey={id} />
        : place === 'p' && id && page === 'decisions' ? <DecisionsPage key={id} projectKey={id} />
        : place === 'p' && id && page === 'commits' ? <CommitsPage key={id} projectKey={id} />
        : place === 'p' && id ? <BoardPage key={id} projectKey={id} />
        : place === 'i' && id ? <ItemPage key={id} id={id} />
        : place === 'behind' ? <BehindPage key={name} name={name} />
        : <main><p>There is no page here. <Link to="/">Go to all projects</Link></p></main>}
    </>
  )
}
