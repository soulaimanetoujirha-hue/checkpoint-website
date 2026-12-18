package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type runRequest struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type testResult struct {
	Label    string `json:"label"`
	Expected string `json:"expected"`
	Got      string `json:"got"`
	Pass     bool   `json:"pass"`
}

type runResponse struct {
	Error   string       `json:"error,omitempty"`
	Results []testResult `json:"results"`
	Passed  int          `json:"passed"`
	Total   int          `json:"total"`
}

const maxOutput = 64 * 1024

var running chan struct{}

var packageLine = regexp.MustCompile(`(?m)^package\s+\w+`)

const goMod = `module exercise

go 1.22

require github.com/01-edu/z01 v0.0.0

replace github.com/01-edu/z01 => ./z01
`

const z01Source = `package z01

import (
	"errors"
	"os"
	"unicode/utf8"
)

func PrintRune(r rune) error {
	if !utf8.ValidRune(r) {
		return errors.New("the rune is not a valid value to encode in UTF-8")
	}
	_, err := os.Stdout.Write([]byte(string(r)))
	return err
}
`

var blocked = map[string]bool{
	"C": true, "net": true, "net/http": true, "os/exec": true, "os/signal": true,
	"os/user": true, "plugin": true, "runtime/debug": true, "syscall": true, "unsafe": true,
}

func checkImports(ex Exercise, code string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "", code, parser.ImportsOnly)
	if err != nil {
		return ""
	}
	allowed := map[string]bool{"os": true, "github.com/01-edu/z01": true}
	for _, pkg := range ex.Allowed {
		allowed[pkg] = true
	}
	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, "\"")
		switch {
		case blocked[path]:
			return fmt.Sprintf("%q is not allowed here.", path)
		case path == "fmt" && ex.Prints:
			return "In the checkpoint you print with z01.PrintRune, not fmt. Remove \"fmt\"."
		case path == "fmt":
			return "fmt is not allowed in the checkpoint, and this function only returns a value: remove \"fmt\"."
		case !allowed[path]:
			return fmt.Sprintf("%q is not allowed in this exercise. Use only os and github.com/01-edu/z01.", path)
		}
	}
	return ""
}

var mainFunc = regexp.MustCompile(`(?m)^func main\(\)`)

func testLabel(main string) string {
	start := strings.Index(main, "func main()")
	open := strings.Index(main[start+1:], "{")
	end := strings.LastIndex(main, "}")
	if start < 0 || open < 0 || end < 0 {
		return main
	}
	body := main[start+1+open+1 : end]
	var lines []string
	for _, line := range strings.Split(strings.Trim(body, "\n"), "\n") {
		lines = append(lines, strings.TrimPrefix(strings.TrimPrefix(line, "\t"), "    "))
	}
	return strings.Join(lines, "\n")
}

func findExercise(name string) (Exercise, bool) {
	for _, level := range levels {
		for _, ex := range level.Exercises {
			if ex.Name == name {
				return ex, true
			}
		}
	}
	return Exercise{}, false
}

func runHandler(w http.ResponseWriter, r *http.Request) {
	var req runRequest
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}
	ex, ok := findExercise(req.Name)
	if !ok {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	user, loggedIn := currentUser(r)
	if config.RequireLogin && !loggedIn {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return
	}
	key := clientKey(r, user, loggedIn)
	if !runLimits.start(key) {
		http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
		return
	}
	defer runLimits.done(key)

	result := runTests(ex, req.Code)
	if loggedIn {
		var err error
		if result.Error == "" && result.Total > 0 && result.Passed == result.Total {
			err = saveSolved(user.ID, ex.Name, req.Code)
		} else {
			err = saveCode(user.ID, ex.Name, req.Code)
		}
		if err != nil {
			log.Println("save error:", err)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func runTests(ex Exercise, code string) runResponse {
	running <- struct{}{}
	defer func() { <-running }()
	if config.Sandbox == "docker" {
		return runInDocker(ex, code)
	}
	return runLocal(ex, code)
}

func runLocal(ex Exercise, code string) runResponse {
	result := runResponse{Total: len(ex.Tests)}
	if msg := checkImports(ex, code); msg != "" {
		result.Error = msg
		return result
	}

	dir, err := os.MkdirTemp("", "exitzero-")
	if err != nil {
		result.Error = "could not prepare the tests"
		return result
	}
	defer os.RemoveAll(dir)

	if err := os.Mkdir(filepath.Join(dir, "z01"), 0o700); err != nil {
		result.Error = "could not prepare the tests"
		return result
	}
	files := map[string]string{
		"go.mod":     goMod,
		"z01/go.mod": "module github.com/01-edu/z01\n\ngo 1.22\n",
		"z01/z01.go": z01Source,
	}
	if ex.Kind == "function" {
		files["piscine.go"] = packageLine.ReplaceAllString(code, "package main")
		files["exitzero_main.go"] = testMain(len(ex.Tests))
		for i, test := range ex.Tests {
			name := fmt.Sprintf("exitzero_test%d.go", i)
			files[name] = mainFunc.ReplaceAllString(test.Main, fmt.Sprintf("func exitzeroTest%d()", i))
		}
	} else {
		files["main.go"] = code
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			result.Error = "could not prepare the tests"
			return result
		}
	}

	program := filepath.Join(dir, "program")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "build", "-o", program, ".")
	build.Dir = dir
	build.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOTOOLCHAIN=local")
	if out, err := build.CombinedOutput(); err != nil {
		result.Error = cleanError(string(out), dir)
		if result.Error == "" {
			result.Error = err.Error()
		}
		return result
	}

	for i, test := range ex.Tests {
		args := test.Args
		label := "go run . " + quoteArgs(test.Args)
		if ex.Kind == "function" {
			args = []string{fmt.Sprint(i)}
			label = testLabel(test.Main)
		}
		got, timedOut := runOnce(program, dir, args)
		pass := !timedOut && got == test.Expected
		if pass {
			result.Passed++
		}
		result.Results = append(result.Results, testResult{
			Label:    strings.TrimSpace(label),
			Expected: test.Expected,
			Got:      got,
			Pass:     pass,
		})
		if timedOut {
			break
		}
	}
	return result
}

func runOnce(program, dir string, args []string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	var out limitedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return out.String() + "\n[stopped: your program took more than 5 seconds]", true
	}
	if err != nil && out.Len() == 0 {
		return "[" + err.Error() + "]", false
	}
	return out.String(), false
}

type limitedBuffer struct {
	bytes.Buffer
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := maxOutput - b.Len(); room > 0 {
		if len(p) > room {
			b.Buffer.Write(p[:room])
		} else {
			b.Buffer.Write(p)
		}
	}
	return len(p), nil
}

func testMain(count int) string {
	var cases strings.Builder
	for i := 0; i < count; i++ {
		fmt.Fprintf(&cases, "\tcase \"%d\":\n\t\texitzeroTest%d()\n", i, i)
	}
	return "package main\n\nimport \"os\"\n\nfunc main() {\n\tswitch os.Args[1] {\n" + cases.String() + "\t}\n}\n"
}

func quoteArgs(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = fmt.Sprintf("%q", a)
	}
	return strings.Join(quoted, " ")
}

func cleanError(out, dir string) string {
	out = strings.ReplaceAll(out, dir+string(filepath.Separator), "")
	out = strings.ReplaceAll(out, dir, "")
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "# ") || strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, strings.TrimPrefix(line, "./"))
	}
	return strings.Join(lines, "\n")
}

func clientKey(r *http.Request, user User, loggedIn bool) string {
	if loggedIn {
		return fmt.Sprint("user:", user.ID)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return "ip:" + host
}
