use std::fmt;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum MediaErrorKind {
    InvalidArgument,
    Io,
    Database,
    Network,
    RateLimited,
    AuthRequired,
    NotFound,
    Decoder,
    AudioOutput,
    DiskFull,
    Cancelled,
    CorruptedCache,
}

#[derive(Debug, Clone)]
pub struct MediaError {
    pub kind: MediaErrorKind,
    pub message: String,
    pub retryable: bool,
}

impl MediaError {
    pub fn new(kind: MediaErrorKind, message: impl Into<String>, retryable: bool) -> Self {
        Self {
            kind,
            message: message.into(),
            retryable,
        }
    }

    pub fn invalid(msg: impl Into<String>) -> Self {
        Self::new(MediaErrorKind::InvalidArgument, msg, false)
    }

    pub fn io(msg: impl Into<String>) -> Self {
        Self::new(MediaErrorKind::Io, msg, false)
    }

    pub fn db(msg: impl Into<String>) -> Self {
        Self::new(MediaErrorKind::Database, msg, false)
    }

    pub fn network(msg: impl Into<String>, retryable: bool) -> Self {
        Self::new(MediaErrorKind::Network, msg, retryable)
    }

    pub fn decoder(msg: impl Into<String>) -> Self {
        Self::new(MediaErrorKind::Decoder, msg, false)
    }

    pub fn output(msg: impl Into<String>) -> Self {
        Self::new(MediaErrorKind::AudioOutput, msg, false)
    }
}

impl fmt::Display for MediaError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{:?}: {}", self.kind, self.message)
    }
}

impl std::error::Error for MediaError {}

impl From<rusqlite::Error> for MediaError {
    fn from(e: rusqlite::Error) -> Self {
        Self::db(e.to_string())
    }
}

impl From<std::io::Error> for MediaError {
    fn from(e: std::io::Error) -> Self {
        Self::io(e.to_string())
    }
}

pub type Result<T> = std::result::Result<T, MediaError>;
