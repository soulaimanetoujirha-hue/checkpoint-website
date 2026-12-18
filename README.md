# Exit Zero

A training site for the Go checkpoints at Grit:lab (01-edu).

I made it because I wanted one place to open an exercise, write the code, press run and know right away if it would pass, graded the same way the real checkpoint grades it. The name comes from the goal of every exercise: the program runs, prints exactly the right thing and exits with code 0.

![Home page](docs/screens/home.webp)

## What it does

The exercises and tests are built to be as close as possible to what you get in the real checkpoint, so you can prepare well. They are not an exact copy: in the exam the test files can be a little different, so read the subject carefully and test your own edge cases too.

- 61 exercises in 10 levels, from `only1` to `brainfuck`, the ones you meet in the checkpoints.
- Each exercise has its subject, a starter file and real tests. **Run tests** compiles your code and compares the output byte by byte, newlines included.
- The exam rules are checked: you print with `z01.PrintRune`, and you can only import `os` and `github.com/01-edu/z01` (plus `strings`, `unicode` or `math` in the few exercises that allow them).
- An exam mode: 3 hours, one random exercise per level, and you keep climbing as long as you pass.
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

Open http://localhost:8000 and sign up. Your account lives in a Docker volume, so it is still there the next time you start it.

Without Docker you need Go 1.27, then run `go run .` in the project folder.

## Put it online

`compose.server.yaml` is the setup for one server shared by everyone:

- every test runs in its own container, with no network, 256 MB of memory and 1 CPU, and the container is deleted right after
- you need an account to run code, and an account can start 12 runs per minute
- Caddy takes care of HTTPS
- the database is copied every day and the last 14 copies are kept

The step by step guide for the Oracle Cloud free tier is in [docs/deploy-oracle.md](docs/deploy-oracle.md).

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
| `runner.go` | builds the code and runs the tests |
| `sandbox.go` | runs the tests in a throwaway container, and the limits per user |
| `auth.go`, `db.go` | accounts, sessions and saved progress |
| `exam.go` | the exam mode |
| `backup.go` | the daily copy of the database |
| `data/levels.json` | the 61 exercises with their subjects and tests |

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
