# Storage

![Storage page](images/storage.png)

The **Storage** page shows where the space on the NAS goes:

- free space of the volume as the leading figure;
- the volume as one bar: a block per user, other data and free space;
- repositories ranked by size;
- a details table with files and measuring time.

Each user keeps the same colour everywhere. **Measure again** starts a new
measurement in the background; it also runs every 24 hours and works
while BelayPoint is sealed.

## Growth and forecast

![Volume trend](images/storage-trend.png)

Every measurement adds a daily sample, so a history builds up by itself.
From it the page shows:

- **Volume trend**: used space over the last 12 months and the growth per
  month, with the date when 90 % and 100 % will be reached at that rate
  (after 14 days of history). The estimate is robust against the saw-tooth
  of prunes.
- **Growth per user**: one line per user, with the change over 30 days
  and 12 months.

Older samples are thinned out (weekly after 90 days, monthly after two
years).

Internals: [Architecture](architecture.md#storage-page).
