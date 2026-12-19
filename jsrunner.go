package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const jsHarness = `
;(async () => {
  const __inspect = require("util").inspect;
  const __show = (value) => __inspect(value, { depth: null, sorted: true, compact: true, breakLength: Infinity });
  const __lines = [];
  const __log = console.log;
  process.once("beforeExit", () => process.stdout.write("Error: the promise never resolved"));
  console.log = (...args) => __lines.push(args.map((a) => (typeof a === "string" ? a : __show(a))).join(" "));
  let __text = "";
  try {
__BODY__
  } catch (error) {
    __text = "Error: " + (error && error.message ? error.message : String(error));
  }
  console.log = __log;
  process.stdout.write(__text, () => process.exit(0));
})();
`

func jsTestBody(test Test) string {
	if test.Expr != "" {
		return "    __text = __show(await (" + test.Expr + "));"
	}
	return "    " + test.Code + "\n    __text = __lines.join(\"\\n\").trim();"
}

func runJS(ex Exercise, code string) runResponse {
	result := runResponse{Total: len(ex.Tests)}
	node, err := exec.LookPath("node")
	if err != nil {
		result.Error = "Node.js is not installed on this computer. Install it from nodejs.org to run the JS tests."
		return result
	}
	dir, err := os.MkdirTemp("", "exitzero-js-")
	if err != nil {
		result.Error = "could not prepare the tests"
		return result
	}
	defer os.RemoveAll(dir)

	file := ex.File()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(code), 0o600); err != nil {
		result.Error = "could not prepare the tests"
		return result
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	check := exec.CommandContext(ctx, node, "--check", file)
	check.Dir = dir
	if out, err := check.CombinedOutput(); err != nil {
		result.Error = cleanNodeError(string(out), dir)
		return result
	}
	if ex.NoLoops {
		if word, line := findLoop(code); word != "" {
			result.Error = fmt.Sprintf("%s:%d: loops are not allowed in this exercise, remove the %q loop.", file, line, word)
			return result
		}
	}
	setup := ""
	if ex.Setup != "" {
		setup = ex.Setup + "\n"
	}

	for i, test := range ex.Tests {
		name := fmt.Sprintf("exitzero_test%d.js", i)
		source := setup + code + "\n" + strings.Replace(jsHarness, "__BODY__", jsTestBody(test), 1)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o600); err != nil {
			result.Error = "could not prepare the tests"
			return result
		}
		got, timedOut := runOnce(node, dir, []string{"--max-old-space-size=128", name})
		if !timedOut && strings.Contains(got, "\n    at ") {
			got = cleanNodeError(got, dir)
		}
		pass := !timedOut && got == test.Expected
		if pass {
			result.Passed++
		}
		label := test.Expr
		if label == "" {
			label = test.Code
		}
		result.Results = append(result.Results, testResult{Label: label, Expected: test.Expected, Got: got, Pass: pass})
		if timedOut {
			break
		}
	}
	return result
}

func cleanNodeError(out, dir string) string {
	out = strings.ReplaceAll(out, dir+string(filepath.Separator), "")
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "    at ") || strings.HasPrefix(line, "Node.js v") {
			continue
		}
		lines = append(lines, line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func findLoop(code string) (string, int) {
	line := 1
	var prev byte
	for i := 0; i < len(code); i++ {
		c := code[i]
		switch {
		case c == '\n':
			line++
		case c == '/' && i+1 < len(code) && code[i+1] == '/':
			for i+1 < len(code) && code[i+1] != '\n' {
				i++
			}
			continue
		case c == '/' && i+1 < len(code) && code[i+1] == '*':
			for i += 2; i < len(code) && !(code[i] == '*' && i+1 < len(code) && code[i+1] == '/'); i++ {
				if code[i] == '\n' {
					line++
				}
			}
			i++
			continue
		case c == '"' || c == '\'' || c == '`':
			for i++; i < len(code) && code[i] != c; i++ {
				if code[i] == '\\' && i+1 < len(code) {
					i++
				}
				if code[i] == '\n' {
					line++
				}
			}
		case isWordByte(c) && (c < '0' || c > '9'):
			start := i
			for i+1 < len(code) && isWordByte(code[i+1]) {
				i++
			}
			word := code[start : i+1]
			if (word == "for" || word == "while" || word == "do") && prev != '.' {
				return word, line
			}
		}
		if i < len(code) && code[i] != ' ' && code[i] != '\t' && code[i] != '\n' && code[i] != '\r' {
			prev = code[i]
		}
	}
	return "", 0
}

func isWordByte(c byte) bool {
	return c == '_' || c == '$' || c >= 0x80 || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}
