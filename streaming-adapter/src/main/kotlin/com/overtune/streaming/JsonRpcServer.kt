package com.overtune.streaming

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.encodeToJsonElement
import kotlinx.serialization.json.jsonPrimitive
import java.io.BufferedReader
import java.io.PrintWriter
import java.util.concurrent.ConcurrentHashMap

class JsonRpcServer(
    private val client: InnerTubeClient,
    private val writer: PrintWriter,
    private val scope: CoroutineScope = CoroutineScope(SupervisorJob() + Dispatchers.IO),
) {
    private val json = Json {
        ignoreUnknownKeys = true
        encodeDefaults = true
    }
    private val inFlight = ConcurrentHashMap<String, Job>()
    private val writeLock = Any()

    fun serve(reader: BufferedReader) {
        while (true) {
            val line = reader.readLine() ?: break
            val trimmed = line.trim()
            if (trimmed.isEmpty()) continue

            val req = try {
                json.decodeFromString<RpcRequest>(trimmed)
            } catch (e: Exception) {
                writeResponse(
                    RpcResponse(
                        id = "",
                        error = RpcError(-32700, "Parse error: ${e.message}", "parse_error", false),
                    )
                )
                continue
            }

            if (req.method == "cancel") {
                val targetId = req.params["id"]?.jsonPrimitive?.contentOrNull.orEmpty()
                inFlight.remove(targetId)?.cancel()
                writeResponse(RpcResponse(id = req.id, result = json.encodeToJsonElement(mapOf("cancelled" to true))))
                continue
            }

            val job = scope.launch {
                val resp = handleRequest(req)
                inFlight.remove(req.id)
                writeResponse(resp)
            }
            inFlight[req.id] = job
        }
    }

    suspend fun handleRequest(req: RpcRequest): RpcResponse {
        return try {
            val result: JsonElement = when (req.method) {
                "health" -> json.encodeToJsonElement(
                    HealthDto(
                        status = "ok",
                        adapter = "overtune-streaming-adapter",
                        version = "0.1.0",
                        capabilities = listOf(
                            "search",
                            "home",
                            "explore",
                            "album",
                            "artist",
                            "playlist",
                            "lyrics",
                            "resolveTrack",
                            "auth",
                        ),
                    )
                )
                "setAuth" -> {
                    val cookie = requireParam(req, "cookie")
                    client.setAuthCookie(cookie)
                    json.encodeToJsonElement(client.authStatus())
                }
                "clearAuth" -> {
                    client.clearAuth()
                    json.encodeToJsonElement(client.authStatus())
                }
                "authStatus" -> json.encodeToJsonElement(client.authStatus())
                "search" -> {
                    val q = req.params["query"]?.jsonPrimitive?.contentOrNull.orEmpty()
                    val cont = req.params["continuation"]?.jsonPrimitive?.contentOrNull.orEmpty()
                    json.encodeToJsonElement(client.search(q, cont))
                }
                "searchPlaylists" -> {
                    val q = req.params["query"]?.jsonPrimitive?.contentOrNull.orEmpty()
                    json.encodeToJsonElement(client.searchPlaylists(q))
                }
                "searchSuggestions" -> {
                    val q = req.params["query"]?.jsonPrimitive?.contentOrNull.orEmpty()
                    json.encodeToJsonElement(client.searchSuggestions(q))
                }
                "getRadio" -> {
                    val id = requireParam(req, "id")
                    json.encodeToJsonElement(client.getRadio(id))
                }
                "getHome" -> json.encodeToJsonElement(client.getHome())
                "getExplore" -> json.encodeToJsonElement(client.getExplore())
                "getAlbum" -> {
                    val id = requireParam(req, "id")
                    json.encodeToJsonElement(client.getAlbum(id))
                }
                "getArtist" -> {
                    val id = requireParam(req, "id")
                    json.encodeToJsonElement(client.getArtist(id))
                }
                "getPlaylist" -> {
                    val id = requireParam(req, "id")
                    json.encodeToJsonElement(client.getPlaylist(id))
                }
                "getLyrics" -> {
                    val id = requireParam(req, "id")
                    json.encodeToJsonElement(client.getLyrics(id))
                }
                "resolveTrack" -> {
                    val id = requireParam(req, "id")
                    val quality = req.params["quality"]?.jsonPrimitive?.contentOrNull ?: "high"
                    json.encodeToJsonElement(client.resolveTrack(id, quality))
                }
                else -> throw AdapterException(-32601, "Method not found: ${req.method}", "method_not_found", false)
            }
            RpcResponse(id = req.id, result = result)
        } catch (e: CancellationException) {
            RpcResponse(
                id = req.id,
                error = RpcError(-32000, "Request cancelled", "cancelled", false),
            )
        } catch (e: AdapterException) {
            RpcResponse(
                id = req.id,
                error = RpcError(e.code, e.message, e.category, e.retryable),
            )
        } catch (e: Exception) {
            RpcResponse(
                id = req.id,
                error = RpcError(-32603, e.message ?: "Internal error", "internal", false),
            )
        }
    }

    private fun requireParam(req: RpcRequest, key: String): String {
        val value = req.params[key]?.jsonPrimitive?.contentOrNull
        if (value.isNullOrBlank()) {
            throw AdapterException(-32602, "Missing required parameter: $key", "invalid_params", false)
        }
        return value
    }

    private fun writeResponse(response: RpcResponse) {
        val encoded = json.encodeToString(response)
        synchronized(writeLock) {
            writer.println(encoded)
            writer.flush()
        }
    }
}
