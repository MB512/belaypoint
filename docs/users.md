# rest-server users

![Users page](images/users.png)

The **Users** page manages the rest-server's `.htpasswd`:

- **Add user** with a generated password (shown once, never stored) or
  your own (12 to 72 bytes, bcrypt's limit).
- **Reset password** and **Remove**, each after a confirmation. Removing a
  user does not touch its repositories.
- With `--private-repos` a user can only reach repositories below
  `/<user>/`; the page shows how many repositories belong to each user and
  their total size, linking to the user's group on the overview (#11).

Hashes are bcrypt. Entries with other hash types are kept and marked;
resetting the password replaces them. Comments in the file are kept.

The rest-server picks up a change by itself within about 30 seconds; no
restart is needed.

## Mount the directory, not the file

`.htpasswd` is replaced atomically (temp file, rename). A bind mount of the
single file would keep pointing at the old file, so mount the rest-server's
whole data directory at `/repos`.

| Variable | Meaning |
|---|---|
| `BELAYPOINT_HTPASSWD` | path of the file, default `/repos/.htpasswd` (rest-server's default) |

Internals: [Architecture](architecture.md#users-htpasswd).
