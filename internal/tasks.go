package internal

import "time"

type Task struct {
	Name    string
	Percent float64
	retryAt float64
	retried bool
	spent   time.Duration
	total   time.Duration
}

func NewTask(g *Generator, factor float64) *Task {
	return NewTaskRange(g, factor, 6, 35)
}

func NewTaskRange(g *Generator, factor float64, minSecs, maxSecs int) *Task {
	wallSecs := minSecs + g.Int(maxSecs-minSecs+1)
	sim := time.Duration(float64(wallSecs) / factor * float64(time.Second))
	t := &Task{
		Name:  g.TaskName(),
		total: sim,
	}
	if g.Float64() < 0.12 {
		t.retryAt = 0.25 + g.Float64()*0.55
	}
	return t
}

func (t *Task) Advance(dt time.Duration) bool {
	t.spent += dt
	p := float64(t.spent) / float64(t.total)
	if p > 1 {
		p = 1
	}
	t.Percent = p
	return p >= 1
}
