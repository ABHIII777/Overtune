package com.overtune.streaming

import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.serialization.json.Json
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.serialization.json.JsonArray
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.serialization.json.JsonElement
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.doubleOrNull
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.longOrNull
import kotlinx.serialization.json.put
import java.net.URLEncoder
import java.security.MessageDigest
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.atomic.AtomicReference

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
    private val visitorDataRef = AtomicReference("")
    private val cookieRef = AtomicReference("")
    private val preferredClientIdx = AtomicInteger(0)
    private val streamCache = ConcurrentHashMap<String, MediaSourceDto>()

    companion object {
        private const val BASE_URL = "https://music.youtube.com/youtubei/v1"
        private const val ORIGIN = "https://music.youtube.com"
        private const val ALBUM_SEARCH_PARAMS = "EgWKAQIYAWoMEAMQBBAJEAoQBRAV"
        private const val PLAYLIST_SEARCH_PARAMS = "EgWKAQIoAWoMEAMQBBAJEAoQBRAV"
        private const val WEB_REMIX_VERSION = "1.20250212.01.00"
        private const val ANDROID_MUSIC_VERSION = "7.29.52"
        private const val ANDROID_VR_VERSION = "1.62.27"
        private const val TVHTML5_VERSION = "7.20250212.14.00"
        private const val IOS_VERSION = "20.10.4"
        private const val WEB_UA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36"
        private const val ANDROID_VR_UA = "com.google.android.apps.youtube.vr.oculus/$ANDROID_VR_VERSION (Linux; U; Android 12L; eureka-user Build/SQ3A.220605.009.A1) gzip"
        private const val IOS_UA = "com.google.ios.youtube/$IOS_VERSION (iPhone16,2; U; CPU iOS 18_3 like Mac OS X;)"
        private const val ANDROID_UA = "com.google.android.apps.youtube.music/$ANDROID_MUSIC_VERSION (Linux; U; Android 14)"
    }

    fun setAuthCookie(cookie: String) {
        val cleaned = cookie.trim()
        if (cleaned.isEmpty() || cleaned.length > 16384 || cleaned.any { it == '\r' || it == '\n' || it == '\u0000' }) {
            throw AdapterException(-32602, "Invalid authentication cookie format", "invalid_params", false)
        }
        cookieRef.set(cleaned)
    }

    fun clearAuth() {
        cookieRef.set("")
    }

    fun authStatus(): AuthStatusDto = AuthStatusDto(
        authenticated = cookieRef.get().isNotBlank(),
        hasVisitorData = visitorDataRef.get().isNotBlank(),
    )

    suspend fun search(query: String, continuation: String = ""): SearchResultsDto {
        if (continuation.isNotBlank()) {
            val payload = buildJsonObject {
                put("context", webRemixContext())
                put("continuation", continuation)
            }
            val encoded = URLEncoder.encode(continuation, Charsets.UTF_8)
            val root = postRawEndpoint("search?continuation=$encoded&prettyPrint=false", payload, WEB_UA)
            return parseSearchResults(root)
        }

        return coroutineScope {
            val generalDeferred = async {
                runCatching {
                    val payload = buildJsonObject {
                        put("context", webRemixContext())
                        put("query", query)
                    }
                    parseSearchResults(postRawEndpoint("search?prettyPrint=false", payload, WEB_UA))
                }
            }
            val albumsDeferred = async {
                runCatching {
                    val payload = buildJsonObject {
                        put("context", webRemixContext())
                        put("query", query)
                        put("params", ALBUM_SEARCH_PARAMS)
                    }
                    parseSearchResults(postRawEndpoint("search?prettyPrint=false", payload, WEB_UA))
                }
            }

            val generalRes = generalDeferred.await()
            val albumsRes = albumsDeferred.await()

            if (generalRes.isFailure && albumsRes.isFailure) {
                throw generalRes.exceptionOrNull()
                    ?: albumsRes.exceptionOrNull()
                    ?: AdapterException(-32000, "Search failed", "provider_error", true)
            }

            val base = generalRes.getOrNull() ?: SearchResultsDto()
            val albumOnly = albumsRes.getOrNull() ?: SearchResultsDto()
            val mergedAlbums = (base.albums + albumOnly.albums).distinctBy { it.id }

            base.copy(albums = mergedAlbums)
        }
    }

    suspend fun searchPlaylists(query: String): List<PlaylistDto> {
        val q = query.trim()
        if (q.isEmpty()) return emptyList()
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("query", q)
            put("params", PLAYLIST_SEARCH_PARAMS)
        }
        val root = postRawEndpoint("search?prettyPrint=false", payload, WEB_UA)
        return parseSearchResults(root).playlists.distinctBy { it.id }
    }

    suspend fun searchSuggestions(query: String): List<String> {
        val q = query.trim()
        if (q.isEmpty()) return emptyList()
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("input", q)
        }
        val root = postJson("music/get_search_suggestions", payload)
        val out = mutableListOf<String>()
        collectSuggestionQueries(root, out)
        return out.distinct().take(8)
    }

    suspend fun getRadio(videoId: String): List<TrackDto> {
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("videoId", videoId)
            put("playlistId", "RDAMVM$videoId")
        }
        val root = postJson("next", payload)
        val tracks = mutableListOf<TrackDto>()
        collectRadioTracks(root, tracks)
        return tracks.distinctBy { it.id }.filter { it.id != videoId }.take(20)
    }

    private fun collectSuggestionQueries(element: JsonElement?, out: MutableList<String>) {
        when (element) {
            is JsonObject -> {
                element["searchSuggestionRenderer"]?.jsonObject?.let { s ->
                    extractText(s["suggestion"])?.let { out.add(it) }
                }
                element.values.forEach { collectSuggestionQueries(it, out) }
            }
            is JsonArray -> element.forEach { collectSuggestionQueries(it, out) }
            else -> Unit
        }
    }

    private fun collectRadioTracks(element: JsonElement?, out: MutableList<TrackDto>) {
        when (element) {
            is JsonObject -> {
                element["playlistPanelVideoRenderer"]?.jsonObject?.let { item ->
                    val vid = item["videoId"]?.jsonPrimitive?.contentOrNull
                    val title = extractText(item["title"])
                    if (!vid.isNullOrBlank() && !title.isNullOrBlank()) {
                        val credits = extractArtistCreditsFromRuns(item["longBylineText"])
                            .ifEmpty { extractArtistCreditsFromRuns(item["shortBylineText"]) }
                        val rawArtist = extractText(item["longBylineText"])?.substringBefore(" •")
                            ?: extractText(item["shortBylineText"])
                            ?: "Unknown Artist"
                        val artistName = if (credits.size > 1) {
                            credits.joinToString(" & ") { it.name }
                        } else {
                            credits.firstOrNull()?.name ?: rawArtist
                        }
                        val durText = extractText(item["lengthText"]).orEmpty()
                        out.add(
                            TrackDto(
                                id = vid,
                                title = title,
                                artistId = credits.firstOrNull()?.id.orEmpty(),
                                artistName = artistName,
                                artists = credits,
                                durationMs = parseDurationMs(durText) ?: 0L,
                                artworkUrl = extractThumbnail(item),
                                sourceType = "youtube",
                            )
                        )
                    }
                }
                element.values.forEach { collectRadioTracks(it, out) }
            }
            is JsonArray -> element.forEach { collectRadioTracks(it, out) }
            else -> Unit
        }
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
        val explorePayload = buildJsonObject {
            put("context", webRemixContext())
            put("browseId", "FEmusic_explore")
        }
        val exploreRoot = postJson("browse", explorePayload)
        val exploreFeed = parseExploreFeed(exploreRoot)

        // Fetch YouTube Music Charts (most streamed songs) if available.
        val chartTracks = runCatching {
            val chartsPayload = buildJsonObject {
                put("context", webRemixContext())
                put("browseId", "FEmusic_charts")
            }
            val chartsRoot = postJson("browse", chartsPayload)
            val tracks = mutableListOf<TrackDto>()
            collectMusicItems(chartsRoot, tracks, mutableListOf(), mutableListOf(), mutableListOf())
            tracks.distinctBy { it.id }.take(20)
        }.getOrDefault(emptyList())

        return if (chartTracks.isNotEmpty()) {
            exploreFeed.copy(topTracks = chartTracks)
        } else {
            exploreFeed
        }
    }

    suspend fun getAlbum(browseId: String): AlbumDto {
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("browseId", browseId)
        }
        val root = postJson("browse", payload)
        val album = parseAlbum(browseId, root)

        val audioPlaylistId = extractAlbumAudioPlaylistId(root)
        if (!audioPlaylistId.isNullOrBlank()) {
            val playlistTracks = try {
                getPlaylist("VL$audioPlaylistId").tracks
            } catch (e: kotlinx.coroutines.CancellationException) {
                throw e
            } catch (_: Exception) {
                emptyList()
            }
            if (playlistTracks.isNotEmpty()) {
                val reconciled = reconcileAlbumAudioTracks(album.tracks, playlistTracks)
                return album.copy(trackCount = reconciled.size, tracks = reconciled)
            }
        }
        return album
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
        val normalized = if (browseId.startsWith("PL")) "VL$browseId" else browseId
        val payload = buildJsonObject {
            put("context", webRemixContext())
            put("browseId", normalized)
        }
        val root = postJson("browse", payload)
        return parsePlaylist(browseId, root)
    }

    suspend fun getLyrics(videoId: String): LyricsDto {
        val nextPayload = buildJsonObject {
            put("context", webRemixContext())
            put("videoId", videoId)
        }
        val nextRoot = postJson("next", nextPayload)
        val lyricsBrowseId = findLyricsBrowseId(nextRoot)
            ?: return LyricsDto(trackId = videoId, available = false)

        // The logged-out WEB_REMIX lyrics page only exposes plain lyrics.
        // ANDROID_MUSIC returns timedLyricsData (line-level cue ranges) for the
        // same lyrics browse id, so prefer it and fall back to WEB_REMIX.
        val androidBrowsePayload = buildJsonObject {
            put("context", androidMusicContext())
            put("browseId", lyricsBrowseId)
        }
        val androidResult = try {
            parseLyricsBrowse(videoId, postJson("browse", androidBrowsePayload))
        } catch (e: kotlinx.coroutines.CancellationException) {
            throw e
        } catch (_: Exception) {
            null
        }
        if (androidResult?.available == true) {
            return androidResult
        }

        val browsePayload = buildJsonObject {
            put("context", webRemixContext())
            put("browseId", lyricsBrowseId)
        }
        val browseRoot = postJson("browse", browsePayload)
        return parseLyricsBrowse(videoId, browseRoot)
    }

    suspend fun resolveTrack(videoId: String, quality: String = "high", forceRefresh: Boolean = false): MediaSourceDto {
        val cacheKey = "$videoId|${quality.lowercase()}"
        if (!forceRefresh) {
            streamCache[cacheKey]?.let { cached ->
                if (cached.expiresAtEpochMs > clockMs() + 60_000L) {
                    return cached
                }
                streamCache.remove(cacheKey)
            }
        }

        val attempts: List<Pair<JsonObject, String>> = listOf(
            androidVrContext() to ANDROID_VR_UA,
            tvHtml5Context() to WEB_UA,
            androidMusicContext() to ANDROID_UA,
            iosContext() to IOS_UA,
        )
        val startIdx = preferredClientIdx.get().coerceIn(0, attempts.lastIndex)
        val orderedIndices = (0 until attempts.size).map { (startIdx + it) % attempts.size }

        var lastError: AdapterException? = null
        for (idx in orderedIndices) {
            val (ctx, ua) = attempts[idx]
            val payload = buildJsonObject {
                put("context", ctx)
                put("videoId", videoId)
                put("contentCheckOk", true)
                put("racyCheckOk", true)
            }
            try {
                val root = postJson("player", payload, userAgent = ua)
                val resolved = parseMediaSource(videoId, root, quality, ua)
                preferredClientIdx.set(idx)
                if (streamCache.size >= 128) {
                    streamCache.clear()
                }
                streamCache[cacheKey] = resolved
                return resolved
            } catch (e: AdapterException) {
                lastError = e
                if (e.category == "drm_protected") {
                    throw e
                }
            }
        }
        throw lastError ?: AdapterException(-32012, "Unable to resolve playable audio stream", "stream_unavailable", false)
    }

    private suspend fun postJson(
        endpoint: String,
        payload: JsonObject,
        userAgent: String = WEB_UA,
    ): JsonObject = postRawEndpoint("$endpoint?prettyPrint=false", payload, userAgent)

    private suspend fun postRawEndpoint(
        endpointWithQuery: String,
        payload: JsonObject,
        userAgent: String,
    ): JsonObject {
        val url = "$BASE_URL/$endpointWithQuery"
        val headers = mutableMapOf(
            "Content-Type" to "application/json",
            "User-Agent" to userAgent,
            "Origin" to ORIGIN,
            "Referer" to "$ORIGIN/",
        )
        visitorDataRef.get().takeIf { it.isNotBlank() }?.let {
            headers["X-Goog-Visitor-Id"] = it
        }
        val cookie = cookieRef.get()
        if (cookie.isNotBlank()) {
            headers["Cookie"] = cookie
            extractSapisid(cookie)?.let { sapisid ->
                headers["Authorization"] = computeSapisidHash(sapisid)
                headers["X-Origin"] = ORIGIN
            }
        }

        val resp = try {
            transport.post(url, payload.toString(), headers)
        } catch (e: kotlinx.coroutines.CancellationException) {
            throw e
        } catch (e: Exception) {
            throw AdapterException(
                code = -32001,
                message = "Network request failed: ${describeNetworkError(e)}",
                category = "network",
                retryable = true,
            )
        }

        if (resp.statusCode == 429) {
            throw AdapterException(-32002, "Rate limited by upstream service", "rate_limited", retryable = true)
        }
        if (resp.statusCode == 401 || resp.statusCode == 403) {
            throw AdapterException(-32006, "Authentication required or expired", "auth_required", retryable = false)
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

        val parsed = try {
            json.parseToJsonElement(resp.body).jsonObject
        } catch (e: Exception) {
            throw AdapterException(-32005, "Invalid JSON from upstream: ${e.message}", "parse_error", retryable = false)
        }

        parsed["responseContext"]?.jsonObject?.get("visitorData")?.jsonPrimitive?.contentOrNull?.let { vd ->
            if (vd.isNotBlank()) visitorDataRef.compareAndSet("", vd)
        }
        return parsed
    }

    private fun describeNetworkError(e: Throwable): String {
        val type = e::class.simpleName ?: "Exception"
        val rawDetail = e.message?.takeIf { it.isNotBlank() }
            ?: e.cause?.let { cause ->
                val causeType = cause::class.simpleName ?: "Cause"
                val causeMsg = cause.message?.takeIf { it.isNotBlank() }
                if (causeMsg != null) "$causeType: $causeMsg" else causeType
            }
            ?: "connection error"
        val sanitized = rawDetail.replace(Regex("\\?[^\\s]+"), "")
        return "$type: $sanitized"
    }

    internal fun parseMediaSource(
        videoId: String,
        root: JsonObject,
        quality: String = "high",
        userAgent: String = IOS_UA,
    ): MediaSourceDto {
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
            .sortedWith(
                compareByDescending<JsonObject> { it["bitrate"]?.jsonPrimitive?.intOrNull ?: 0 }
                    .thenByDescending {
                        val mime = it["mimeType"]?.jsonPrimitive?.contentOrNull.orEmpty()
                        if (mime.startsWith("audio/webm")) 1 else 0
                    },
            )

        if (audioFormats.isEmpty()) {
            throw AdapterException(
                code = -32012,
                message = "No direct playable audio stream available (ciphered or SABR-only)",
                category = "stream_unsupported",
                retryable = false,
            )
        }

        val selected = when (quality.lowercase()) {
            "low" -> audioFormats.last()
            "medium" -> audioFormats[audioFormats.size / 2]
            else -> audioFormats.first()
        }

        val url = selected["url"]!!.jsonPrimitive.content.trim()
        if (!url.startsWith("https://") && !url.startsWith("http://")) {
            throw AdapterException(-32013, "Resolved stream URL has unsupported scheme", "stream_unsupported", false)
        }
        val mime = selected["mimeType"]?.jsonPrimitive?.contentOrNull ?: "audio/mp4"
        val bitrate = selected["bitrate"]?.jsonPrimitive?.intOrNull ?: 0
        val sampleRate = selected["audioSampleRate"]?.jsonPrimitive?.contentOrNull?.toIntOrNull() ?: 48000
        val contentLength = selected["contentLength"]?.jsonPrimitive?.contentOrNull?.toLongOrNull() ?: 0L
        val lengthSec = root["videoDetails"]?.jsonObject?.get("lengthSeconds")?.jsonPrimitive?.contentOrNull?.toLongOrNull() ?: 0L
        val loudnessDb = root["playerConfig"]?.jsonObject
            ?.get("audioConfig")?.jsonObject
            ?.get("loudnessDb")?.jsonPrimitive?.doubleOrNull ?: 0.0

        return MediaSourceDto(
            trackId = videoId,
            url = url,
            mimeType = mime.substringBefore(";"),
            bitrateBps = bitrate,
            sampleRateHz = sampleRate,
            durationMs = lengthSec * 1000L,
            loudnessDb = loudnessDb,
            contentLength = contentLength,
            expiresAtEpochMs = clockMs() + (expiresInSec * 1000L),
            isSegmented = false,
            headers = mapOf("User-Agent" to userAgent),
        )
    }

    internal fun parseSearchResults(root: JsonObject): SearchResultsDto {
        val tracks = mutableListOf<TrackDto>()
        val albums = mutableListOf<AlbumDto>()
        val artists = mutableListOf<ArtistDto>()
        val playlists = mutableListOf<PlaylistDto>()

        collectMusicItems(root, tracks, albums, artists, playlists)
        val continuation = findObjectByKey(root, "nextContinuationData")
            ?.get("continuation")?.jsonPrimitive?.contentOrNull.orEmpty()

        return SearchResultsDto(
            tracks = tracks.distinctBy { it.id },
            albums = albums.distinctBy { it.id },
            artists = artists.distinctBy { it.id },
            playlists = playlists.distinctBy { it.id },
            continuation = continuation,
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
        val headerCredits = extractArtistCreditsFromRuns(header?.get("straplineTextOne"))
            .ifEmpty { extractArtistCreditsFromRuns(header?.get("subtitle")) }
        val rawArtist = extractText(header?.get("straplineTextOne"))
            ?: extractText(header?.get("subtitle"))
            ?: tracks.firstOrNull()?.artistName.orEmpty()
        val artistName = if (headerCredits.size > 1) {
            headerCredits.joinToString(" & ") { it.name }
        } else {
            headerCredits.firstOrNull()?.name ?: rawArtist
        }
        val artwork = extractThumbnail(header)
        val enrichedTracks = tracks.distinctBy { it.id }.map { t ->
            val withArt = if (t.artworkUrl.isBlank()) t.copy(artworkUrl = artwork, albumId = id, albumTitle = title)
            else t.copy(albumId = id, albumTitle = title)
            if (withArt.artists.isEmpty() && headerCredits.isNotEmpty()) {
                withArt.copy(
                    artistId = headerCredits.first().id,
                    artistName = withArt.artistName.ifBlank { artistName },
                    artists = headerCredits,
                )
            } else {
                withArt
            }
        }
        return AlbumDto(
            id = id,
            title = title,
            artistId = headerCredits.firstOrNull()?.id.orEmpty(),
            artistName = artistName,
            artists = headerCredits,
            artworkUrl = artwork,
            trackCount = enrichedTracks.size,
            tracks = enrichedTracks,
        )
    }

    internal fun extractAlbumAudioPlaylistId(root: JsonElement): String? {
        when (root) {
            is JsonObject -> {
                val pid = root["playlistId"]?.jsonPrimitive?.contentOrNull
                if (pid != null && pid.startsWith("OLAK5uy_")) {
                    return pid
                }
                for (value in root.values) {
                    extractAlbumAudioPlaylistId(value)?.let { return it }
                }
            }
            is JsonArray -> {
                for (elem in root) {
                    extractAlbumAudioPlaylistId(elem)?.let { return it }
                }
            }
            else -> Unit
        }
        return null
    }

    internal fun reconcileAlbumAudioTracks(
        albumTracks: List<TrackDto>,
        audioTracks: List<TrackDto>,
    ): List<TrackDto> {
        if (albumTracks.isEmpty() || audioTracks.isEmpty()) return albumTracks

        val normalizeTitle: (String) -> String = { raw ->
            raw.lowercase()
                .replace(Regex("""[^\p{L}\p{N}\s]"""), " ")
                .replace(Regex("""\s+"""), " ")
                .trim()
        }

        val audioByTitle = HashMap<String, MutableList<TrackDto>>()
        for (at in audioTracks) {
            val key = normalizeTitle(at.title)
            if (key.isNotBlank()) {
                audioByTitle.getOrPut(key) { mutableListOf() }.add(at)
            }
        }

        return albumTracks.mapIndexed { idx, track ->
            val targetTitle = normalizeTitle(track.title)
            val byIndex = audioTracks.getOrNull(idx)
            val matched = when {
                byIndex != null && normalizeTitle(byIndex.title) == targetTitle -> byIndex
                else -> audioByTitle[targetTitle]?.firstOrNull()
            }
            if (matched != null && matched.id.isNotBlank() && matched.id != track.id) {
                track.copy(
                    id = matched.id,
                    durationMs = if (track.durationMs > 0) track.durationMs else matched.durationMs,
                )
            } else {
                track
            }
        }
    }

    internal fun parseArtist(id: String, root: JsonObject): ArtistDto {
        val header = findObjectByKey(root, "musicImmersiveHeaderRenderer")
            ?: findObjectByKey(root, "musicVisualHeaderRenderer")
        val name = extractText(header?.get("title")) ?: "Artist"
        val desc = extractText(header?.get("description")) ?: ""
        val subs = extractText(header?.get("subscriptionButton")?.jsonObject?.get("subscribeButtonRenderer")?.jsonObject?.get("subscriberCountText")) ?: ""
        val imageUrl = extractThumbnail(header)

        val tracks = mutableListOf<TrackDto>()
        val albums = mutableListOf<AlbumDto>()
        val related = mutableListOf<ArtistDto>()
        val playlists = mutableListOf<PlaylistDto>()
        collectMusicItems(root, tracks, albums, related, playlists)

        return ArtistDto(
            id = id,
            name = name,
            imageUrl = imageUrl,
            subscribers = subs,
            description = desc,
            topTracks = tracks.distinctBy { it.id }.take(15),
            albums = albums.distinctBy { it.id },
            relatedArtists = related.distinctBy { it.id }.filter { it.id != id }.take(12),
            playlists = playlists.distinctBy { it.id }.take(10),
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
        val deduped = tracks.distinctBy { it.id }.map { t ->
            val resolvedArt = if (t.artworkUrl.isBlank()) artwork else upgradeArtworkUrl(t.artworkUrl)
            if (resolvedArt != t.artworkUrl) t.copy(artworkUrl = resolvedArt) else t
        }
        return PlaylistDto(
            id = id,
            title = title,
            description = desc,
            artworkUrl = artwork,
            trackCount = deduped.size,
            tracks = deduped,
        )
    }

    private fun findLyricsBrowseId(nextRoot: JsonObject): String? {
        val tabs = findObjectByKey(nextRoot, "tabs")
        val jsonStr = nextRoot.toString()
        val match = Regex(""""browseId"\s*:\s*"(MPLYt_[^"]+)"""").find(jsonStr)
        if (match != null) {
            return match.groupValues[1]
        }
        if (tabs != null) {
            val browseId = findObjectByKey(tabs, "browseEndpoint")?.get("browseId")?.jsonPrimitive?.contentOrNull
            if (browseId?.startsWith("MPLY") == true) return browseId
        }
        return null
    }

    internal fun parseLyricsBrowse(videoId: String, root: JsonObject): LyricsDto {
        // Lyrics payloads have shipped under both musicTimedLyricsRenderer and
        // contents.elementRenderer...timedLyricsModel.lyricsData. Locate the
        // first timedLyricsData array regardless of wrapper shape.
        val dataArr = findArrayByKey(root, "timedLyricsData")
        if (dataArr != null) {
            val lrcBuilder = StringBuilder()
            val plainBuilder = StringBuilder()
            var hasNonZeroTimestamp = false
            dataArr.forEach { elem ->
                val obj = elem.jsonObject
                val line = obj["lyricLine"]?.jsonPrimitive?.contentOrNull.orEmpty()
                val startMs = obj["cueRange"]?.jsonObject?.get("startTimeMilliseconds")?.jsonPrimitive?.longOrNull ?: 0L
                if (startMs > 0L) {
                    hasNonZeroTimestamp = true
                }
                if (line.isNotBlank()) {
                    val mins = startMs / 60000
                    val secs = (startMs % 60000) / 1000
                    val cs = (startMs % 1000) / 10
                    lrcBuilder.append("[%02d:%02d.%02d]%s\n".format(mins, secs, cs, line))
                    plainBuilder.append(line).append('\n')
                }
            }
            val lrc = lrcBuilder.toString().trim()
            val plainText = plainBuilder.toString().trim()
            if (plainText.isNotBlank()) {
                return if (hasNonZeroTimestamp && lrc.isNotBlank()) {
                    LyricsDto(
                        trackId = videoId,
                        plainLyrics = plainText,
                        syncedLrc = lrc,
                        source = "youtube-music-synced",
                        available = true,
                    )
                } else {
                    LyricsDto(
                        trackId = videoId,
                        plainLyrics = plainText,
                        syncedLrc = "",
                        source = "youtube-music",
                        available = true,
                    )
                }
            }
        }

        val shelf = findObjectByKey(root, "musicDescriptionShelfRenderer")
        val plain = extractText(shelf?.get("description"))?.trim().orEmpty()
        val footer = extractText(shelf?.get("footer")) ?: "youtube-music"
        return if (plain.isNotBlank()) {
            LyricsDto(
                trackId = videoId,
                plainLyrics = plain,
                source = footer,
                available = true,
            )
        } else {
            LyricsDto(trackId = videoId, available = false)
        }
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
                    val track = parseResponsiveItem(item)
                    if (track != null) {
                        tracks.add(track)
                    } else {
                        parseResponsiveBrowseItem(item, albums, artists, playlists)
                    }
                }
                element["musicTwoRowItemRenderer"]?.jsonObject?.let { item ->
                    parseTwoRowItem(item, tracks, albums, artists, playlists)
                }
                element["musicCardShelfRenderer"]?.jsonObject?.let { card ->
                    parseCardShelfItem(card, tracks, albums, artists, playlists)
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

    private fun parseResponsiveBrowseItem(
        item: JsonObject,
        albums: MutableList<AlbumDto>,
        artists: MutableList<ArtistDto>,
        playlists: MutableList<PlaylistDto>,
    ) {
        val browseId = item["navigationEndpoint"]?.jsonObject
            ?.get("browseEndpoint")?.jsonObject
            ?.get("browseId")?.jsonPrimitive?.contentOrNull
            ?: return
        val cols = item["flexColumns"]?.jsonArray ?: return
        val title = cols.getOrNull(0)?.jsonObject
            ?.get("musicResponsiveListItemFlexColumnRenderer")?.jsonObject
            ?.get("text")?.let { extractText(it) } ?: return
        val subtitleObj = cols.getOrNull(1)?.jsonObject
            ?.get("musicResponsiveListItemFlexColumnRenderer")?.jsonObject
            ?.get("text")?.jsonObject
        val subtitle = extractText(subtitleObj).orEmpty()
        val artwork = extractThumbnail(item)

        when {
            browseId.startsWith("MPREb_") -> {
                val credits = extractArtistCreditsFromRuns(subtitleObj)
                val releaseYear = extractYearFromRuns(subtitleObj)
                val fallbackArtist = extractFallbackArtistFromSubtitle(subtitle)
                val artistName = if (credits.isNotEmpty()) {
                    credits.joinToString(" & ") { it.name }
                } else {
                    fallbackArtist
                }
                albums.add(
                    AlbumDto(
                        id = browseId,
                        title = title,
                        artistId = credits.firstOrNull { it.id.isNotBlank() }?.id.orEmpty(),
                        artistName = artistName,
                        artists = credits,
                        releaseYear = releaseYear,
                        artworkUrl = artwork,
                    )
                )
            }
            browseId.startsWith("UC") -> {
                artists.add(
                    ArtistDto(
                        id = browseId,
                        name = title,
                        imageUrl = artwork,
                        subscribers = subtitle,
                    )
                )
            }
            browseId.startsWith("VL") || browseId.startsWith("PL") || browseId.startsWith("RD") -> {
                playlists.add(
                    PlaylistDto(
                        id = browseId,
                        title = title,
                        description = subtitle,
                        artworkUrl = artwork,
                    )
                )
            }
        }
    }

    private fun parseCardShelfItem(
        card: JsonObject,
        tracks: MutableList<TrackDto>,
        albums: MutableList<AlbumDto>,
        artists: MutableList<ArtistDto>,
        playlists: MutableList<PlaylistDto>,
    ) {
        val titleObj = card["title"]?.jsonObject ?: return
        val title = extractText(titleObj) ?: return
        val subtitleObj = card["subtitle"]?.jsonObject
        val subtitle = extractText(subtitleObj).orEmpty()
        val artwork = extractThumbnail(card)
        val nav = titleObj["runs"]?.jsonArray?.firstOrNull()?.jsonObject
            ?.get("navigationEndpoint")?.jsonObject
            ?: card["onTap"]?.jsonObject
            ?: return

        val videoId = nav["watchEndpoint"]?.jsonObject?.get("videoId")?.jsonPrimitive?.contentOrNull
        if (videoId != null) {
            val credits = extractArtistCreditsFromRuns(subtitleObj)
            val fallbackArtist = extractFallbackArtistFromSubtitle(subtitle)
            val durationMs = extractDurationFromTextObj(subtitleObj) ?: 0L
            tracks.add(
                TrackDto(
                    id = videoId,
                    title = title,
                    artistId = credits.firstOrNull { it.id.isNotBlank() }?.id.orEmpty(),
                    artistName = if (credits.isNotEmpty()) credits.joinToString(" & ") { it.name } else fallbackArtist,
                    artists = credits,
                    durationMs = durationMs,
                    artworkUrl = artwork,
                )
            )
            return
        }

        val browseId = nav["browseEndpoint"]?.jsonObject?.get("browseId")?.jsonPrimitive?.contentOrNull ?: return
        when {
            browseId.startsWith("MPREb_") -> {
                val credits = extractArtistCreditsFromRuns(subtitleObj)
                albums.add(
                    AlbumDto(
                        id = browseId,
                        title = title,
                        artistId = credits.firstOrNull { it.id.isNotBlank() }?.id.orEmpty(),
                        artistName = if (credits.isNotEmpty()) credits.joinToString(" & ") { it.name } else extractFallbackArtistFromSubtitle(subtitle),
                        artists = credits,
                        releaseYear = extractYearFromRuns(subtitleObj),
                        artworkUrl = artwork,
                    )
                )
            }
            browseId.startsWith("UC") -> artists.add(
                ArtistDto(id = browseId, name = title, imageUrl = artwork, subscribers = subtitle)
            )
            browseId.startsWith("VL") || browseId.startsWith("PL") || browseId.startsWith("RD") -> playlists.add(
                PlaylistDto(id = browseId, title = title, description = subtitle, artworkUrl = artwork)
            )
        }
    }

    private fun extractYearFromRuns(textObj: JsonElement?): Int {
        val runs = (textObj as? JsonObject)?.get("runs")?.jsonArray ?: return 0
        val yearRegex = Regex("""^(19|20)\d{2}$""")
        for (r in runs) {
            val text = r.jsonObject["text"]?.jsonPrimitive?.contentOrNull.orEmpty().trim()
            if (yearRegex.matches(text)) {
                return text.toIntOrNull() ?: 0
            }
        }
        return 0
    }

    private fun extractFallbackArtistFromSubtitle(subtitle: String): String {
        val typeLabels = setOf("Song", "Video", "Single", "EP", "Album", "Playlist", "Artist")
        val yearRegex = Regex("""^(19|20)\d{2}$""")
        val parts = subtitle.split("•").map { it.trim() }.filter { it.isNotBlank() }
        return parts.firstOrNull { p ->
            p !in typeLabels && !yearRegex.matches(p) && parseDurationMs(p) == null && !p.endsWith("plays") && !p.endsWith("views")
        } ?: ""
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
        val subtitleObj = cols.getOrNull(1)?.jsonObject
            ?.get("musicResponsiveListItemFlexColumnRenderer")?.jsonObject
            ?.get("text")?.jsonObject
        val subtitle = extractText(subtitleObj).orEmpty()

        val runs = subtitleObj?.get("runs")?.jsonArray
        val artistCredits = extractArtistCreditsFromRuns(subtitleObj).toMutableList()
        var artistId = artistCredits.firstOrNull { it.id.isNotBlank() }?.id.orEmpty()
        var artistName = ""
        var albumId = ""
        var albumTitle = ""
        var durationMs = extractResponsiveItemDurationMs(item, cols)
        val typeLabels = setOf("Song", "Video", "Single", "EP", "Album", "Playlist", "Artist")

        runs?.forEach { r ->
            val obj = r.jsonObject
            val text = obj["text"]?.jsonPrimitive?.contentOrNull.orEmpty().trim()
            val browseId = obj["navigationEndpoint"]?.jsonObject?.get("browseEndpoint")?.jsonObject?.get("browseId")?.jsonPrimitive?.contentOrNull
            if (browseId != null) {
                if (browseId.startsWith("MPREb_") && albumId.isBlank()) {
                    albumId = browseId
                    albumTitle = text
                }
            } else if (artistName.isBlank() && text.isNotBlank() && text != "•" && text != "&" && text != "," && text !in typeLabels && parseDurationMs(text) == null && !text.endsWith("plays") && !text.endsWith("views")) {
                artistName = text
            }
        }

        if (artistCredits.isNotEmpty()) {
            artistName = artistCredits.joinToString(" & ") { it.name }
        }

        return TrackDto(
            id = videoId,
            title = title,
            artistId = artistId,
            artistName = artistName.ifBlank { subtitle.substringBefore(" •").ifBlank { "Unknown Artist" } },
            artists = artistCredits,
            albumId = albumId,
            albumTitle = albumTitle,
            durationMs = durationMs,
            artworkUrl = extractThumbnail(item),
            sourceType = "youtube",
        )
    }

    private fun extractArtistCreditsFromRuns(textObj: JsonElement?): List<ArtistCreditDto> {
        val runs = (textObj as? JsonObject)?.get("runs")?.jsonArray ?: return emptyList()
        val credits = mutableListOf<ArtistCreditDto>()
        val typeLabels = setOf("Song", "Video", "Single", "EP", "Album", "Playlist", "Artist")
        val sepTokens = setOf("&", ",", "x", "feat.", "ft.", "featuring", "with")
        var currentRole = "primary"
        var expectArtist = true
        val yearRegex = Regex("""^\d{4}$""")
        for (r in runs) {
            val obj = r.jsonObject
            val text = obj["text"]?.jsonPrimitive?.contentOrNull.orEmpty().trim()
            if (text.isBlank()) continue
            val lower = text.lowercase()
            if (text == "•") {
                expectArtist = credits.isEmpty()
                continue
            }
            if (lower in sepTokens || lower.startsWith("feat.") || lower.startsWith("ft.") || lower.startsWith("featuring")) {
                if (lower.contains("feat") || lower.startsWith("ft.")) {
                    currentRole = "featured"
                }
                if (credits.isNotEmpty()) {
                    expectArtist = true
                }
                continue
            }
            val browseId = obj["navigationEndpoint"]?.jsonObject
                ?.get("browseEndpoint")?.jsonObject
                ?.get("browseId")?.jsonPrimitive?.contentOrNull
            if (browseId != null && browseId.startsWith("UC")) {
                if (credits.none { it.id == browseId }) {
                    credits.add(ArtistCreditDto(id = browseId, name = text, role = currentRole, providerId = browseId))
                }
                expectArtist = false
            } else if (browseId != null && browseId.startsWith("MPREb_")) {
                // Reached album run; stop collecting artist credits.
                break
            } else if (
                expectArtist &&
                text !in typeLabels &&
                !yearRegex.matches(text) &&
                parseDurationMs(text) == null &&
                !lower.endsWith("plays") &&
                !lower.endsWith("views") &&
                !lower.endsWith("tracks") &&
                !lower.endsWith("songs")
            ) {
                if (credits.none { it.name.equals(text, ignoreCase = true) }) {
                    credits.add(ArtistCreditDto(id = "", name = text, role = currentRole, providerId = ""))
                }
                expectArtist = false
            }
        }
        return credits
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
        val credits = extractArtistCreditsFromRuns(item["subtitle"])
        val primaryId = credits.firstOrNull()?.id.orEmpty()
        val displayArtist = if (credits.size > 1) credits.joinToString(" & ") { it.name } else subtitle

        val videoId = nav["watchEndpoint"]?.jsonObject?.get("videoId")?.jsonPrimitive?.contentOrNull
        if (videoId != null) {
            val durationMs = extractDurationFromTextObj(item["subtitle"]) ?: 0L
            tracks.add(
                TrackDto(
                    id = videoId,
                    title = title,
                    artistId = primaryId,
                    artistName = displayArtist,
                    artists = credits,
                    durationMs = durationMs,
                    artworkUrl = artwork,
                )
            )
            return
        }

        val browseEndpoint = nav["browseEndpoint"]?.jsonObject ?: return
        val browseId = browseEndpoint["browseId"]?.jsonPrimitive?.contentOrNull ?: return
        when {
            browseId.startsWith("MPREb_") -> albums.add(
                AlbumDto(
                    id = browseId,
                    title = title,
                    artistId = primaryId,
                    artistName = displayArtist,
                    artists = credits,
                    releaseYear = extractYearFromRuns(item["subtitle"]),
                    albumType = extractAlbumTypeFromSubtitle(subtitle),
                    artworkUrl = artwork,
                )
            )
            browseId.startsWith("UC") -> artists.add(
                ArtistDto(id = browseId, name = title, imageUrl = artwork, subscribers = subtitle)
            )
            browseId.startsWith("VL") || browseId.startsWith("PL") || browseId.startsWith("RD") -> playlists.add(
                PlaylistDto(id = browseId, title = title, description = subtitle, artworkUrl = artwork)
            )
        }
    }

    private fun extractDurationFromTextObj(textObj: JsonElement?): Long? {
        val obj = textObj as? JsonObject ?: return null
        val runs = obj["runs"]?.jsonArray
        if (runs != null) {
            for (r in runs) {
                val t = r.jsonObject["text"]?.jsonPrimitive?.contentOrNull
                parseDurationMs(t)?.let { return it }
            }
        }
        return parseDurationMs(extractText(obj))
    }

    private fun extractResponsiveItemDurationMs(item: JsonObject, cols: JsonArray): Long {
        for (col in cols) {
            val textObj = col.jsonObject["musicResponsiveListItemFlexColumnRenderer"]?.jsonObject?.get("text")
            extractDurationFromTextObj(textObj)?.let { return it }
        }
        val fixedCols = item["fixedColumns"]?.jsonArray
        fixedCols?.forEach { fc ->
            val textObj = fc.jsonObject["musicResponsiveListItemFixedColumnRenderer"]?.jsonObject?.get("text")
            extractDurationFromTextObj(textObj)?.let { return it }
        }
        val lengthSec = item["playlistItemData"]?.jsonObject?.get("lengthSeconds")?.jsonPrimitive?.longOrNull
            ?: item["lengthSeconds"]?.jsonPrimitive?.longOrNull
        parseDurationFromSeconds(lengthSec)?.let { return it }
        return 0L
    }

    internal fun parseDurationFromSeconds(seconds: Long?): Long? {
        if (seconds == null || seconds <= 0L) return null
        return seconds * 1000L
    }

    private fun extractAlbumTypeFromSubtitle(subtitle: String): String {
        val lower = subtitle.lowercase()
        return when {
            lower.contains("single") -> "Single"
            lower.contains("ep") -> "EP"
            lower.contains("compilation") -> "Compilation"
            lower.contains("album") -> "Album"
            else -> ""
        }
    }

    internal fun parseDurationMs(text: String?): Long? {
        val trimmed = text?.trim()?.takeIf { it.isNotEmpty() } ?: return null
        if (trimmed.startsWith("-")) return null
        val match = Regex("""(?:^|[\s•])(\d+):(\d{2})(?::(\d{2}))?(?:$|[\s•])""").find(trimmed)
            ?: return null
        val g1 = match.groupValues[1].toLongOrNull() ?: return null
        val g2 = match.groupValues[2].toLongOrNull() ?: return null
        val g3 = match.groupValues[3].takeIf { it.isNotEmpty() }?.toLongOrNull()

        val totalSeconds = if (g3 != null) {
            if (g2 !in 0..59 || g3 !in 0..59) return null
            g1 * 3600 + g2 * 60 + g3
        } else {
            if (g2 !in 0..59) return null
            g1 * 60 + g2
        }
        if (totalSeconds <= 0L) return null
        return totalSeconds * 1000L
    }

    private fun extractSapisid(cookie: String): String? {
        val parts = cookie.split(";")
        for (p in parts) {
            val kv = p.trim().split("=", limit = 2)
            if (kv.size == 2 && (kv[0] == "SAPISID" || kv[0] == "__Secure-3PAPISID")) {
                return kv[1].trim()
            }
        }
        return null
    }

    private fun computeSapisidHash(sapisid: String): String {
        val ts = (clockMs() / 1000L).toString()
        val raw = "$ts $sapisid $ORIGIN"
        val digest = MessageDigest.getInstance("SHA-1").digest(raw.toByteArray(Charsets.UTF_8))
        val hex = digest.joinToString("") { "%02x".format(it) }
        return "SAPISIDHASH ${ts}_$hex"
    }

    private fun findObjectByKey(element: JsonElement?, key: String): JsonObject? {
        when (element) {
            is JsonObject -> {
                (element[key] as? JsonObject)?.let { return it }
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

    private fun findArrayByKey(element: JsonElement?, key: String): JsonArray? {
        when (element) {
            is JsonObject -> {
                (element[key] as? JsonArray)?.let { return it }
                for (v in element.values) {
                    findArrayByKey(v, key)?.let { return it }
                }
            }
            is JsonArray -> {
                for (v in element) {
                    findArrayByKey(v, key)?.let { return it }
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
        val array = obj["thumbnailRenderer"]?.jsonObject
            ?.get("musicThumbnailRenderer")?.jsonObject
            ?.get("thumbnail")?.jsonObject
            ?.get("thumbnails")?.jsonArray
            ?: obj["thumbnail"]?.jsonObject
                ?.get("musicThumbnailRenderer")?.jsonObject
                ?.get("thumbnail")?.jsonObject
                ?.get("thumbnails")?.jsonArray
            ?: findArrayByKey(obj, "thumbnails")
            ?: return ""
        val raw = array.lastOrNull()?.jsonObject?.get("url")?.jsonPrimitive?.contentOrNull.orEmpty()
        return upgradeArtworkUrl(raw)
    }

    internal fun upgradeArtworkUrl(raw: String): String {
        if (raw.isBlank()) return ""
        val normalized = if (raw.startsWith("//")) "https:$raw" else raw
        if (normalized.contains("googleusercontent.com") || normalized.contains("ggpht.com")) {
            val wRegex = Regex("=w\\d+-h\\d+[^/?&]*")
            if (wRegex.containsMatchIn(normalized)) {
                return wRegex.replace(normalized, "=w1440-h1440-l90-rj")
            }
            val sRegex = Regex("=s\\d+[^/?&]*")
            if (sRegex.containsMatchIn(normalized)) {
                return sRegex.replace(normalized, "=s1440-c-k-c0x00ffffff-no-rj")
            }
        }
        if (normalized.contains("i.ytimg.com/vi/")) {
            return normalized
                .replace("/default.jpg", "/hqdefault.jpg")
                .replace("/mqdefault.jpg", "/hqdefault.jpg")
        }
        return normalized
    }

    private fun webRemixContext(): JsonObject = buildJsonObject {
        put("client", buildJsonObject {
            put("clientName", "WEB_REMIX")
            put("clientVersion", WEB_REMIX_VERSION)
            put("hl", "en")
            put("gl", "US")
        })
    }

    private fun androidVrContext(): JsonObject = buildJsonObject {
        put("client", buildJsonObject {
            put("clientName", "ANDROID_VR")
            put("clientVersion", ANDROID_VR_VERSION)
            put("deviceMake", "Oculus")
            put("deviceModel", "Quest 3")
            put("osName", "Android")
            put("osVersion", "12L")
            put("androidSdkVersion", 32)
            put("hl", "en")
            put("gl", "US")
        })
    }

    private fun iosContext(): JsonObject = buildJsonObject {
        put("client", buildJsonObject {
            put("clientName", "IOS")
            put("clientVersion", IOS_VERSION)
            put("deviceModel", "iPhone16,2")
            put("osName", "iOS")
            put("osVersion", "18.3.0.22D63")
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

    private fun tvHtml5Context(): JsonObject = buildJsonObject {
        put("client", buildJsonObject {
            put("clientName", "TVHTML5")
            put("clientVersion", TVHTML5_VERSION)
            put("hl", "en")
            put("gl", "US")
        })
    }
}
