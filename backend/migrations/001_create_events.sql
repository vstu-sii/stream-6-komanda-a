CREATE TABLE IF NOT EXISTS events (
    id TEXT PRIMARY KEY NOT NULL,
    key_hash BLOB NOT NULL,
    revision INTEGER NOT NULL CHECK (revision > 0),
    published_revision INTEGER NOT NULL DEFAULT 0 CHECK (published_revision BETWEEN 0 AND revision),
    source TEXT NOT NULL,
    draft TEXT NOT NULL,
    published TEXT,
    review_source INTEGER NOT NULL,
    image BLOB NOT NULL,
    mime TEXT NOT NULL
);
