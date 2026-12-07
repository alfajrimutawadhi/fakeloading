package internal

import (
	"regexp"
	"testing"
)

func TestGeneratorDeterministic(t *testing.T) {
	a := NewGenerator(42)
	b := NewGenerator(42)
	for i := 0; i < 200; i++ {
		la, ta := a.LogLine()
		lb, tb := b.LogLine()
		if la != lb || ta != tb {
			t.Fatalf("seeded generators diverged at %d: (%s, %s) vs (%s, %s)", i, la, ta, lb, tb)
		}
		if a.TaskName() != b.TaskName() {
			t.Fatalf("task names diverged at %d", i)
		}
	}
}

func TestTemplatesFullyRendered(t *testing.T) {
	g := NewGenerator(1)
	re := regexp.MustCompile(`\{(\w+)\}`)
	for i := 0; i < 1000; i++ {
		_, text := g.LogLine()
		if re.MatchString(text) {
			t.Fatalf("unresolved slot in log line: %q", text)
		}
		name := g.TaskName()
		if re.MatchString(name) {
			t.Fatalf("unresolved slot in task name: %q", name)
		}
	}
}

func TestLevelsValid(t *testing.T) {
	g := NewGenerator(7)
	valid := map[string]bool{"INFO": true, "DEBUG": true, "WARN": true, "ERROR": true}
	for i := 0; i < 500; i++ {
		level, _ := g.LogLine()
		if !valid[level] {
			t.Fatalf("unexpected level %q", level)
		}
	}
}

func TestComma(t *testing.T) {
	cases := map[int]string{
		0:         "0",
		12:        "12",
		1204:      "1,204",
		42318:     "42,318",
		1000000:   "1,000,000",
		-12345678: "-12,345,678",
	}
	for in, want := range cases {
		if got := comma(in); got != want {
			t.Errorf("comma(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestTaskLifecycle(t *testing.T) {
	g := NewGenerator(99)
	factor := 4.0
	task := NewTask(g, factor)
	if task.Percent != 0 {
		t.Fatalf("new task percent = %v, want 0", task.Percent)
	}
	steps := 0
	for !task.Advance(task.total / 10) {
		steps++
		if steps > 100 {
			t.Fatal("task never finished")
		}
	}
	if task.Percent != 1 {
		t.Fatalf("finished task percent = %v, want 1", task.Percent)
	}
}
