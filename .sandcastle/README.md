# AFK agents

Works through GitHub issues labelled `ready-for-agent` with [Sandcastle](https://github.com/mattpocock/sandcastle). Needs Docker, Node 22+ and a logged-in `gh`.

## Setup

```sh
cd .sandcastle
npm install
npm run build-image
cp .env.example .env   # then add your token
```

## Run

| Scope | Command | Work lands on |
| --- | --- | --- |
| Every `ready-for-agent` issue | `npm start` | `sandcastle/backlog` |
| Sub-issues of spec `<n>` | `npm start -- <n>` | `sandcastle/spec-<n>` |

`npm run queue` (or `npm run queue -- <n>`) shows what is ready and what each other ticket waits on, without running anything.

- `MAX_ISSUES=1` tries a single ticket.
- `SKIP=12,15` leaves tickets out.
- `MODEL=...` changes the model.
- `systemd-inhibit --what=sleep npm start` keeps the machine awake for an unattended run.

The integration branch is created from `HEAD` on the first run. Do not check it out while a run is in progress.

A ticket waits until its GitHub blockers are closed or done on the same integration branch. A `Repository: <name>` line naming another repository leaves it out.

## Afterwards

Review the integration branch, then open a PR from it. Tickets are marked done on that branch only, so close them (or let the PR close them) yourself. Delete the branch once it is merged.

## Adapting

- `standards.md`: rules every implementer and reviewer follows.
- `check.sh`: what must pass before work is accepted.
- `Dockerfile`: the tools agents have. Add what a task needs, then `npm run build-image`.

The containers get no GitHub token, but they have network access, your Claude token, and write access to this repository's `.git`.
