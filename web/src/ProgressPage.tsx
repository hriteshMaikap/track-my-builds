import type { ProjectDashboard, SizeEffort, StoryEffort } from './api'
import { BurndownPanel } from './Burndown'
import { clock } from './effort'
import { PixelText } from './pixels'
import { ProjectHead, useNumbers, usePlan, Warning } from './project'
import { Link } from './router'

/** The charts of one project: the other half of its dashboard. */
export function ProgressPage({ projectKey }: { projectKey: string }) {
  const { plan, problem, setProblem, load } = usePlan(projectKey)
  const { numbers, problem: missing, reload } = useNumbers(projectKey)
  const again = () => {
    setProblem('')
    load()
    reload()
  }
  return (
    <>
      <main>
        <ProjectHead projectKey={projectKey} project={plan?.project} page="progress" numbers={numbers} />
        {(problem || missing) && <Warning text={problem || missing} action="Try again" onAction={again} />}
        {!numbers && !problem && !missing && <p>Loading the numbers…</p>}
        {numbers && (
          <div className="charts">
            <BurndownPanel projectKey={projectKey} stories={numbers.stories} />
            <Stories stories={numbers.stories} />
            <Sizes sizes={numbers.sizes} />
          </div>
        )}
      </main>
      <footer>Select a number to see what it counts</footer>
    </>
  )
}

/** A bar for my time and one for the agent's, because they are never added together. */
function Stories({ stories }: { stories: ProjectDashboard['stories'] }) {
  const longest = Math.max(...stories.flatMap((s) => [s.myMinutes, s.agentMinutes]), 1)
  const bar = (who: string, minutes: number) => (
    <div className="bar-row">
      <span className="hint">{who}</span>
      <span className="bar-space" aria-hidden="true">
        {minutes > 0 && <span className={`bar ${who.toLowerCase()}`} style={{ width: `${(100 * minutes) / longest}%` }} />}
      </span>
      <span>{minutes > 0 ? clock(minutes) : 'none'}</span>
    </div>
  )
  return (
    <section className="panel" aria-label="Effort by story">
      <h2><PixelText text="Effort by story" /></h2>
      {stories.length === 0 && <p className="hint">There are no stories yet. Add one in the plan.</p>}
      <ul className="story-effort">
        {stories.map((s: StoryEffort) => (
          <li key={s.id}>
            <p><Link to={`/i/${s.id}`}>{s.title}</Link>{s.status === 'dropped' && <span className="hint">, dropped</span>}</p>
            {s.myMinutes + s.agentMinutes > 0 ? <>{bar('Me', s.myMinutes)}{bar('Agent', s.agentMinutes)}</> : <p className="hint">No time logged yet</p>}
          </li>
        ))}
      </ul>
    </section>
  )
}

const SIZE_NAMES: Record<string, string> = { S: 'Small', M: 'Medium', L: 'Large' }

function Sizes({ sizes }: { sizes: SizeEffort[] }) {
  return (
    <section className="panel" aria-label="What a task usually takes">
      <h2><PixelText text="Usual task time" /></h2>
      <dl className="sizes">
        {sizes.map((s) => (
          <div key={s.size}>
            <dt>{SIZE_NAMES[s.size]}</dt>
            <dd>
              {s.tasks < s.needed
                ? <span className="hint">Not enough yet: {s.tasks} of {s.needed} tasks</span>
                : <>me {clock(s.myMinutes)}, agent {clock(s.agentMinutes)} <span className="hint">from {s.tasks} tasks</span></>}
            </dd>
          </div>
        ))}
      </dl>
      <p className="hint">The middle value of the finished tasks that have time logged.</p>
    </section>
  )
}
