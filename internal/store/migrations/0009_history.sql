-- Size history (#9): one sample per repository and per volume per day
-- (day = local calendar date in TZ as days since 1970-01-01), the last
-- measurement of the day wins.
-- Thinned out with age by ThinHistory.
CREATE TABLE repo_history (
    repo  TEXT    NOT NULL,
    day   INTEGER NOT NULL,
    bytes INTEGER NOT NULL,
    PRIMARY KEY (repo, day)
) WITHOUT ROWID;
CREATE TABLE volume_history (
    day   INTEGER PRIMARY KEY,
    total INTEGER NOT NULL,
    used  INTEGER NOT NULL,
    avail INTEGER NOT NULL
);
