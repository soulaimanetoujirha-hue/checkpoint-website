# Exit Zero

[![tests](https://github.com/soulaimanetoujirha-hue/checkpoint-website/actions/workflows/ci.yml/badge.svg)](https://github.com/soulaimanetoujirha-hue/checkpoint-website/actions/workflows/ci.yml)

A training site for the Go and JavaScript checkpoints at grit:lab (01-edu).

I made it because I wanted one place to open an exercise, write the code, press run and know right away if it would pass, graded the same way the real checkpoint grades it. The name comes from the goal of every exercise: the program runs, prints exactly the right thing and exits with code 0.

![Home page](docs/screens/home.webp)

## What it does

The exercises and tests are built to be as close as possible to what you get in the real checkpoint, so you can prepare well. They are not an exact copy: in the exam the test files can be a little different, so read the subject carefully and test your own edge cases too.

- **Go:** 61 exercises in 10 levels, from `only1` to `brainfuck`.
- **JavaScript:** 30 exercises in 10 levels, from `even-sum` to `zoo-race`. It starts with loops and numbers, then objects, deep copies, Proxies and promises at the end. The tests call your function and compare what it returns, like the real grader.
- Each exercise has its subject, a starter file and real tests. **Run tests** compiles your code and compares the output byte by byte, newlines included.
- The exam rules are checked. In Go you print with `z01.PrintRune`, and you can only import `os` and `github.com/01-edu/z01` (plus `strings`, `unicode` or `math` in the few exercises that allow them). In JavaScript, the exercises that say no loops refuse `for`, `while` and `do`.
- An exam mode for each checkpoint: 3 hours, one random exercise per level, and you keep climbing as long as you pass.
- Accounts, so your code and the exercises you solved are saved.
- **Ask Claude** copies the subject, your code and the failing test, so you can ask Claude for a hint instead of the answer.

| Levels | A level |
|---|---|
| ![Levels](docs/screens/levels.webp) | ![Level page](docs/screens/level.webp) |

| An exercise | The exam |
|---|---|
| ![Exercise](docs/screens/exercise.webp) | ![Exam](docs/screens/exam.webp) |

## Run it on your computer

You need Docker.

```bash
git clone https://github.com/soulaimanetoujirha-hue/checkpoint-website.git
cd checkpoint-website
docker compose up --build
```

Open http://localhost:8000 and sign up. Your account lives in a Docker volume, so it is still there the next time you start it. Friends on the same network can open it from their own computer with your computer's IP, for example `http://192.168.1.20:8000`.

Without Docker you need Go 1.27 (and Node.js for the JavaScript exercises), then run `go run .` in the project folder.

## How it is built

- **Go**, only the standard library for the server, and `html/template` for the pages. No framework.
- **SQLite** through `modernc.org/sqlite` (pure Go, so nothing to install) for users, progress and exams. Passwords are hashed with bcrypt.
- **HTML, CSS and plain JavaScript.** The paper waves are 9 layers drawn on a canvas with a few sine waves. The level folders are layered SVGs moved with CSS 3D transforms.
- The opening of each level is a short video of an ink drop that I made.
- **Docker** to run the students' code without trusting it.

| File | What it is |
|---|---|
| `main.go` | starts the server and lists the routes |
| `handlers.go` | the home, levels and level pages |
| `runner.go` | builds the Go code and runs the tests |
| `jsrunner.go` | runs the JavaScript code with Node and compares the returned values |
| `sandbox.go` | runs the tests in a throwaway container, and the limits per user |
| `auth.go`, `db.go` | accounts, sessions and saved progress |
| `exam.go` | the exam mode |
| `backup.go` | the daily copy of the database |
| `data/levels.json`, `data/js.json` | the Go and JavaScript exercises with their subjects and tests |
| `*_test.go` | the tests of the site itself |

## Tests

```bash
go test ./...
```

Every exercise has a working solution saved next to its tests. The tests run all 91 solutions and check that they pass, then run every starter file and check that it fails, so a broken test can't hide. They also check the import and loop rules, timeouts, the error messages, sign up and log in, and a full JavaScript exam from level 1 to 100%. GitHub Actions runs them on every push, together with `gofmt`, `go vet` and the Docker build.

## Settings

Everything is set with environment variables, all of them optional:

| Variable | What it does |
|---|---|
| `EXITZERO_DB` | where the database file is, `db/exitzero.db` by default |
| `EXITZERO_SANDBOX` | `docker` to run each test in its own container |
| `EXITZERO_REQUIRE_LOGIN` | `1` to only let logged in users run code |
| `EXITZERO_INVITE_CODE` | when set, you need this code to sign up |
| `EXITZERO_EXAM_MINUTES` | how long an exam lasts, 180 by default |
| `EXITZERO_BACKUP_DIR` / `EXITZERO_BACKUP_KEEP` | where the daily copies go and how many to keep |

## Credits

Made by Soul (Soulaimane Toujirha, `stoujirh`), student at grit:lab in Mariehamn, 2026.

The subjects come from the public 01-edu curriculum, and `z01.PrintRune` copies the behaviour of the 01-edu `z01` package.
