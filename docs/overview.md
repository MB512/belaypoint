# Overview

![Overview](images/overview.png)

The start page answers "is everything OK, and where do I have to act?".

## Needs attention

Per repository, each entry linked to where it is fixed:

- no password stored,
- the last maintenance job failed, was refused, interrupted or skipped,
- a stale lock (older than 24 hours) or unreadable lock files,
- no new snapshot for 7 days,
- the repository is no longer found (**Remove from BelayPoint** removes
  only BelayPoint's record, never files).

Without problems there is a single "All OK" line.

## Repositories

Grouped by rest-server user (the first path component, as with
`--private-repos`), with: maintenance state (last job and next run),
last backup, number of snapshots (**Refresh snapshots**) and size.

BelayPoint finds repositories by itself: at startup, every 24 hours and on
**Rescan**. It never creates or deletes repositories: clients run
`restic init`, and deleting a repository is done on the NAS by hand.

## Special repositories

- **Archive**: a closed repository, e.g. last year's. An old last backup
  is not reported; maintenance runs as configured.
- **Owner keeps the password**: repositories of relatives or friends who
  do not share their password. BelayPoint cannot run maintenance on them,
  but still shows when the last snapshot arrived (snapshot file times are
  not encrypted) and reports when nothing came for 7 days.

## Volume

Every page shows used and free space of the volume. It turns yellow at
80 % and red at 90 %: `prune` needs free space to rewrite data. Details:
[Storage](storage.md).

Internals: [Architecture](architecture.md#overview).
