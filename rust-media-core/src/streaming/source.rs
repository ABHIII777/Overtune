use crate::cache::manager::ActiveReaderGuard;
use crate::streaming::reader::ProgressiveHttpReader;
use std::collections::HashMap;
use std::fs::File;
use std::io::{Read, Seek, SeekFrom};
use std::path::PathBuf;
use std::sync::Arc;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SourceKind {
    LocalFile,
    CachedFile,
    NetworkStream,
}

pub trait AudioSource: Send {
    fn kind(&self) -> SourceKind;
    fn format(&self) -> &str;
    fn duration_ms(&self) -> i64;
    fn is_seekable(&self) -> bool;
    fn file_path(&self) -> Option<&PathBuf> {
        None
    }
    fn read_bytes(&mut self, buf: &mut [u8]) -> std::io::Result<usize>;
    fn seek_byte(&mut self, pos: SeekFrom) -> std::io::Result<u64> {
        let _ = pos;
        Err(std::io::Error::new(
            std::io::ErrorKind::Unsupported,
            "source does not support byte seeking",
        ))
    }
}

pub struct LocalFileSource {
    path: PathBuf,
    file: File,
    format: String,
    duration_ms: i64,
}

impl LocalFileSource {
    pub fn open(path: PathBuf, format: String, duration_ms: i64) -> std::io::Result<Self> {
        let file = File::open(&path)?;
        Ok(Self {
            path,
            file,
            format,
            duration_ms,
        })
    }
}

impl AudioSource for LocalFileSource {
    fn kind(&self) -> SourceKind {
        SourceKind::LocalFile
    }
    fn format(&self) -> &str {
        &self.format
    }
    fn duration_ms(&self) -> i64 {
        self.duration_ms
    }
    fn is_seekable(&self) -> bool {
        true
    }
    fn file_path(&self) -> Option<&PathBuf> {
        Some(&self.path)
    }
    fn read_bytes(&mut self, buf: &mut [u8]) -> std::io::Result<usize> {
        self.file.read(buf)
    }
    fn seek_byte(&mut self, pos: SeekFrom) -> std::io::Result<u64> {
        self.file.seek(pos)
    }
}

pub struct CachedFileSource {
    path: PathBuf,
    file: File,
    format: String,
    duration_ms: i64,
    _guard: ActiveReaderGuard,
}

impl CachedFileSource {
    pub fn open(
        path: PathBuf,
        format: String,
        duration_ms: i64,
        guard: ActiveReaderGuard,
    ) -> std::io::Result<Self> {
        let file = File::open(&path)?;
        Ok(Self {
            path,
            file,
            format,
            duration_ms,
            _guard: guard,
        })
    }
}

impl AudioSource for CachedFileSource {
    fn kind(&self) -> SourceKind {
        SourceKind::CachedFile
    }
    fn format(&self) -> &str {
        &self.format
    }
    fn duration_ms(&self) -> i64 {
        self.duration_ms
    }
    fn is_seekable(&self) -> bool {
        true
    }
    fn file_path(&self) -> Option<&PathBuf> {
        Some(&self.path)
    }
    fn read_bytes(&mut self, buf: &mut [u8]) -> std::io::Result<usize> {
        self.file.read(buf)
    }
    fn seek_byte(&mut self, pos: SeekFrom) -> std::io::Result<u64> {
        self.file.seek(pos)
    }
}

pub struct NetworkStreamSource {
    reader: ProgressiveHttpReader,
    format: String,
    duration_ms: i64,
}

impl NetworkStreamSource {
    pub fn open(
        url: String,
        headers: HashMap<String, String>,
        format: String,
        duration_ms: i64,
        telemetry: Option<Arc<crate::telemetry::TelemetryCollector>>,
        tee_cache_limit: Option<usize>,
        on_tee_complete: Option<Box<dyn FnOnce(Vec<u8>) + Send>>,
    ) -> Self {
        let reader = ProgressiveHttpReader::new(
            url,
            headers,
            telemetry,
            tee_cache_limit,
            on_tee_complete,
        );
        Self {
            reader,
            format,
            duration_ms,
        }
    }

    pub fn cancel(&self) {
        self.reader.cancel();
    }
}

impl AudioSource for NetworkStreamSource {
    fn kind(&self) -> SourceKind {
        SourceKind::NetworkStream
    }
    fn format(&self) -> &str {
        &self.format
    }
    fn duration_ms(&self) -> i64 {
        self.duration_ms
    }
    fn is_seekable(&self) -> bool {
        false
    }
    fn read_bytes(&mut self, buf: &mut [u8]) -> std::io::Result<usize> {
        self.reader.read(buf)
    }
}
