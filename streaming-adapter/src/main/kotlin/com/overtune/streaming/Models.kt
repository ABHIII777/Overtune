package com.overtune.streaming

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject

@Serializable
data class RpcRequest(
    val jsonrpc: String = "2.0",
    val id: String,
    val method: String,
    val params: JsonObject = JsonObject(emptyMap()),
)

@Serializable
data class RpcError(
    val code: Int,
    val message: String,
    val category: String = "internal",
    val retryable: Boolean = false,
)

@Serializable
data class RpcResponse(
    val jsonrpc: String = "2.0",
    val id: String,
    val result: JsonElement? = null,
    val error: RpcError? = null,
)

@Serializable
data class HealthDto(
    val status: String,
    val adapter: String,
    val version: String,
    val capabilities: List<String>,
)

@Serializable
data class ArtistCreditDto(
    val id: String = "",
    val name: String,
    val role: String = "primary",
    val providerId: String = "",
)

@Serializable
data class TrackDto(
    val id: String,
    val title: String,
    val artistId: String = "",
    val artistName: String,
    val artists: List<ArtistCreditDto> = emptyList(),
    val albumId: String = "",
    val albumTitle: String = "",
    val durationMs: Long = 0,
    val artworkUrl: String = "",
    val sourceType: String = "youtube",
    val isLiked: Boolean = false,
    val accentColor: String = "#38bdf8",
)

@Serializable
data class ArtistDto(
    val id: String,
    val name: String,
    val imageUrl: String = "",
    val subscribers: String = "",
    val description: String = "",
    val topTracks: List<TrackDto> = emptyList(),
    val albums: List<AlbumDto> = emptyList(),
    val relatedArtists: List<ArtistDto> = emptyList(),
    val playlists: List<PlaylistDto> = emptyList(),
)

@Serializable
data class AlbumDto(
    val id: String,
    val title: String,
    val artistId: String = "",
    val artistName: String,
    val artists: List<ArtistCreditDto> = emptyList(),
    val releaseYear: Int = 0,
    val albumType: String = "",
    val artworkUrl: String = "",
    val trackCount: Int = 0,
    val accentColor: String = "#38bdf8",
    val tracks: List<TrackDto> = emptyList(),
)

@Serializable
data class PlaylistDto(
    val id: String,
    val title: String,
    val description: String = "",
    val artworkUrl: String = "",
    val trackCount: Int = 0,
    val accentColor: String = "#38bdf8",
    val tracks: List<TrackDto> = emptyList(),
)

@Serializable
data class MoodCategoryDto(
    val id: String,
    val title: String,
    val accentColor: String = "#38bdf8",
)

@Serializable
data class HomeFeedDto(
    val quickPicks: List<TrackDto> = emptyList(),
    val featuredAlbums: List<AlbumDto> = emptyList(),
    val moodPlaylists: List<PlaylistDto> = emptyList(),
    val recentlyPlayed: List<TrackDto> = emptyList(),
)

@Serializable
data class ExploreFeedDto(
    val moods: List<MoodCategoryDto> = emptyList(),
    val topTracks: List<TrackDto> = emptyList(),
    val newReleases: List<AlbumDto> = emptyList(),
)

@Serializable
data class SearchResultsDto(
    val tracks: List<TrackDto> = emptyList(),
    val albums: List<AlbumDto> = emptyList(),
    val artists: List<ArtistDto> = emptyList(),
    val playlists: List<PlaylistDto> = emptyList(),
    val continuation: String = "",
)

@Serializable
data class LyricsDto(
    val trackId: String,
    val plainLyrics: String = "",
    val syncedLrc: String = "",
    val source: String = "",
    val available: Boolean = false,
)

@Serializable
data class AuthStatusDto(
    val authenticated: Boolean,
    val hasVisitorData: Boolean,
)

@Serializable
data class MediaSourceDto(
    val trackId: String,
    val url: String,
    val mimeType: String,
    val bitrateBps: Int = 0,
    val sampleRateHz: Int = 0,
    val durationMs: Long = 0,
    val loudnessDb: Double = 0.0,
    val contentLength: Long = 0,
    val expiresAtEpochMs: Long = 0,
    val isSegmented: Boolean = false,
    val headers: Map<String, String> = emptyMap(),
)
