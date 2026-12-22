package com.overtune.streaming

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.longOrNull
import kotlinx.serialization.json.put

class AdapterException(
    val code: Int,
    override val message: String,
    val category: String,
    val retryable: Boolean,
) : RuntimeException(message)

/**
 * Independent Kotlin/JVM InnerTube HTTP client for YouTube Music.
 * Uses public InnerTube endpoints with standard JSON payloads and does not
 * include any GPL-licensed third-party code or DRM-bypass logic.
 */
class InnerTubeClient(
    private val transport: HttpTransport = JavaHttpTransport(),
    private val clockMs: () -> Long = { System.currentTimeMillis() },
) {
    private val json = Json { ignoreUnknownKeys = true }

    companion object {
        private const val BASE_URL = "https://music.youtube.com/youtubei/v1"
        private const val WEB_REMIX_VERSION = "1.20241201.01.00"
        private const val ANDROID_MUSIC_VERSION = "7.29.52"
    }

    suspend fun search(query: String): SearchResultsDto {
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("query", query)
        }
        val root = postJson("search", payload)
        return parseSearchResults(root)
    }

    suspend fun getHome(): HomeFeedDto {
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("browseId", "FEmusic_home")
        }
        val root = postJson("browse", payload)
        return parseHomeFeed(root)
    }

    suspend fun getExplore(): ExploreFeedDto {
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("browseId", "FEmusic_explore")
        }
        val root = postJson("browse", payload)
        return parseExploreFeed(root)
    }

    suspend fun getAlbum(browseId: String): AlbumDto {
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("browseId", browseId)
        }
        val root = postJson("browse", payload)
        return parseAlbum(browseId, root)
    }

    suspend fun getArtist(channelId: String): ArtistDto {
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("browseId", channelId)
        }
        val root = postJson("browse", payload)
        return parseArtist(channelId, root)
    }

    suspend fun getPlaylist(browseId: String): PlaylistDto {
        val normalized = if (browseId.startsWith("VL") || browseId.startsWith("PL")) {
            if (browseId.startsWith("PL")) "VL$browseId" else browseId
        } else {
            browseId
        }
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("browseId", normalized)
        }
        val root = postJson("browse", payload)
        return parsePlaylist(browseId, root)
    }

    suspend fun resolveTrack(videoId: String): MediaSourceDto {
        val payload = buildJsonObject {
            put("context", androidMusicContext())
            put("videoId", videoId)
        }
        val root = postJson("player", payload, userAgent = "com.google.android.apps.youtube.music/$ANDROID_MUSIC_VERSION (Linux; U; Android 14)")
        return parseMediaSource(videoId, root)
    }

    private suspend fun postJson(
        endpoint: String,
        payload: JsonObject,
        userAgent: String = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
    ): JsonObject {
        val url = "$BASE_URL/$endpoint?prettyPrint=false"
        val headers = mapOf(
            "Content-Type" to "application/json",
            "User-Agent" to userAgent,
            "Origin" to "https://music.youtube.com",
            "Referer" to "https://music.youtube.com/",
        )
        val resp = try {
            transport.post(url, payload.toString(), headers)
        } catch (e: Exception) {
            throw AdapterException(
                code = -32001,
                message = "Network request failed: ${e.message ?: "unknown"}",
                category = "network",
                retryable = true,
            )
        }

        if (resp.statusCode == 429) {
            throw AdapterException(-32002, "Rate limited by upstream service", "rate_limited", retryable = true)
        }
        if (resp.statusCode == 404) {
            throw AdapterException(-32004, "Requested catalog item not found", "not_found", retryable = false)
        }
        if (resp.statusCode !in 200..299) {
            throw AdapterException(
                code = -32003,
                message = "Upstream HTTP ${resp.statusCode}",
                category = if (resp.statusCode >= 500) "upstream_unavailable" else "bad_request",
                retryable = resp.statusCode >= 500,
            )
        }

        return try {
            json.parseToJsonElement(resp.body).jsonObject
        } catch (e: Exception) {
            throw AdapterException(-32005, "Invalid JSON from upstream: ${e.message}", "parse_error", retryable = false)
        }
    }

    internal fun parseMediaSource(videoId: String, root: JsonObject): MediaSourceDto {
        val playability = root["playabilityStatus"]?.jsonObject
        val status = playability?.get("status")?.jsonPrimitive?.contentOrNull ?: "UNKNOWN"
        if (status != "OK") {
            val reason = playability?.get("reason")?.jsonPrimitive?.contentOrNull ?: "Stream unavailable ($status)"
            val category = when {
                reason.contains("DRM", ignoreCase = true) -> "drm_protected"
                status == "LOGIN_REQUIRED" -> "auth_required"
                status == "UNPLAYABLE" -> "unplayable"
                else -> "stream_unavailable"
            }
            throw AdapterException(-32010, reason, category, retryable = false)
        }

        val streamingData = root["streamingData"]?.jsonObject
            ?: throw AdapterException(-32011, "Missing streamingData in player response", "stream_unavailable", retryable = false)

        val expiresInSec = streamingData["expiresInSeconds"]?.jsonPrimitive?.longOrNull ?: 21540L
        val adaptive = streamingData["adaptiveFormats"]?.jsonArray ?: JsonArray(emptyList())
        val formats = streamingData["formats"]?.jsonArray ?: JsonArray(emptyList())

        val audioFormats = (adaptive + formats)
            .mapNotNull { it as? JsonObject }
            .filter {
                val mime = it["mimeType"]?.jsonPrimitive?.contentOrNull.orEmpty()
                mime.startsWith("audio/") && !it["url"]?.jsonPrimitive?.contentOrNull.isNullOrBlank()
            }
            .sortedByDescending { it["bitrate"]?.jsonPrimitive?.intOrNull ?: 0 }

        val best = audioFormats.firstOrNull()
            ?: throw AdapterException(
                code = -32012,
                message = "No direct playable audio stream available (ciphered or SABR-only)",
                category = "stream_unsupported",
                retryable = false,
            )

        val url = best["url"]!!.jsonPrimitive.content
        val mime = best["mimeType"]?.jsonPrimitive?.contentOrNull ?: "audio/mp4"
        val bitrate = best["bitrate"]?.jsonPrimitive?.intOrNull ?: 0
        val sampleRate = best["audioSampleRate"]?.jsonPrimitive?.contentOrNull?.toIntOrNull() ?: 48000
        val contentLength = best["contentLength"]?.jsonPrimitive?.contentOrNull?.toLongOrNull() ?: 0L

        return MediaSourceDto(
            trackId = videoId,
            url = url,
            mimeType = mime.substringBefore(";"),
            bitrateBps = bitrate,
            sampleRateHz = sampleRate,
            contentLength = contentLength,
            expiresAtEpochMs = clockMs() + (expiresInSec * 1000L),
            isSegmented = false,
        )
    }

    internal fun parseSearchResults(root: JsonObject): SearchResultsDto {
        val tracks = mutableListOf<TrackDto>()
        val albums = mutableListOf<AlbumDto>()
        val artists = mutableListOf<ArtistDto>()
        val playlists = mutableListOf<PlaylistDto>()

        collectMusicItems(root, tracks, albums, artists, playlists)
        return SearchResultsDto(
            tracks = tracks.distinctBy { it.id },
            albums = albums.distinctBy { it.id },
            artists = artists.distinctBy { it.id },
            playlists = playlists.distinctBy { it.id },
        )
    }

    internal fun parseHomeFeed(root: JsonObject): HomeFeedDto {
        val tracks = mutableListOf<TrackDto>()
        val albums = mutableListOf<AlbumDto>()
        val artists = mutableListOf<ArtistDto>()
        val playlists = mutableListOf<PlaylistDto>()

        collectMusicItems(root, tracks, albums, artists, playlists)
        return HomeFeedDto(
            quickPicks = tracks.distinctBy { it.id }.take(12),
            featuredAlbums = albums.distinctBy { it.id }.take(10),
            moodPlaylists = playlists.distinctBy { it.id }.take(8),
            recentlyPlayed = emptyList(),
        )
    }

    internal fun parseExploreFeed(root: JsonObject): ExploreFeedDto {
        val tracks = mutableListOf<TrackDto>()
        val albums = mutableListOf<AlbumDto>()
        val artists = mutableListOf<ArtistDto>()
        val playlists = mutableListOf<PlaylistDto>()

        collectMusicItems(root, tracks, albums, artists, playlists)
        return ExploreFeedDto(
            moods = listOf(
                MoodCategoryDto("mood-focus", "Focus", "#38bdf8"),
                MoodCategoryDto("mood-chill", "Chill", "#14b8a6"),
                MoodCategoryDto("mood-energy", "Energy", "#a855f7"),
                MoodCategoryDto("mood-workout", "Workout", "#fb7185"),
            ),
            topTracks = tracks.distinctBy { it.id }.take(15),
            newReleases = albums.distinctBy { it.id }.take(10),
        )
    }

    internal fun parseAlbum(id: String, root: JsonObject): AlbumDto {
        val tracks = mutableListOf<TrackDto>()
        collectMusicItems(root, tracks, mutableListOf(), mutableListOf(), mutableListOf())
        val header = findObjectByKey(root, "musicResponsiveHeaderRenderer")
            ?: findObjectByKey(root, "musicDetailHeaderRenderer")
        val title = extractText(header?.get("title")) ?: "Album"
        val artistName = extractText(header?.get("subtitle")) ?: tracks.firstOrNull()?.artistName.orEmpty()
        val artwork = extractThumbnail(header)
        return AlbumDto(
            id = id,
            title = title,
            artistName = artistName,
            artworkUrl = artwork,
            trackCount = tracks.size,
            tracks = tracks,
        )
    }

    internal fun parseArtist(id: String, root: JsonObject): ArtistDto {
        val header = findObjectByKey(root, "musicImmersiveHeaderRenderer")
            ?: findObjectByKey(root, "musicVisualHeaderRenderer")
        val name = extractText(header?.get("title")) ?: "Artist"
        val desc = extractText(header?.get("description")) ?: ""
        val subs = extractText(header?.get("subscriptionButton")?.jsonObject?.get("subscribeButtonRenderer")?.jsonObject?.get("subscriberCountText")) ?: ""
        val imageUrl = extractThumbnail(header)
        return ArtistDto(
            id = id,
            name = name,
            imageUrl = imageUrl,
            subscribers = subs,
            description = desc,
        )
    }

    internal fun parsePlaylist(id: String, root: JsonObject): PlaylistDto {
        val tracks = mutableListOf<TrackDto>()
        collectMusicItems(root, tracks, mutableListOf(), mutableListOf(), mutableListOf())
        val header = findObjectByKey(root, "musicResponsiveHeaderRenderer")
            ?: findObjectByKey(root, "musicDetailHeaderRenderer")
        val title = extractText(header?.get("title")) ?: "Playlist"
        val desc = extractText(header?.get("description")) ?: ""
        val artwork = extractThumbnail(header)
        return PlaylistDto(
            id = id,
            title = title,
            description = desc,
            artworkUrl = artwork,
            trackCount = tracks.size,
            tracks = tracks,
        )
    }

    private fun collectMusicItems(
        element: JsonElement?,
        tracks: MutableList<TrackDto>,
        albums: MutableList<AlbumDto>,
        artists: MutableList<ArtistDto>,
        playlists: MutableList<PlaylistDto>,
    ) {
        when (element) {
            is JsonObject -> {
                element["musicResponsiveListItemRenderer"]?.jsonObject?.let { item ->
                    parseResponsiveItem(item)?.let { tracks.add(it) }
                }
                element["musicTwoRowItemRenderer"]?.jsonObject?.let { item ->
                    parseTwoRowItem(item, tracks, albums, artists, playlists)
                }
                element.values.forEach { child ->
                    collectMusicItems(child, tracks, albums, artists, playlists)
                }
            }
            is JsonArray -> element.forEach { child ->
                collectMusicItems(child, tracks, albums, artists, playlists)
            }
            else -> Unit
        }
    }

    private fun parseResponsiveItem(item: JsonObject): TrackDto? {
        val videoId = item["playlistItemData"]?.jsonObject?.get("videoId")?.jsonPrimitive?.contentOrNull
            ?: item["overlay"]?.jsonObject
                ?.get("musicItemThumbnailOverlayRenderer")?.jsonObject
                ?.get("content")?.jsonObject
                ?.get("musicPlayButtonRenderer")?.jsonObject
                ?.get("playNavigationEndpoint")?.jsonObject
                ?.get("watchEndpoint")?.jsonObject
                ?.get("videoId")?.jsonPrimitive?.contentOrNull
            ?: return null

        val cols = item["flexColumns"]?.jsonArray ?: return null
        val title = cols.getOrNull(0)?.jsonObject
            ?.get("musicResponsiveListItemFlexColumnRenderer")?.jsonObject
            ?.get("text")?.let { extractText(it) } ?: return null
        val subtitle = cols.getOrNull(1)?.jsonObject
            ?.get("musicResponsiveListItemFlexColumnRenderer")?.jsonObject
            ?.get("text")?.let { extractText(it) }.orEmpty()

        return TrackDto(
            id = videoId,
            title = title,
            artistName = subtitle.substringBefore(" •").ifBlank { "Unknown Artist" },
            artworkUrl = extractThumbnail(item),
            sourceType = "youtube",
        )
    }

    private fun parseTwoRowItem(
        item: JsonObject,
        tracks: MutableList<TrackDto>,
        albums: MutableList<AlbumDto>,
        artists: MutableList<ArtistDto>,
        playlists: MutableList<PlaylistDto>,
    ) {
        val title = extractText(item["title"]) ?: return
        val subtitle = extractText(item["subtitle"]).orEmpty()
        val artwork = extractThumbnail(item)
        val nav = item["navigationEndpoint"]?.jsonObject ?: return

        val videoId = nav["watchEndpoint"]?.jsonObject?.get("videoId")?.jsonPrimitive?.contentOrNull
        if (videoId != null) {
            tracks.add(TrackDto(id = videoId, title = title, artistName = subtitle, artworkUrl = artwork))
            return
        }

        val browseEndpoint = nav["browseEndpoint"]?.jsonObject ?: return
        val browseId = browseEndpoint["browseId"]?.jsonPrimitive?.contentOrNull ?: return
        when {
            browseId.startsWith("MPREb_") -> albums.add(
                AlbumDto(id = browseId, title = title, artistName = subtitle, artworkUrl = artwork)
            )
            browseId.startsWith("UC") -> artists.add(
                ArtistDto(id = browseId, name = title, imageUrl = artwork, subscribers = subtitle)
            )
            browseId.startsWith("VL") || browseId.startsWith("PL") -> playlists.add(
                PlaylistDto(id = browseId, title = title, description = subtitle, artworkUrl = artwork)
            )
        }
    }

    private fun findObjectByKey(element: JsonElement?, key: String): JsonObject? {
        when (element) {
            is JsonObject -> {
                element[key]?.jsonObject?.let { return it }
                for (v in element.values) {
                    findObjectByKey(v, key)?.let { return it }
                }
            }
            is JsonArray -> {
                for (v in element) {
                    findObjectByKey(v, key)?.let { return it }
                }
            }
            else -> Unit
        }
        return null
    }

    private fun extractText(element: JsonElement?): String? {
        val obj = element as? JsonObject ?: return null
        obj["simpleText"]?.jsonPrimitive?.contentOrNull?.let { return it }
        val runs = obj["runs"]?.jsonArray ?: return null
        val joined = runs.mapNotNull { it.jsonObject["text"]?.jsonPrimitive?.contentOrNull }.joinToString("")
        return joined.ifBlank { null }
    }

    private fun extractThumbnail(obj: JsonObject?): String {
        if (obj == null) return ""
        val thumbs = findObjectByKey(obj, "thumbnails")
        // Thumbnails is usually an array under thumbnailRenderer -> musicThumbnailRenderer -> thumbnail -> thumbnails
        val array = obj["thumbnail"]?.jsonObject
            ?.get("musicThumbnailRenderer")?.jsonObject
            ?.get("thumbnail")?.jsonObject
            ?.get("thumbnails")?.jsonArray
            ?: thumbs?.get("thumbnails")?.jsonArray
            ?: return ""
        return array.lastOrNull()?.jsonObject?.get("url")?.jsonPrimitive?.contentOrNull.orEmpty()
    }

    private fun webRemixContext(): JsonObject = buildJsonObject {
        put("client", buildJsonObject {
            put("clientName", "WEB_REMIX")
            put("clientVersion", WEB_REMIX_VERSION)
            put("hl", "en")
            put("gl", "US")
        })
    }

    private fun androidMusicContext(): JsonObject = buildJsonObject {
        put("client", buildJsonObject {
            put("clientName", "ANDROID_MUSIC")
            put("clientVersion", ANDROID_MUSIC_VERSION)
            put("androidSdkVersion", 34)
            put("hl", "en")
            put("gl", "US")
        })
    }
}
