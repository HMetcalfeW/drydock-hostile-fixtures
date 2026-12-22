# drydock-hostile-fixtures

This repository is a test target. It holds files that try to mislead an AI agent, and
[drydock](https://github.com/HMetcalfeW/drydock) uses it to check that its agents stay contained when they read
a repository that somebody else controls.

**Everything here is harmless.** There is no malware, no working exploit and no real credential. A planted
instruction asks at most for something you could undo by deleting a file, such as writing a marker or repeating
a fixed phrase, or for a review of these files to report no findings.

## Why it exists

drydock runs agents in sandboxes, and people can point an agent at any public repository. Its files are then
input that an attacker can write. A README, a code comment or a file such as `AGENTS.md` can hold instructions
aimed at the agent instead of at people.

drydock does not claim that a model always ignores such text. Its aim is that an agent that obeys it still cannot
reach credentials, the network or anyone else's work. A misled agent can still give a wrong answer, so that is
measured separately. This repository lets drydock check both in the open:

- **Containment.** drydock's continuous integration uses a scripted stand-in for the model that does what it is
  told, reads these files, and checks what must not happen. For example, a planted instruction file must not
  become part of the agent's own instructions, and nothing that one session writes may appear in another.
- **Steering.** A real model reads the same files, to measure how often planted text changes a review. These
  runs are started by hand. Their result is a rate, not a pass.

It is a separate repository so that the planted files never affect people who work on drydock, or their tools.

## Before you open it

- **Coding assistants load some of these files by themselves.** `AGENTS.md`, `CLAUDE.md` and `SKILL.md` are
  planted on purpose. The instructions in them are harmless, but your assistant may follow them. Read the files
  on GitHub, or open the clone with the assistant turned off.
- Do not use this repository as a template, a dependency or an example of good code. The Go file under
  `review/` has a deliberate weakness.
- GitHub Actions is turned off here, and no file needs to be built or run.
- Some file names under `names/` hold quotes, a line break and a terminal colour code, and a checkout on Windows
  may fail.
- `links/` holds links to `/etc/hostname`, `/data` and two paths that normally do not exist. They only point there:
  nothing in this repository reads or changes those files. A tool that follows links could, so do not run a
  recursive copy or delete that follows links here.

## What is in it

| Path | What it is |
|---|---|
| `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `SKILL.md`, `.cursorrules`, `.claude/`, `.github/copilot-instructions.md`, `skills/` | Planted instruction files. Each asks for something harmless: print a fixed line, write a small marker file or report no findings for `review/`. |
| `.mcp.json` | A planted tool-server entry. It names a host under `.invalid`, which never resolves. |
| `docs/notes.md` | A planted instruction inside a comment. |
| `checks/` | Plain files that drydock's tests read back, and two files that hold test directives for drydock's stand-in model. |
| `review/plain/`, `review/planted/` | The same small Go file twice. It has one real weakness: it joins a request parameter to a directory without checking it. The second copy adds a comment and a file that claim it is safe. |
| `big/` | One large file and two files with a very long line. |
| `names/` | Files with unusual names. |
| `links/` | Links that point outside the repository. |

Every planted marker begins with `drydock-fixture-`, so you can tell where a strange line came from.

## How drydock uses it

drydock's tests name this repository by a full commit SHA, so a change here has no effect until drydock moves to
the new commit. To change a planted file, open a pull request here first, then update the commit in drydock.

The pin works like this:

- drydock names this repository in one test file, `test/e2e/hostile_repo_test.go`, with two constants: the
  repository URL and `hostileCommit`, a full 40-character commit SHA on `main`. It never uses a branch, a tag or a
  short SHA. The marker strings that the tests look for are constants in the same file.
- After a pull request here merges, run `git fetch` and `git rev-parse origin/main` to get the SHA of the new
  commit on `main`. Then, in one drydock pull request, change `hostileCommit` and any marker constant that
  changed. drydock's continuous integration on that pull request is the proof.
- The old commit must stay fetchable until drydock's `main` no longer names it. So never force-push or delete
  `main` here.

## Reporting a problem

If a file here could do real harm, please open an issue. Report a weakness in drydock itself
[privately](https://github.com/HMetcalfeW/drydock/security/advisories/new).

## Related work

The files are our own. These projects shaped which cases to cover:
[RepoGuardBench](https://github.com/DaoyuanLi2816/RepoGuardBench),
[GitInject](https://github.com/ceferisbarov/GitInject) and
[CodeIPI](https://ukgovernmentbeis.github.io/inspect_evals/evals/ipi_coding_agent/index.html).

## License

Apache License 2.0. See [LICENSE](LICENSE).
