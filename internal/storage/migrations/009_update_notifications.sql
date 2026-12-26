-- Persistent update notification preferences, dismissal, and 24-hour reminder state.
CREATE TABLE IF NOT EXISTS update_notifications (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    in_app_enabled INTEGER NOT NULL DEFAULT 1,
    native_enabled INTEGER NOT NULL DEFAULT 1,
    native_permission TEXT NOT NULL DEFAULT 'not_requested',
    release_version TEXT NOT NULL DEFAULT '',
    first_detected_at INTEGER NOT NULL DEFAULT 0,
    last_notified_at INTEGER NOT NULL DEFAULT 0,
    deferred_until INTEGER NOT NULL DEFAULT 0,
    dismissed_version TEXT NOT NULL DEFAULT '',
    native_notified_version TEXT NOT NULL DEFAULT '',
    updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);

INSERT OR IGNORE INTO update_notifications (id) VALUES (1);
