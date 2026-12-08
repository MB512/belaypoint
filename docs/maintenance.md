# Repository maintenance

Clients of an append-only rest-server can add snapshots but never delete
them. Without maintenance on the server the repositories only grow.
BelayPoint runs restic directly on the repository files (local backend)
and is the only component that removes backup data.

Every repository has a page (click its path on the overview) with three
tabs: **Run now**, **Retention** and **Schedule**. Maintenance needs the
repository password, entered once per repository (see
[Sealed vault](vault.md)).

## Retention policy

![Retention tab with preview](images/retention.png)

Which snapshots `forget` keeps, per host and paths:

- keep last *n*, keep within a duration (`14d`, `1y6m`),
- hourly, daily, weekly, monthly, yearly.

**Tag rules** give snapshots with a tag their own retention (up to 5).
The default policy: daily 7, weekly 4, monthly 12, yearly 3, and for the
tag `pre-stop` keep last 2. StackBelay takes a `pre-stop` snapshot while a
stack still runs and then the consistent `final` one; the rule keeps only
the two newest pre-stop snapshots, so they do not push final snapshots
out.

**Preview these values** shows what `forget` would remove, without saving
and without locking the repository: one timeline per host and paths,
kept snapshots as dots, removed ones as red rings, with the rule that
keeps each one on hover.

## Schedule

![Schedule tab](images/schedule.png)

One maintenance plan per repository, run as one job in a maintenance
window (cron expression or `@daily`, `@weekly`, `@monthly`, in `TZ`):

1. `unlock`: remove stale locks
2. `forget` with the policy
3. `prune` (`--max-unused 5%`)
4. `check` of a rotating part of the data: all data is read once every
   *t* runs (default 7)

Each step can be switched off. A failed step stops the plan.

Scheduled runs need an **unsealed** BelayPoint. A run that falls into a
sealed period is recorded as *skipped* and reported (see
[Notifications](notifications.md)).

## Run now

![Run now tab](images/run-now.png)

Every step can also be started by hand:

- **Forget…** opens a confirmation page with the dry-run result. No
  result, no button.
- **Prune…** asks how much unused data may stay (5 % by default, 0 % for
  an archive pruned once).
- **Check**: structure only, or also a part of the data.
- **Unlock** removes stale locks. **Remove all locks…** needs the
  repository name typed: it can damage a repository that is in use.

## Locks and clients

`forget`, `prune` and `check` lock the repository exclusively. They wait
up to `BELAYPOINT_LOCK_WAIT` for running backups, and clients wait for
them (StackBelay: `STACKBELAY_LOCK_WAIT`). Put the maintenance window
outside the backup schedules.

## Jobs

One job per repository at a time, at most `BELAYPOINT_MAX_JOBS` in total
(disk load on the NAS). **Jobs** lists them with state and a live log.

![Job log](images/job-log.png)

## Configuration

| Variable | Meaning |
|---|---|
| `BELAYPOINT_MAX_JOBS` | maintenance jobs at the same time, default `1` |
| `BELAYPOINT_LOCK_WAIT` | wait for other locks, default `30m` |
| `BELAYPOINT_JOB_LOG_RETENTION` | delete job logs older than this, default `2160h` (90 days) |
| `TZ` | time zone of the schedules, e.g. `Europe/Berlin` |

Internals: [Architecture](architecture.md#maintenance-jobs).
