# Sealed vault

BelayPoint can delete backups, and it needs the repository passwords to do
so. Those passwords must not be readable by anyone who gets hold of the
NAS's disks or a copy of BelayPoint's data.

![Login page of a sealed BelayPoint](images/login.png)

## How it works

- Repository passwords are stored encrypted in `/config/vault.json`. The
  key is derived from the **admin password** and exists only in memory.
- After every start BelayPoint is **sealed**: only the login page works,
  no jobs run.
- Logging in unseals it. **Seal now** (or a restart) seals it again and
  ends all sessions. **Log out** ends only your session; scheduled jobs go
  on.
- Scheduled maintenance runs only while unsealed. Runs in a sealed period
  are recorded as *skipped*, and a notification tells you BelayPoint is
  sealed after a restart.

## First start

The container log shows a one-time **setup code**. The setup page asks for
it and for the admin password (12 to 256 characters), so nobody else on
the LAN can claim a fresh instance first.

There is **no password recovery**. A lost admin password means deleting
`vault.json`, setting up again and entering every repository password
again. Keep the admin password in a password manager.

## Repository passwords

![Repository password page](images/repo-password.png)

Enter a repository's password once (overview, "Password" column).
BelayPoint checks it with restic before storing it. **Remove stored
password** removes BelayPoint's access again.

Repositories whose owners do not share the password can be marked **Owner
keeps the password**, see [Overview](overview.md#special-repositories).

Passwords reach restic through a pipe, never as arguments, environment
variables or files.

Internals: [Architecture](architecture.md#vault-and-sealed-state),
[Security model](security.md).
