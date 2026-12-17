CREATE TABLE users (
  id         INTEGER PRIMARY KEY,
  name       TEXT    NOT NULL UNIQUE COLLATE NOCASE, -- "Pramesh" = "pramesh"
  pw_hash    TEXT    NOT NULL,
  created_at INTEGER NOT NULL                         -- unix seconds
) STRICT;                                             -- SQLite enforces column types
