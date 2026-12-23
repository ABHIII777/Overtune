use crate::error::Result;
use rusqlite::{params, Connection, OptionalExtension};
use serde::{Deserialize, Serialize};
use std::path::Path;
use std::sync::Mutex;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum CacheStatus {
    Eligible,
    Downloading,
    Ready,
    Expired,
    Evicted,
    Corrupted,
}

impl CacheStatus {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Eligible => "eligible",
            Self::Downloading => "downloading",
            Self::Ready => "ready",
            Self::Expired => "expired",
            Self::Evicted => "evicted",
            Self::Corrupted => "corrupted",
        }
    }

    pub fn from_str(s: &str) -> Self {
        match s {
            "eligible" => Self::Eligible,
            "downloading" => Self::Downloading,
            "ready" => Self::Ready,
            "expired" => Self::Expired,
            "evicted" => Self::Evicted,
            "corrupted" => Self::Corrupted,
            _ => Self::Expired,
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum DownloadJobStatus {
    Pending,
    Running,
    Completed,
    Failed,
    Cancelled,
}

impl DownloadJobStatus {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Pending => "pending",
            Self::Running => "running",
            Self::Completed => "completed",
            Self::Failed => "failed",
            Self::Cancelled => "cancelled",
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct TrackCacheRecord {
    pub track_id: String,
    pub file_path: String,
    pub file_size: u64,
    pub play_count_24h: u32,
    pub last_played_at: i64,
    pub cache_expires_at: i64,
    pub cache_status: CacheStatus,
    pub priority_score: f64,
    pub last_accessed_at: i64,
    pub created_at: i64,
    pub content_hash: String,
    pub source_identifier: String,
    pub format: String,
    pub duration_ms: i64,
}

pub struct CacheMetadataStore {
    conn: Mutex<Connection>,
}

impl CacheMetadataStore {
    pub fn open(db_path: &Path) -> Result<Self> {
        if let Some(parent) = db_path.parent() {
            if !parent.as_os_str().is_empty() {
                std::fs::create_dir_all(parent)?;
            }
        }
        let conn = Connection::open(db_path)?;
        conn.pragma_update(None, "journal_mode", "WAL")?;
        conn.pragma_update(None, "foreign_keys", "ON")?;
        conn.pragma_update(None, "busy_timeout", 5000)?;
        let store = Self {
            conn: Mutex::new(conn),
        };
        store.migrate()?;
        Ok(store)
    }

    pub fn open_in_memory() -> Result<Self> {
        let conn = Connection::open_in_memory()?;
        let store = Self {
            conn: Mutex::new(conn),
        };
        store.migrate()?;
        Ok(store)
    }

    fn migrate(&self) -> Result<()> {
        let conn = self.conn.lock().unwrap();
        conn.execute_batch(
            r#"
            CREATE TABLE IF NOT EXISTS track_cache (
                track_id TEXT PRIMARY KEY,
                file_path TEXT NOT NULL DEFAULT '',
                file_size INTEGER NOT NULL DEFAULT 0,
                play_count_24h INTEGER NOT NULL DEFAULT 0,
                last_played_at INTEGER NOT NULL DEFAULT 0,
                cache_expires_at INTEGER NOT NULL DEFAULT 0,
                cache_status TEXT NOT NULL DEFAULT 'eligible',
                priority_score REAL NOT NULL DEFAULT 0.0,
                last_accessed_at INTEGER NOT NULL DEFAULT 0,
                created_at INTEGER NOT NULL DEFAULT 0,
                content_hash TEXT NOT NULL DEFAULT '',
                source_identifier TEXT NOT NULL DEFAULT '',
                format TEXT NOT NULL DEFAULT '',
                duration INTEGER NOT NULL DEFAULT 0
            );
            CREATE INDEX IF NOT EXISTS idx_track_cache_status_expires
                ON track_cache(cache_status, cache_expires_at);
            CREATE INDEX IF NOT EXISTS idx_track_cache_priority
                ON track_cache(priority_score ASC);

            CREATE TABLE IF NOT EXISTS cache_play_events (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                track_id TEXT NOT NULL,
                played_at INTEGER NOT NULL,
                playback_duration INTEGER NOT NULL
            );
            CREATE INDEX IF NOT EXISTS idx_cache_play_events_track_time
                ON cache_play_events(track_id, played_at DESC);

            CREATE TABLE IF NOT EXISTS cache_download_jobs (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                track_id TEXT NOT NULL,
                status TEXT NOT NULL,
                retry_count INTEGER NOT NULL DEFAULT 0,
                started_at INTEGER NOT NULL DEFAULT 0,
                completed_at INTEGER NOT NULL DEFAULT 0,
                error_code TEXT NOT NULL DEFAULT ''
            );
            CREATE INDEX IF NOT EXISTS idx_cache_jobs_track
                ON cache_download_jobs(track_id, id DESC);
            "#,
        )?;
        Ok(())
    }

    pub fn record_play_event(
        &self,
        track_id: &str,
        played_at: i64,
        playback_duration_ms: i64,
        window_secs: i64,
    ) -> Result<u32> {
        let mut conn = self.conn.lock().unwrap();
        let tx = conn.transaction()?;
        {
            let mut ins = tx.prepare_cached(
                "INSERT INTO cache_play_events (track_id, played_at, playback_duration) VALUES (?1, ?2, ?3)",
            )?;
            ins.execute(params![track_id, played_at, playback_duration_ms])?;
        }

        let cutoff = played_at - window_secs;
        let count: u32 = {
            let mut q = tx.prepare_cached(
                "SELECT COUNT(1) FROM cache_play_events WHERE track_id = ?1 AND played_at >= ?2",
            )?;
            q.query_row(params![track_id, cutoff], |r| r.get(0))?
        };

        {
            let mut upd = tx.prepare_cached(
                "UPDATE track_cache SET play_count_24h = ?1, last_played_at = ?2 WHERE track_id = ?3",
            )?;
            upd.execute(params![count, played_at, track_id])?;
        }
        tx.commit()?;
        Ok(count)
    }

    pub fn count_recent_plays(&self, track_id: &str, since_epoch: i64) -> Result<u32> {
        let conn = self.conn.lock().unwrap();
        let mut stmt = conn.prepare_cached(
            "SELECT COUNT(1) FROM cache_play_events WHERE track_id = ?1 AND played_at >= ?2",
        )?;
        let c: u32 = stmt.query_row(params![track_id, since_epoch], |r| r.get(0))?;
        Ok(c)
    }

    pub fn prune_old_play_events(&self, older_than_epoch: i64) -> Result<usize> {
        let conn = self.conn.lock().unwrap();
        let n = conn.execute(
            "DELETE FROM cache_play_events WHERE played_at < ?1",
            params![older_than_epoch],
        )?;
        Ok(n)
    }

    pub fn get_record(&self, track_id: &str) -> Result<Option<TrackCacheRecord>> {
        let conn = self.conn.lock().unwrap();
        let mut stmt = conn.prepare_cached(
            "SELECT track_id, file_path, file_size, play_count_24h, last_played_at,
                    cache_expires_at, cache_status, priority_score, last_accessed_at,
                    created_at, content_hash, source_identifier, format, duration
             FROM track_cache WHERE track_id = ?1",
        )?;
        let rec = stmt
            .query_row(params![track_id], Self::row_to_record)
            .optional()?;
        Ok(rec)
    }

    pub fn upsert_record(&self, rec: &TrackCacheRecord) -> Result<()> {
        let conn = self.conn.lock().unwrap();
        let mut stmt = conn.prepare_cached(
            "INSERT INTO track_cache (
                track_id, file_path, file_size, play_count_24h, last_played_at,
                cache_expires_at, cache_status, priority_score, last_accessed_at,
                created_at, content_hash, source_identifier, format, duration
            ) VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, ?12, ?13, ?14)
            ON CONFLICT(track_id) DO UPDATE SET
                file_path = excluded.file_path,
                file_size = excluded.file_size,
                play_count_24h = excluded.play_count_24h,
                last_played_at = excluded.last_played_at,
                cache_expires_at = excluded.cache_expires_at,
                cache_status = excluded.cache_status,
                priority_score = excluded.priority_score,
                last_accessed_at = excluded.last_accessed_at,
                content_hash = excluded.content_hash,
                source_identifier = excluded.source_identifier,
                format = excluded.format,
                duration = excluded.duration",
        )?;
        stmt.execute(params![
            rec.track_id,
            rec.file_path,
            rec.file_size as i64,
            rec.play_count_24h,
            rec.last_played_at,
            rec.cache_expires_at,
            rec.cache_status.as_str(),
            rec.priority_score,
            rec.last_accessed_at,
            rec.created_at,
            rec.content_hash,
            rec.source_identifier,
            rec.format,
            rec.duration_ms,
        ])?;
        Ok(())
    }

    pub fn refresh_expiration(
        &self,
        track_id: &str,
        last_played_at: i64,
        new_expires_at: i64,
    ) -> Result<()> {
        let conn = self.conn.lock().unwrap();
        let mut stmt = conn.prepare_cached(
            "UPDATE track_cache
             SET last_played_at = ?1,
                 last_accessed_at = ?1,
                 cache_expires_at = ?2
             WHERE track_id = ?3 AND cache_status = 'ready'",
        )?;
        stmt.execute(params![last_played_at, new_expires_at, track_id])?;
        Ok(())
    }

    pub fn list_ready_records(&self) -> Result<Vec<TrackCacheRecord>> {
        let conn = self.conn.lock().unwrap();
        let mut stmt = conn.prepare_cached(
            "SELECT track_id, file_path, file_size, play_count_24h, last_played_at,
                    cache_expires_at, cache_status, priority_score, last_accessed_at,
                    created_at, content_hash, source_identifier, format, duration
             FROM track_cache
             WHERE cache_status = 'ready'
             ORDER BY priority_score ASC, last_accessed_at ASC",
        )?;
        let rows = stmt.query_map([], Self::row_to_record)?;
        let mut out = Vec::new();
        for r in rows {
            out.push(r?);
        }
        Ok(out)
    }

    pub fn list_expired_ready(&self, now: i64) -> Result<Vec<TrackCacheRecord>> {
        let conn = self.conn.lock().unwrap();
        let mut stmt = conn.prepare_cached(
            "SELECT track_id, file_path, file_size, play_count_24h, last_played_at,
                    cache_expires_at, cache_status, priority_score, last_accessed_at,
                    created_at, content_hash, source_identifier, format, duration
             FROM track_cache
             WHERE cache_status = 'ready' AND cache_expires_at <= ?1",
        )?;
        let rows = stmt.query_map(params![now], Self::row_to_record)?;
        let mut out = Vec::new();
        for r in rows {
            out.push(r?);
        }
        Ok(out)
    }

    pub fn mark_status(&self, track_id: &str, status: CacheStatus) -> Result<()> {
        let conn = self.conn.lock().unwrap();
        let mut stmt = conn.prepare_cached(
            "UPDATE track_cache SET cache_status = ?1, file_path = '', file_size = 0 WHERE track_id = ?2",
        )?;
        stmt.execute(params![status.as_str(), track_id])?;
        Ok(())
    }

    pub fn update_priority(&self, track_id: &str, priority: f64) -> Result<()> {
        let conn = self.conn.lock().unwrap();
        let mut stmt = conn.prepare_cached(
            "UPDATE track_cache SET priority_score = ?1 WHERE track_id = ?2",
        )?;
        stmt.execute(params![priority, track_id])?;
        Ok(())
    }

    pub fn record_download_job(
        &self,
        track_id: &str,
        status: DownloadJobStatus,
        retry_count: u32,
        started_at: i64,
        completed_at: i64,
        error_code: &str,
    ) -> Result<()> {
        let conn = self.conn.lock().unwrap();
        let mut stmt = conn.prepare_cached(
            "INSERT INTO cache_download_jobs (track_id, status, retry_count, started_at, completed_at, error_code)
             VALUES (?1, ?2, ?3, ?4, ?5, ?6)",
        )?;
        stmt.execute(params![
            track_id,
            status.as_str(),
            retry_count,
            started_at,
            completed_at,
            error_code
        ])?;
        Ok(())
    }

    pub fn clear_all_ready(&self) -> Result<Vec<String>> {
        let mut conn = self.conn.lock().unwrap();
        let tx = conn.transaction()?;
        let mut paths = Vec::new();
        {
            let mut stmt = tx.prepare_cached(
                "SELECT file_path FROM track_cache WHERE cache_status = 'ready' AND file_path != ''",
            )?;
            let rows = stmt.query_map([], |r| r.get::<_, String>(0))?;
            for r in rows {
                paths.push(r?);
            }
        }
        tx.execute(
            "UPDATE track_cache SET cache_status = 'evicted', file_path = '', file_size = 0 WHERE cache_status = 'ready'",
            [],
        )?;
        tx.commit()?;
        Ok(paths)
    }

    fn row_to_record(r: &rusqlite::Row<'_>) -> rusqlite::Result<TrackCacheRecord> {
        let status_str: String = r.get(6)?;
        Ok(TrackCacheRecord {
            track_id: r.get(0)?,
            file_path: r.get(1)?,
            file_size: r.get::<_, i64>(2)?.max(0) as u64,
            play_count_24h: r.get::<_, i64>(3)?.max(0) as u32,
            last_played_at: r.get(4)?,
            cache_expires_at: r.get(5)?,
            cache_status: CacheStatus::from_str(&status_str),
            priority_score: r.get(7)?,
            last_accessed_at: r.get(8)?,
            created_at: r.get(9)?,
            content_hash: r.get(10)?,
            source_identifier: r.get(11)?,
            format: r.get(12)?,
            duration_ms: r.get(13)?,
        })
    }
}
