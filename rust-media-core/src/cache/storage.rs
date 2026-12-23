use crate::error::{MediaError, MediaErrorKind, Result};
use sha2::{Digest, Sha256};
use std::ffi::CString;
use std::fs::{self, File};
use std::io::{Read, Write};
use std::os::unix::ffi::OsStrExt;
use std::path::{Path, PathBuf};

pub struct CacheStorage {
    root: PathBuf,
    tmp_dir: PathBuf,
}

impl CacheStorage {
    pub fn new(root: PathBuf) -> Result<Self> {
        let tmp_dir = root.join("tmp");
        fs::create_dir_all(&root)?;
        fs::create_dir_all(&tmp_dir)?;
        Ok(Self { root, tmp_dir })
    }

    pub fn root(&self) -> &Path {
        &self.root
    }

    /// Generates a safe deterministic cache filename from track_id and format.
    pub fn final_path(&self, track_id: &str, format: &str) -> PathBuf {
        let mut hasher = Sha256::new();
        hasher.update(track_id.as_bytes());
        let hex = format!("{:x}", hasher.finalize());
        let ext = sanitize_ext(format);
        self.root.join(format!("{hex}.{ext}"))
    }

    /// Creates a unique temporary file path in `tmp/`.
    pub fn temp_path(&self, track_id: &str, seq: u64) -> PathBuf {
        let mut hasher = Sha256::new();
        hasher.update(track_id.as_bytes());
        let hex = format!("{:x}", hasher.finalize());
        self.tmp_dir.join(format!("{hex}.{seq}.tmp"))
    }

    /// Atomically writes bytes to a temp file, verifies length & computes SHA-256,
    /// then renames into the final cache path.
    pub fn write_atomic_verified(
        &self,
        track_id: &str,
        format: &str,
        data: &[u8],
        expected_size: Option<u64>,
        seq: u64,
    ) -> Result<(PathBuf, u64, String)> {
        if data.is_empty() {
            return Err(MediaError::new(
                MediaErrorKind::CorruptedCache,
                "cannot cache empty audio payload",
                false,
            ));
        }
        if let Some(exp) = expected_size {
            if exp > 0 && data.len() as u64 != exp {
                return Err(MediaError::new(
                    MediaErrorKind::CorruptedCache,
                    format!("size mismatch: got {} bytes, expected {}", data.len(), exp),
                    true,
                ));
            }
        }

        let tmp = self.temp_path(track_id, seq);
        {
            let mut f = File::create(&tmp)?;
            f.write_all(data)?;
            f.sync_all()?;
        }

        let hash = sha256_file(&tmp)?;
        let dst = self.final_path(track_id, format);
        if let Err(e) = fs::rename(&tmp, &dst) {
            let _ = fs::remove_file(&tmp);
            return Err(e.into());
        }
        Ok((dst, data.len() as u64, hash))
    }

    /// Verifies an existing cached file exists, is non-empty, and matches its stored SHA-256.
    pub fn verify_file(&self, path: &Path, expected_size: u64, expected_hash: &str) -> bool {
        let Ok(meta) = fs::metadata(path) else {
            return false;
        };
        if !meta.is_file() || meta.len() == 0 {
            return false;
        }
        if expected_size > 0 && meta.len() != expected_size {
            return false;
        }
        if !expected_hash.is_empty() {
            if let Ok(actual) = sha256_file(path) {
                return actual == expected_hash;
            }
            return false;
        }
        true
    }

    pub fn remove_file_quiet(&self, path: &Path) {
        let _ = fs::remove_file(path);
    }

    /// Removes orphaned `.tmp` files left behind by crashes.
    pub fn cleanup_orphaned_temps(&self) -> usize {
        let mut removed = 0;
        if let Ok(entries) = fs::read_dir(&self.tmp_dir) {
            for entry in entries.flatten() {
                if entry.path().extension().and_then(|s| s.to_str()) == Some("tmp")
                    && fs::remove_file(entry.path()).is_ok()
                {
                    removed += 1;
                }
            }
        }
        removed
    }

    /// Sums disk bytes currently occupied by temp files in `tmp/`.
    pub fn temp_bytes_used(&self) -> u64 {
        let mut total = 0u64;
        if let Ok(entries) = fs::read_dir(&self.tmp_dir) {
            for entry in entries.flatten() {
                if let Ok(meta) = entry.metadata() {
                    if meta.is_file() {
                        total = total.saturating_add(meta.len());
                    }
                }
            }
        }
        total
    }

    /// Returns available free bytes on the filesystem hosting `root`.
    pub fn available_disk_bytes(&self) -> u64 {
        let Ok(cpath) = CString::new(self.root.as_os_str().as_bytes()) else {
            return u64::MAX;
        };
        unsafe {
            let mut stat: libc::statvfs = std::mem::zeroed();
            if libc::statvfs(cpath.as_ptr(), &mut stat) == 0 {
                return (stat.f_bavail as u64).saturating_mul(stat.f_frsize as u64);
            }
        }
        u64::MAX
    }
}

pub fn sha256_file(path: &Path) -> Result<String> {
    let mut f = File::open(path)?;
    let mut hasher = Sha256::new();
    let mut buf = [0u8; 64 * 1024];
    loop {
        let n = f.read(&mut buf)?;
        if n == 0 {
            break;
        }
        hasher.update(&buf[..n]);
    }
    Ok(format!("{:x}", hasher.finalize()))
}

fn sanitize_ext(format: &str) -> &'static str {
    let f = format.to_ascii_lowercase();
    if f.contains("webm") || f.contains("opus") {
        "webm"
    } else if f.contains("mp4") || f.contains("m4a") || f.contains("aac") {
        "m4a"
    } else if f.contains("flac") {
        "flac"
    } else if f.contains("mp3") || f.contains("mpeg") {
        "mp3"
    } else if f.contains("ogg") {
        "ogg"
    } else if f.contains("wav") {
        "wav"
    } else {
        "audio"
    }
}
