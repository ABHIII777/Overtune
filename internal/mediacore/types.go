package mediacore

type CacheConfig struct {
	MaxCacheBytes          uint64  `json:"maxCacheBytes,omitempty"`
	MinFreeDiskBytes       uint64  `json:"minFreeDiskBytes,omitempty"`
	ExpirationSecs         int64   `json:"expirationSecs,omitempty"`
	EligibilityWindowSecs  int64   `json:"eligibilityWindowSecs,omitempty"`
	EligibilityThreshold   uint32  `json:"eligibilityThreshold,omitempty"`
	MinQualifyingPlayMs    int64   `json:"minQualifyingPlayMs,omitempty"`
	MinQualifyingFraction  float64 `json:"minQualifyingFraction,omitempty"`
	EvictionHighWater      float64 `json:"evictionHighWater,omitempty"`
	EvictionLowWater       float64 `json:"evictionLowWater,omitempty"`
	MaxConcurrentDownloads int     `json:"maxConcurrentDownloads,omitempty"`
	MaxPrefetchTracks      int     `json:"maxPrefetchTracks,omitempty"`
	MaxActiveDecoders      int     `json:"maxActiveDecoders,omitempty"`
}

type Config struct {
	CacheDir   string       `json:"cacheDir"`
	DBPath     string       `json:"dbPath"`
	FFmpegPath string       `json:"ffmpegPath,omitempty"`
	Cache      *CacheConfig `json:"cache,omitempty"`
}

type CacheStats struct {
	TotalBytes           uint64  `json:"totalBytes"`
	TempBytes            uint64  `json:"tempBytes"`
	MaxBytes             uint64  `json:"maxBytes"`
	EntryCount           int     `json:"entryCount"`
	Utilization          float64 `json:"utilization"`
	Hits                 uint64  `json:"hits"`
	Misses               uint64  `json:"misses"`
	HitRatio             float64 `json:"hitRatio"`
	Evictions            uint64  `json:"evictions"`
	ExpiredRemoved       uint64  `json:"expiredRemoved"`
	DownloadSuccess      uint64  `json:"downloadSuccess"`
	DownloadFailures     uint64  `json:"downloadFailures"`
	VerificationFailures uint64  `json:"verificationFailures"`
}

type TelemetrySnapshot struct {
	TTFBMs               float64 `json:"ttfbMs"`
	StreamResolutionMs   int64   `json:"streamResolutionMs"`
	DecoderInitMs        int64   `json:"decoderInitMs"`
	TimeToFirstPCMMs     int64   `json:"timeToFirstPcmMs"`
	TimeToFirstAudibleMs int64   `json:"timeToFirstAudibleMs"`
	SeekLatencyMs        int64   `json:"seekLatencyMs"`
	TrackSwitchLatencyMs int64   `json:"trackSwitchLatencyMs"`
	NetworkThroughputBps float64 `json:"networkThroughputBps"`
	RetryCount           uint64  `json:"retryCount"`
	EncodedBufferBytes   int     `json:"encodedBufferBytes"`
	EncodedBufferCap     int     `json:"encodedBufferCap"`
	PCMBufferSamples     int     `json:"pcmBufferSamples"`
	PCMBufferCap         int     `json:"pcmBufferCap"`
	PCMUnderruns         uint64  `json:"pcmUnderruns"`
	OutputErrors         uint64  `json:"outputErrors"`
	CacheHit             bool    `json:"cacheHit"`
}

type PlayTrackRequest struct {
	TrackID        string            `json:"trackId"`
	SourceURL      string            `json:"sourceUrl"`
	Headers        map[string]string `json:"headers,omitempty"`
	Format         string            `json:"format,omitempty"`
	DurationMs     int64             `json:"durationMs"`
	StartAtMs      int64             `json:"startAtMs,omitempty"`
	IsLocal        bool              `json:"isLocal"`
	CachePermitted bool              `json:"cachePermitted"`
	StartPaused    bool              `json:"startPaused,omitempty"`
}

type QueueItem struct {
	TrackID        string `json:"trackId"`
	IsLocal        bool   `json:"isLocal"`
	CachePermitted bool   `json:"cachePermitted"`
}
