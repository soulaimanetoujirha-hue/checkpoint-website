package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func allExercises() []Exercise {
	var list []Exercise
	for _, track := range tracks {
		for _, level := range track.Levels {
			list = append(list, level.Exercises...)
		}
	}
	return list
}

func TestSolutionsPass(t *testing.T) {
	for _, ex := range allExercises() {
		t.Run(ex.Name, func(t *testing.T) {
			t.Parallel()
			needNode(t, ex)
			res := runLocal(ex, solutions[ex.Name])
			if res.Error != "" {
				t.Fatalf("error: %s", res.Error)
			}
			for _, r := range res.Results {
				if !r.Pass {
					t.Fatalf("%d/%d\n%s\nexpected: %q\ngot:      %q", res.Passed, res.Total, r.Label, r.Expected, r.Got)
				}
			}
			if res.Passed != res.Total {
				t.Fatalf("%d/%d", res.Passed, res.Total)
			}
		})
	}
}

func TestStartersFail(t *testing.T) {
	for _, ex := range allExercises() {
		t.Run(ex.Name, func(t *testing.T) {
			t.Parallel()
			needNode(t, ex)
			res := runLocal(ex, ex.Starter)
			if res.Error == "" && res.Passed == res.Total {
				t.Fatalf("the empty starter passes all %d tests", res.Total)
			}
		})
	}
}

func TestImportRules(t *testing.T) {
	cases := []struct {
		ex   Exercise
		code string
		want string
	}{
		{Exercise{Kind: "function"}, "package piscine\n\nimport \"fmt\"\n", "fmt is not allowed"},
		{Exercise{Kind: "program", Prints: true}, "package main\n\nimport \"fmt\"\n", "z01.PrintRune"},
		{Exercise{Kind: "program", Prints: true}, "package main\n\nimport \"os/exec\"\n", `"os/exec" is not allowed here`},
		{Exercise{Kind: "function"}, "package piscine\n\nimport \"strings\"\n", `"strings" is not allowed in this exercise`},
		{Exercise{Kind: "function", Allowed: []string{"strings"}}, "package piscine\n\nimport \"strings\"\n", ""},
		{Exercise{Kind: "program", Prints: true}, "package main\n\nimport (\n\t\"os\"\n\n\t\"github.com/01-edu/z01\"\n)\n", ""},
	}
	for _, c := range cases {
		got := checkImports(c.ex, c.code)
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("checkImports(%q) = %q, want %q", c.code, got, c.want)
		}
	}
}

func TestGoErrors(t *testing.T) {
	t.Run("does not compile", func(t *testing.T) {
		t.Parallel()
		res := runLocal(exercise(t, "only1"), "package main\n\nfunc main() {\n\tnope()\n}\n")
		if !strings.Contains(res.Error, "undefined: nope") {
			t.Fatalf("error = %q", res.Error)
		}
	})
	t.Run("endless loop", func(t *testing.T) {
		t.Parallel()
		res := runLocal(exercise(t, "only1"), "package main\n\nfunc main() {\n\tfor {\n\t}\n}\n")
		if len(res.Results) != 1 || res.Passed != 0 || !strings.Contains(res.Results[0].Got, "more than 5 seconds") {
			t.Fatalf("got %+v", res)
		}
	})
}

func TestJSErrors(t *testing.T) {
	cases := []struct {
		name, exercise, code string
		test                 int
		want                 string
	}{
		{"runtime error", "js-even-sum", "function evenSum(n) {\n  return n.foo.bar;\n}\n", 0, "Error: Cannot read properties of undefined"},
		{"endless loop", "js-even-sum", "function evenSum(n) {\n  while (true) {}\n}\n", 0, "more than 5 seconds"},
		{"promise never resolves", "js-sleep-breaker", "function sleepBreaker() {\n  return new Promise(() => {});\n}\n", 1, "Error: the promise never resolved"},
		{"structuredClone removed", "js-deep-clone", "function deepClone(obj) {\n  return structuredClone(obj);\n}\n", 0, "structuredClone is not defined"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			ex := exercise(t, c.exercise)
			needNode(t, ex)
			res := runLocal(ex, c.code)
			if res.Error != "" || len(res.Results) <= c.test || !strings.Contains(res.Results[c.test].Got, c.want) {
				t.Fatalf("want %q, got %+v", c.want, res)
			}
		})
	}
	t.Run("syntax error", func(t *testing.T) {
		t.Parallel()
		ex := exercise(t, "js-even-sum")
		needNode(t, ex)
		res := runLocal(ex, "function evenSum(n) {\n  return n n;\n}\n")
		if !strings.Contains(res.Error, "even-sum.js:2") || !strings.Contains(res.Error, "SyntaxError") {
			t.Fatalf("error = %q", res.Error)
		}
	})
}

func TestNoLoops(t *testing.T) {
	ex := exercise(t, "js-grid-word-finder2")
	needNode(t, ex)
	code := "function gridWordFinder2(grid, word) {\n  const found = [];\n  for (let y = 0; y < grid.length; y++) {}\n  return found;\n}\n"
	res := runLocal(ex, code)
	if !strings.Contains(res.Error, "grid-word-finder2.js:3") || !strings.Contains(res.Error, "not allowed") {
		t.Fatalf("error = %q", res.Error)
	}
	if res := runLocal(exercise(t, "js-grid-word-finder"), strings.Replace(code, "gridWordFinder2(grid, word)", "gridWordsFinder(grid, words)", 1)); strings.Contains(res.Error, "not allowed") {
		t.Fatalf("loops are fine in grid-word-finder: %q", res.Error)
	}
}

func TestFindLoop(t *testing.T) {
	cases := []struct {
		code string
		word string
		line int
	}{
		{"[1, 2].forEach((x) => x);", "", 0},
		{"// for later\nconst x = 1;", "", 0},
		{"/* do\n while */ const x = 1;", "", 0},
		{`const s = "while you wait";`, "", 0},
		{"const t = `for ${1}`;", "", 0},
		{"obj.for = 1;\nobj?.do;", "", 0},
		{"const information = 1, done = 2, format = 3, whileX = 4;", "", 0},
		{"\n\nfor (const x of y) {}", "for", 3},
		{"let i = 0;\nwhile (i < 3) i++;", "while", 2},
		{"do {\n} while (false);", "do", 1},
		{"const s = 'it\\'s';\nwhile (1) {}", "while", 2},
		{"// see the docs.\nfor (;;) {}", "for", 2},
		{"/* a\nb */ for (;;) {}", "for", 2},
	}
	for _, c := range cases {
		word, line := findLoop(c.code)
		if word != c.word || line != c.line {
			t.Errorf("findLoop(%q) = %q, %d, want %q, %d", c.code, word, line, c.word, c.line)
		}
	}
}

func TestSandboxJobKeepsRules(t *testing.T) {
	for _, name := range []string{"js-deep-clone", "js-snakepath-validator"} {
		ex := exercise(t, name)
		raw, err := json.Marshal(job{Exercise: ex, Code: "x"})
		if err != nil {
			t.Fatal(err)
		}
		var back job
		if err := json.Unmarshal(raw, &back); err != nil {
			t.Fatal(err)
		}
		if back.Exercise.Setup != ex.Setup || back.Exercise.NoLoops != ex.NoLoops || len(back.Exercise.Tests) != len(ex.Tests) {
			t.Errorf("%s: the sandbox job lost a rule", name)
		}
	}
}
