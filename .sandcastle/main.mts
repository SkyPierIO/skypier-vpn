// Works through GitHub issues labelled ready-for-agent, one at a time: all of
// them, or only the sub-issues of a parent spec.
//
// Each ticket gets its own branch off the integration branch, an implementer, a
// reviewer and the checks in check.sh. Only work that passes all three is added
// to the integration branch, so a ticket can build on the ones before it.
// Nothing is pushed, and nothing is written to GitHub.
//
//   npm run queue [-- <spec>]    show what would run
//   npm start [-- <spec>]        run it
//
// Env: MODEL, MAX_ISSUES, SKIP (comma-separated issue numbers).

import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import * as sandcastle from "@ai-hero/sandcastle";
import { docker } from "@ai-hero/sandcastle/sandboxes/docker";

const specArg = process.argv.slice(2).find((a) => !a.startsWith("--"));
const SPEC = specArg === undefined ? undefined : Number(specArg.replace(/^#/, ""));
if (SPEC !== undefined && !Number.isInteger(SPEC)) throw new Error(`not an issue number: ${specArg}`);
const INTEGRATION = SPEC === undefined ? "sandcastle/backlog" : `sandcastle/spec-${SPEC}`;
const MODEL = process.env.MODEL ?? "claude-opus-5-5";
const MAX_ISSUES = Number(process.env.MAX_ISSUES ?? 10);
const SKIP = (process.env.SKIP ?? "").split(",").filter(Boolean).map(Number);

const here = fileURLToPath(new URL(".", import.meta.url));
const root = fileURLToPath(new URL("..", import.meta.url));
const checks = readFileSync(`${here}check.sh`, "utf8");

type Issue = { number: number; title: string; body: string; state: string; labels: { name: string }[]; pull_request?: object };

const sh = (cmd: string, args: string[]) =>
  execFileSync(cmd, args, { cwd: root, encoding: "utf8", maxBuffer: 1 << 26 }).trim();
// The sandbox can write to .git, so never run hooks from it on the host.
const git = (...args: string[]) => sh("git", ["-c", "core.hooksPath=/dev/null", ...args]);
const api = <T,>(path: string): T =>
  JSON.parse(sh("gh", ["api", `repos/{owner}/{repo}/${path}`]));

const repo = sh("gh", ["repo", "view", "--json", "name", "--jq", ".name"]);

const hasIntegration = () => git("branch", "--list", INTEGRATION) !== "";
const isDone = (n: number) =>
  hasIntegration() &&
  git("log", INTEGRATION, "--format=%h", `--grep=^Sandcastle-Issue: ${n}$`) !== "";

// Why a ticket cannot be worked on now, or undefined if it can.
function waitingOn(issue: Issue): string | undefined {
  if (SKIP.includes(issue.number)) return "listed in SKIP";
  if (!issue.labels.some((l) => l.name === "ready-for-agent")) return "not ready-for-agent";
  // A "Repository: <name>" line marks work that lives elsewhere.
  const target = issue.body?.match(/^Repository: ([\w-]+(?:\.[\w-]+)*)/m)?.[1];
  if (target && target !== repo) return `belongs to ${target}`;
  const blockers = api<Issue[]>(`issues/${issue.number}/dependencies/blocked_by`)
    .filter((b) => b.state === "open" && !isDone(b.number))
    .map((b) => `#${b.number}`);
  if (blockers.length) return `blocked by ${blockers.join(", ")}`;
}

const tickets = () =>
  api<Issue[]>(
    SPEC === undefined
      ? "issues?state=open&labels=ready-for-agent&per_page=100"
      : `issues/${SPEC}/sub_issues?per_page=100`,
  )
    .filter((i) => !i.pull_request && i.state === "open" && !isDone(i.number))
    .sort((a, b) => a.number - b.number);

if (process.argv.includes("--dry-run")) {
  for (const issue of tickets()) {
    console.log(`#${issue.number} ${waitingOn(issue) ?? "READY"} — ${issue.title}`);
  }
  process.exit(0);
}

if (!hasIntegration()) git("branch", INTEGRATION);
const spec =
  SPEC === undefined
    ? ""
    : `The parent spec is below, for context only. Implement the issue above and nothing else.\n\n<spec>\n${api<Issue>(`issues/${SPEC}`).body}\n</spec>`;
const failed = new Map<number, string>();
const finished: number[] = [];

for (let count = 0; count < MAX_ISSUES; count++) {
  const issue = tickets().find((i) => !failed.has(i.number) && !waitingOn(i));
  if (!issue) break;

  const { number, title } = issue;
  console.log(`\n=== #${number} ${title}`);

  // Only maintainers' comments reach the agent: anyone can comment on a public issue.
  const comments = api<{ body: string; author_association: string }[]>(`issues/${number}/comments`)
    .filter((c) => ["OWNER", "MEMBER", "COLLABORATOR"].includes(c.author_association))
    .map((c) => `\n\nComment:\n${c.body}`);
  const promptArgs = {
    NUMBER: number,
    TITLE: title,
    BODY: (issue.body ?? "") + comments.join(""),
    STANDARDS: readFileSync(`${here}standards.md`, "utf8"),
  };

  const branch = `sandcastle/issue-${number}`;
  const sandbox = await sandcastle.createSandbox({
    cwd: root,
    branch,
    baseBranch: INTEGRATION,
    sandbox: docker({ imageName: "sandcastle:skypier-vpn" }),
  });

  try {
    // A branch left over from an earlier attempt may be behind.
    const merge = await sandbox.exec(`git merge --no-edit ${INTEGRATION}`);
    if (merge.exitCode !== 0) throw new Error(`cannot merge ${INTEGRATION} into ${branch}`);

    const agent = (name: string, prompt: string, args: Record<string, string | number>) =>
      sandbox.run({
        name: `${name}-${number}`,
        agent: sandcastle.claudeCode(MODEL),
        promptFile: `${here}${prompt}`,
        promptArgs: { ...promptArgs, CHECKS: checks, ...args },
        completionSignal: ["<promise>DONE</promise>", "<promise>BLOCKED</promise>"],
        maxIterations: 3,
        idleTimeoutSeconds: 1200,
      });
    const done = (result: { completionSignal?: string }) =>
      result.completionSignal === "<promise>DONE</promise>";

    if (!done(await agent("implement", "implement-prompt.md", { SPEC: spec }))) {
      failed.set(number, "implementer did not finish");
    } else if (!done(await agent("review", "review-prompt.md", { BASE: INTEGRATION }))) {
      failed.set(number, "reviewer did not approve");
    } else {
      // Run the checks ourselves rather than trust the agents' word.
      const result = await sandbox.exec("bash -s", { stdin: checks });
      if (result.exitCode !== 0) {
        console.log(result.stdout.slice(-4000), result.stderr.slice(-4000));
        failed.set(number, "checks failed");
      } else if (git("diff", "--name-only", INTEGRATION, branch) === "") {
        failed.set(number, "no changes");
      } else {
        git("merge-base", "--is-ancestor", INTEGRATION, branch);
        // An empty commit marks the ticket as done for later picks and runs.
        const marker = git(
          "commit-tree", `${branch}^{tree}`, "-p", branch,
          "-m", `chore: finish #${number}\n\nSandcastle-Issue: ${number}`,
        );
        git("update-ref", `refs/heads/${INTEGRATION}`, marker);
        finished.push(number);
      }
    }
  } catch (error) {
    failed.set(number, error instanceof Error ? error.message : String(error));
  } finally {
    await sandbox.close();
  }
}

console.log(`\nFinished on ${INTEGRATION}: ${finished.map((n) => `#${n}`).join(", ") || "none"}`);
for (const [n, why] of failed) console.log(`Needs you: #${n} — ${why} (branch sandcastle/issue-${n})`);
console.log("Agent logs are in .sandcastle/logs/.");
