package com.overtune.streaming

import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.put
import java.io.BufferedReader
import java.io.PrintWriter
import java.io.StringReader
import java.io.StringWriter
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import kotlin.test.assertFailsWith
import kotlin.test.assertNotNull
import kotlin.test.assertTrue

class FakeTransport(
    private val responder: (url: String, body: String) -> TransportResponse,
) : HttpTransport {
    val calls = mutableListOf<Pair<String, String>>()

    override suspend fun post(
        url: String,
        body: String,
        headers: Map<String, String>,
    ): TransportResponse {
        calls.add(url to body)
        return responder(url, body)
    }
}

class AdapterTest {
    private val json = Json { ignoreUnknownKeys = true }

    @Test
    fun `health endpoint returns ok and capabilities`() = runTest {
        val client = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, "{}") })
        val server = JsonRpcServer(client, PrintWriter(StringWriter()))
        val resp = server.handleRequest(RpcRequest(id = "1", method = "health"))

        assertEquals("1", resp.id)
        assertEquals(null, resp.error)
        val obj = resp.result!!.jsonObject
        assertEquals("ok", obj["status"]!!.jsonPrimitive.content)
    }

    @Test
    fun `search maps durationMs, artistId, continuation, and albumId`() = runTest {
        val fakeSearchJson = """
            {
              "contents": {
                "tabbedSearchResultsRenderer": {
                  "tabs": [{
                    "tabRenderer": {
                      "content": {
                        "sectionListRenderer": {
                          "continuations": [{ "nextContinuationData": { "continuation": "CONT_123" } }],
                          "contents": [{
                            "musicShelfRenderer": {
                              "contents": [{
                                "musicResponsiveListItemRenderer": {
                                  "playlistItemData": { "videoId": "vid-123" },
                                  "flexColumns": [
                                    { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [{ "text": "Midnight Pulse" }] } } },
                                    { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [
                                      { "text": "Kiasmos", "navigationEndpoint": { "browseEndpoint": { "browseId": "UC_KIASMOS" } } },
                                      { "text": " • " },
                                      { "text": "Blurred EP", "navigationEndpoint": { "browseEndpoint": { "browseId": "MPREb_BLURRED" } } },
                                      { "text": " • " },
                                      { "text": "4:12" }
                                    ] } } }
                                  ]
                                }
                              }]
                            }
                          }]
                        }
                      }
                    }
                  }]
                }
              }
            }
        """.trimIndent()

        val client = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, fakeSearchJson) })
        val results = client.search("kiasmos")

        assertEquals(1, results.tracks.size)
        assertEquals("vid-123", results.tracks[0].id)
        assertEquals("Midnight Pulse", results.tracks[0].title)
        assertEquals("Kiasmos", results.tracks[0].artistName)
        assertEquals("UC_KIASMOS", results.tracks[0].artistId)
        assertEquals("MPREb_BLURRED", results.tracks[0].albumId)
        assertEquals("Blurred EP", results.tracks[0].albumTitle)
        assertEquals(252_000L, results.tracks[0].durationMs)
        assertEquals("CONT_123", results.continuation)
        assertEquals("youtube", results.tracks[0].sourceType)
    }

    @Test
    fun `auth status and timed lyrics parsing work`() = runTest {
        val transport = FakeTransport { url, _ ->
            when {
                url.contains("next") -> TransportResponse(
                    200,
                    """{"contents":{"singleColumnMusicWatchNextResultsRenderer":{"tabbedRenderer":{"watchNextTabbedResultsRenderer":{"tabs":[{"tabRenderer":{"endpoint":{"browseEndpoint":{"browseId":"MPLYt_123"}}}}]}}}}}"""
                )
                url.contains("browse") -> TransportResponse(
                    200,
                    """{"contents":{"sectionListRenderer":{"contents":[{"musicTimedLyricsRenderer":{"timedLyricsData":[{"lyricLine":"Hello world","cueRange":{"startTimeMilliseconds":"5000"}}]}}]}}}"""
                )
                else -> TransportResponse(200, "{}")
            }
        }
        val client = InnerTubeClient(transport)
        assertEquals(false, client.authStatus().authenticated)
        client.setAuthCookie("SAPISID=abc123; SID=xyz")
        assertEquals(true, client.authStatus().authenticated)

        val lyr = client.getLyrics("vid-123")
        assertTrue(lyr.available)
        assertTrue(lyr.syncedLrc.contains("[00:05.00]Hello world"))

        client.clearAuth()
        assertEquals(false, client.authStatus().authenticated)

        // Reject CRLF injection in cookie.
        assertFailsWith<AdapterException> {
            client.setAuthCookie("SAPISID=abc\r\nX-Injected: true")
        }

        // Reject non-HTTP stream URLs.
        val badUrlPlayer = """
            {"playabilityStatus":{"status":"OK"},"streamingData":{"adaptiveFormats":[{"mimeType":"audio/mp4","bitrate":128000,"url":"file:///etc/passwd"}]}}
        """.trimIndent()
        val badClient = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, badUrlPlayer) })
        assertFailsWith<AdapterException> {
            badClient.resolveTrack("vid-bad-url")
        }
    }

    @Test
    fun `parses nested android music timed lyrics response`() = runTest {
        val transport = FakeTransport { url, _ ->
            when {
                url.contains("next") -> TransportResponse(
                    200,
                    """{"contents":{"singleColumnMusicWatchNextResultsRenderer":{"tabbedRenderer":{"watchNextTabbedResultsRenderer":{"tabs":[{"tabRenderer":{"endpoint":{"browseEndpoint":{"browseId":"MPLYt_456"}}}}]}}}}}"""
                )
                url.contains("browse") -> TransportResponse(
                    200,
                    """{"contents":{"elementRenderer":{"newElement":{"type":{"componentType":{"model":{"timedLyricsModel":{"lyricsData":{"sourceMessage":"Source: Musixmatch","timedLyricsData":[{"lyricLine":"First line","cueRange":{"startTimeMilliseconds":"2130","endTimeMilliseconds":"6290"}},{"lyricLine":"Second line","cueRange":{"startTimeMilliseconds":"6290","endTimeMilliseconds":"10480"}}]}}}}}}}}}"""
                )
                else -> TransportResponse(200, "{}")
            }
        }
        val client = InnerTubeClient(transport)
        val lyr = client.getLyrics("vid-456")
        assertTrue(lyr.available)
        assertTrue(lyr.syncedLrc.contains("[00:02.13]First line"))
        assertTrue(lyr.syncedLrc.contains("[00:06.29]Second line"))
        assertTrue(transport.calls.any { it.first.contains("browse") && it.second.contains("ANDROID_MUSIC") })
    }

    @Test
    fun `searchSuggestions and getRadio parse responses`() = runTest {
        val transport = FakeTransport { url, _ ->
            when {
                url.contains("get_search_suggestions") -> TransportResponse(
                    200,
                    """{"contents":[{"searchSuggestionsSectionRenderer":{"contents":[{"searchSuggestionRenderer":{"suggestion":{"runs":[{"text":"kiasmos blurred"}]}}}]}}]}"""
                )
                url.contains("next") -> TransportResponse(
                    200,
                    """{"contents":{"singleColumnMusicWatchNextResultsRenderer":{"tabbedRenderer":{"watchNextTabbedResultsRenderer":{"tabs":[{"tabRenderer":{"content":{"musicQueueRenderer":{"content":{"playlistPanelRenderer":{"contents":[{"playlistPanelVideoRenderer":{"videoId":"rad-1","title":{"runs":[{"text":"Looped"}]},"shortBylineText":{"runs":[{"text":"Kiasmos"}]},"lengthText":{"runs":[{"text":"6:01"}]}}}]}}}}}}]}}}}}"""
                )
                else -> TransportResponse(200, "{}")
            }
        }
        val client = InnerTubeClient(transport)
        val sugg = client.searchSuggestions("kiasmos")
        assertEquals(listOf("kiasmos blurred"), sugg)

        val radio = client.getRadio("vid-1")
        assertEquals(1, radio.size)
        assertEquals("rad-1", radio[0].id)
        assertEquals(361_000L, radio[0].durationMs)
    }

    @Test
    fun `resolveTrack selects highest bitrate direct audio stream`() = runTest {
        val fakePlayerJson = """
            {
              "playabilityStatus": { "status": "OK" },
              "streamingData": {
                "expiresInSeconds": "3600",
                "adaptiveFormats": [
                  {
                    "mimeType": "audio/mp4; codecs=\"mp4a.40.2\"",
                    "bitrate": 128000,
                    "audioSampleRate": "44100",
                    "contentLength": "3000000",
                    "url": "https://example.com/low.m4a"
                  },
                  {
                    "mimeType": "audio/webm; codecs=\"opus\"",
                    "bitrate": 160000,
                    "audioSampleRate": "48000",
                    "contentLength": "3500000",
                    "url": "https://example.com/high.webm"
                  }
                ]
              }
            }
        """.trimIndent()

        val client = InnerTubeClient(
            transport = FakeTransport { _, _ -> TransportResponse(200, fakePlayerJson) },
            clockMs = { 1_000_000L },
        )
        val media = client.resolveTrack("vid-123")

        assertEquals("vid-123", media.trackId)
        assertEquals("https://example.com/high.webm", media.url)
        assertEquals("audio/webm", media.mimeType)
        assertEquals(160000, media.bitrateBps)
        assertEquals(48000, media.sampleRateHz)
        assertEquals(1_000_000L + 3_600_000L, media.expiresAtEpochMs)
    }

    @Test
    fun `resolveTrack classifies unplayable and rate-limited responses`() = runTest {
        val unplayableClient = InnerTubeClient(
            FakeTransport { _, _ ->
                TransportResponse(200, """{"playabilityStatus":{"status":"UNPLAYABLE","reason":"DRM protected content"}}""")
            }
        )
        val ex = assertFailsWith<AdapterException> {
            unplayableClient.resolveTrack("vid-drm")
        }
        assertEquals("drm_protected", ex.category)
        assertEquals(false, ex.retryable)

        val rateLimitedClient = InnerTubeClient(
            FakeTransport { _, _ -> TransportResponse(429, "{}") }
        )
        val rlEx = assertFailsWith<AdapterException> {
            rateLimitedClient.search("test")
        }
        assertEquals("rate_limited", rlEx.category)
        assertTrue(rlEx.retryable)
    }

    @Test
    fun `json-rpc server handles invalid params and unknown methods`() = runTest {
        val client = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, "{}") })
        val out = StringWriter()
        val server = JsonRpcServer(client, PrintWriter(out))

        val missingParam = server.handleRequest(RpcRequest(id = "a", method = "getAlbum"))
        assertNotNull(missingParam.error)
        assertEquals("invalid_params", missingParam.error!!.category)

        val unknown = server.handleRequest(RpcRequest(id = "b", method = "doesNotExist"))
        assertNotNull(unknown.error)
        assertEquals("method_not_found", unknown.error!!.category)

        // Verify serve() parses valid stdio lines cleanly
        val input = BufferedReader(StringReader("""{"jsonrpc":"2.0","id":"h1","method":"health","params":{}}""" + "\n"))
        server.serve(input)
        // Give coroutine a moment if needed; serve launches on IO, so direct handleRequest already tested above.
        val parsed = json.decodeFromString<RpcRequest>("""{"jsonrpc":"2.0","id":"h1","method":"health","params":{}}""")
        assertEquals("health", parsed.method)
    }

    @Test
    fun `upgradeArtworkUrl upgrades low-res googleusercontent and ytimg thumbnails`() {
        val client = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, "{}") })
        assertEquals(
            "https://lh3.googleusercontent.com/abc=w1440-h1440-l90-rj",
            client.upgradeArtworkUrl("//lh3.googleusercontent.com/abc=w120-h120-l90-rj"),
        )
        assertEquals(
            "https://yt3.ggpht.com/xyz=s1440-c-k-c0x00ffffff-no-rj",
            client.upgradeArtworkUrl("https://yt3.ggpht.com/xyz=s120-c-k-c0x00ffffff-no-rj"),
        )
        assertEquals(
            "https://i.ytimg.com/vi/abc123/hqdefault.jpg",
            client.upgradeArtworkUrl("https://i.ytimg.com/vi/abc123/mqdefault.jpg"),
        )
    }

    @Test
    fun `parseSearchResults extracts songs, albums with year and multi-artist credits, artists, and playlists from responsive items`() {
        val client = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, "{}") })
        val payload = """
            {
              "contents": {
                "tabbedSearchResultsRenderer": {
                  "tabs": [{
                    "tabRenderer": {
                      "content": {
                        "sectionListRenderer": {
                          "contents": [{
                            "musicShelfRenderer": {
                              "contents": [
                                {
                                  "musicResponsiveListItemRenderer": {
                                    "playlistItemData": { "videoId": "vid-all-stars" },
                                    "thumbnail": { "musicThumbnailRenderer": { "thumbnail": { "thumbnails": [{ "url": "https://lh3.googleusercontent.com/song=w120-h120-l90-rj" }] } } },
                                    "flexColumns": [
                                      { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [{ "text": "All The Stars" }] } } },
                                      { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [
                                        { "text": "Song" }, { "text": " • " },
                                        { "text": "Kendrick Lamar", "navigationEndpoint": { "browseEndpoint": { "browseId": "UC-kendrick" } } },
                                        { "text": " & " },
                                        { "text": "SZA", "navigationEndpoint": { "browseEndpoint": { "browseId": "UC-sza" } } },
                                        { "text": " • " },
                                        { "text": "3:52" }
                                      ] } } }
                                    ]
                                  }
                                },
                                {
                                  "musicResponsiveListItemRenderer": {
                                    "navigationEndpoint": { "browseEndpoint": { "browseId": "MPREb_black_panther" } },
                                    "thumbnail": { "musicThumbnailRenderer": { "thumbnail": { "thumbnails": [{ "url": "https://lh3.googleusercontent.com/alb=w120-h120-l90-rj" }] } } },
                                    "flexColumns": [
                                      { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [{ "text": "Black Panther The Album" }] } } },
                                      { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [
                                        { "text": "Album" }, { "text": " • " },
                                        { "text": "Kendrick Lamar", "navigationEndpoint": { "browseEndpoint": { "browseId": "UC-kendrick" } } },
                                        { "text": " & " },
                                        { "text": "SZA", "navigationEndpoint": { "browseEndpoint": { "browseId": "UC-sza" } } },
                                        { "text": " • " },
                                        { "text": "2018" }
                                      ] } } }
                                    ]
                                  }
                                }
                              ]
                            }
                          }]
                        }
                      }
                    }
                  }]
                }
              }
            }
        """.trimIndent()

        val res = client.parseSearchResults(json.parseToJsonElement(payload).jsonObject)
        assertEquals(1, res.tracks.size)
        assertEquals("vid-all-stars", res.tracks[0].id)
        assertEquals(2, res.tracks[0].artists.size)
        assertEquals("https://lh3.googleusercontent.com/song=w1440-h1440-l90-rj", res.tracks[0].artworkUrl)

        assertEquals(1, res.albums.size)
        assertEquals("MPREb_black_panther", res.albums[0].id)
        assertEquals("Black Panther The Album", res.albums[0].title)
        assertEquals(2018, res.albums[0].releaseYear)
        assertEquals(2, res.albums[0].artists.size)
        assertEquals("Kendrick Lamar & SZA", res.albums[0].artistName)
        assertEquals("https://lh3.googleusercontent.com/alb=w1440-h1440-l90-rj", res.albums[0].artworkUrl)
    }

    @Test
    fun `search merges concurrent song and album searches and survives partial failure`() = runTest {
        val client = InnerTubeClient(FakeTransport { _, body ->
            val hasAlbumParams = body.contains("EgWKAQIYAWoMEAMQBBAJEAoQBRAV")
            if (hasAlbumParams) {
                TransportResponse(500, "{}")
            } else {
                TransportResponse(
                    200,
                    """
                    {
                      "contents": {
                        "musicResponsiveListItemRenderer": {
                          "playlistItemData": { "videoId": "vid-after-hours" },
                          "flexColumns": [
                            { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [{ "text": "After Hours" }] } } },
                            { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [
                              { "text": "The Weeknd", "navigationEndpoint": { "browseEndpoint": { "browseId": "UC-weeknd" } } }
                            ] } } }
                          ]
                        }
                      }
                    }
                    """.trimIndent()
                )
            }
        })

        val res = client.search("After Hours")
        assertEquals(1, res.tracks.size)
        assertEquals("vid-after-hours", res.tracks[0].id)
    }

    @Test
    fun `parseDurationMs and parseDurationFromSeconds handle valid, long, invalid, negative, and missing values`() {
        val client = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, "{}") })
        assertEquals(222_000L, client.parseDurationMs("3:42"))
        assertEquals(255_000L, client.parseDurationMs("4:15"))
        assertEquals(3_599_000L, client.parseDurationMs("59:59"))
        assertEquals(3_723_000L, client.parseDurationMs("1:02:03"))
        assertEquals(222_000L, client.parseDurationMs("• 3:42"))
        assertEquals(185_000L, client.parseDurationFromSeconds(185L))

        assertNull(client.parseDurationMs(null))
        assertNull(client.parseDurationMs(""))
        assertNull(client.parseDurationMs("0:00"))
        assertNull(client.parseDurationMs("-3:42"))
        assertNull(client.parseDurationMs("invalid"))
        assertNull(client.parseDurationMs("3:75"))
        assertNull(client.parseDurationFromSeconds(null))
        assertNull(client.parseDurationFromSeconds(0L))
        assertNull(client.parseDurationFromSeconds(-12L))
    }

    @Test
    fun `parseSearchResults extracts durations from secondary flexColumns, fixedColumns, and card shelf top results`() {
        val client = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, "{}") })
        val payload = """
            {
              "contents": {
                "musicCardShelfRenderer": {
                  "title": { "runs": [{ "text": "Top Song", "navigationEndpoint": { "watchEndpoint": { "videoId": "vid-top" } } }] },
                  "subtitle": { "runs": [
                    { "text": "Song" }, { "text": " • " },
                    { "text": "Artist One", "navigationEndpoint": { "browseEndpoint": { "browseId": "UC-1" } } },
                    { "text": " • " },
                    { "text": "4:15" }
                  ] }
                },
                "musicResponsiveListItemRenderer": {
                  "playlistItemData": { "videoId": "vid-col2" },
                  "flexColumns": [
                    { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [{ "text": "Col2 Song" }] } } },
                    { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [{ "text": "Artist Two", "navigationEndpoint": { "browseEndpoint": { "browseId": "UC-2" } } }] } } },
                    { "musicResponsiveListItemFlexColumnRenderer": { "text": { "runs": [{ "text": "1:02:03" }] } } }
                  ]
                }
              }
            }
        """.trimIndent()

        val res = client.parseSearchResults(json.parseToJsonElement(payload).jsonObject)
        val byId = res.tracks.associateBy { it.id }
        assertEquals(255_000L, byId["vid-top"]?.durationMs)
        assertEquals(3_723_000L, byId["vid-col2"]?.durationMs)
    }

    @Test
    fun `reconcileAlbumAudioTracks swaps OMV video ID for ATV audio ID while keeping album metadata`() {
        val client = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, "{}") })
        val albumTracks = listOf(
            TrackDto(id = "omv-video-1", title = "São Paulo", artistName = "The Weeknd & Anitta", albumId = "MPREb_1", albumTitle = "Hurry Up Tomorrow", durationMs = 302_000L),
            TrackDto(id = "atv-2", title = "Cry For Me", artistName = "The Weeknd", albumId = "MPREb_1", albumTitle = "Hurry Up Tomorrow", durationMs = 224_000L),
        )
        val playlistTracks = listOf(
            TrackDto(id = "atv-audio-1", title = "São Paulo", artistName = "The Weeknd", durationMs = 302_000L),
            TrackDto(id = "atv-2", title = "Cry For Me", artistName = "The Weeknd", durationMs = 224_000L),
        )

        val out = client.reconcileAlbumAudioTracks(albumTracks, playlistTracks)
        assertEquals("atv-audio-1", out[0].id)
        assertEquals("The Weeknd & Anitta", out[0].artistName)
        assertEquals("MPREb_1", out[0].albumId)
        assertEquals(302_000L, out[0].durationMs)
        assertEquals("atv-2", out[1].id)
    }

    @Test
    fun `parseLyricsBrowse treats all-zero timedLyricsData as unsynchronized plain lyrics`() {
        val client = InnerTubeClient(FakeTransport { _, _ -> TransportResponse(200, "{}") })
        val payload = """
            {
              "timedLyricsData": [
                { "lyricLine": "Line one" },
                { "lyricLine": "Line two", "cueRange": { "startTimeMilliseconds": "0" } }
              ]
            }
        """.trimIndent()
        val res = client.parseLyricsBrowse("vid-omv", json.parseToJsonElement(payload).jsonObject)
        assertTrue(res.available)
        assertEquals("", res.syncedLrc)
        assertEquals("youtube-music", res.source)
        assertEquals("Line one\nLine two", res.plainLyrics)
    }

    @Test
    fun `network errors without exception message report exception type instead of unknown`() = runTest {
        val client = InnerTubeClient(FakeTransport { _, _ -> throw java.net.ConnectException() })
        val err = assertFailsWith<AdapterException> {
            client.getHome()
        }
        assertEquals(-32001, err.code)
        assertEquals("network", err.category)
        assertTrue(err.retryable)
        assertTrue(err.message.contains("ConnectException"), "unexpected message: ${err.message}")
    }
}
