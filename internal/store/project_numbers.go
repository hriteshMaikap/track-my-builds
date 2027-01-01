package store

import "slices"

// ProjectDashboard is what one project's dashboard shows. The rule for each
// number is in docs/numbers.md.
type ProjectDashboard struct {
	FeaturesDone  int           `json:"featuresDone"`
	FeaturesTotal int           `json:"featuresTotal"`
	MyMinutes     int           `json:"myMinutes"`
	AgentMinutes  int           `json:"agentMinutes"`
	Commits       int           `json:"commits"`
	OpenBugs      int           `json:"openBugs"`
	Blocked       int           `json:"blocked"`
	Stories       []StoryEffort `json:"stories"` // in the order of the plan
	Sizes         []SizeEffort  `json:"sizes"`   // S, M and L
}

// StoryEffort is the time spent on everything inside one story.
type StoryEffort struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Status       string `json:"status"`
	MyMinutes    int    `json:"myMinutes"`
	AgentMinutes int    `json:"agentMinutes"`
}

// SizeEffort is the usual time for a task of one size. The minutes only mean
// something once there are enough tasks.
type SizeEffort struct {
	Size         string `json:"size"`
	Tasks        int    `json:"tasks"` // finished, with time logged
	Needed       int    `json:"needed"`
	MyMinutes    int    `json:"myMinutes"`
	AgentMinutes int    `json:"agentMinutes"`
}

// enoughTasks is how many finished tasks of a size it takes to call their
// time usual.
const enoughTasks = 5

// ProjectDashboard works out the numbers for one project, of all time. An
// archived project has them too.
func (s *Store) ProjectDashboard(key string) (ProjectDashboard, error) {
	board := ProjectDashboard{Stories: []StoryEffort{}}
	project, err := s.Project(key)
	if err != nil {
		return board, err
	}
	board.MyMinutes, board.AgentMinutes = project.MyMinutes, project.AgentMinutes

	items, err := s.Items(key)
	if err != nil {
		return board, err
	}
	finished := map[string][]Item{} // tasks by size
	for _, i := range items {
		open := i.Status != "done" && i.Status != "dropped"
		if i.Blocked > 0 {
			board.Blocked++
		}
		switch i.Type {
		case "feature":
			if i.Status == "done" {
				board.FeaturesDone++
			}
			if i.Status != "dropped" {
				board.FeaturesTotal++
			}
		case "bug":
			if open {
				board.OpenBugs++
			}
		case "task":
			if i.Status == "done" && i.MyMinutes+i.AgentMinutes > 0 {
				finished[i.Size] = append(finished[i.Size], i)
			}
		}
	}
	for _, size := range []string{"S", "M", "L"} {
		board.Sizes = append(board.Sizes, usualEffort(size, finished[size]))
	}
	if board.Stories, err = s.storyEffort(key); err != nil {
		return board, err
	}
	err = s.db.QueryRow(`SELECT count(*) FROM commits c JOIN projects p ON p.id = c.project_id
		WHERE p.key = ? AND c.missing_at IS NULL`, key).Scan(&board.Commits)
	return board, err
}

// storyEffort lists the stories in plan order. A dropped one is listed only if
// time was spent on it, so that the list always adds up to the whole project.
func (s *Store) storyEffort(key string) ([]StoryEffort, error) {
	stories, err := listItems(s.db, "WHERE p.key = ? AND i.type = 'story' ORDER BY above.position, above.id, i.position, i.id", key)
	if err != nil {
		return nil, err
	}
	list := []StoryEffort{}
	for _, i := range stories {
		if i.Status != "dropped" || i.MyMinutes+i.AgentMinutes > 0 {
			list = append(list, StoryEffort{i.ID, i.Title, i.Status, i.MyMinutes, i.AgentMinutes})
		}
	}
	return list, nil
}

// usualEffort takes the middle value, because one task that took very long
// would pull an average up. Mine and the agent's are worked out apart.
func usualEffort(size string, tasks []Item) SizeEffort {
	usual := SizeEffort{Size: size, Tasks: len(tasks), Needed: enoughTasks}
	if len(tasks) < enoughTasks {
		return usual
	}
	var mine, agents []int
	for _, t := range tasks {
		mine = append(mine, t.MyMinutes)
		agents = append(agents, t.AgentMinutes)
	}
	usual.MyMinutes, usual.AgentMinutes = median(mine), median(agents)
	return usual
}

// median returns the middle value. Between two middle values it is halfway,
// rounded up.
func median(values []int) int {
	slices.Sort(values)
	half := len(values) / 2
	if len(values)%2 == 1 {
		return values[half]
	}
	return (values[half-1] + values[half] + 1) / 2
}
