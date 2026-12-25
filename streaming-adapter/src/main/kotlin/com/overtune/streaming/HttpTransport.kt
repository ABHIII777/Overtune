package com.overtune.streaming

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.io.IOException
import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse
import java.time.Duration
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicInteger

data class TransportResponse(
    val statusCode: Int,
    val body: String,
)

interface HttpTransport {
    suspend fun post(
        url: String,
        body: String,
        headers: Map<String, String> = emptyMap(),
    ): TransportResponse
}

class JavaHttpTransport(
    private val timeout: Duration = Duration.ofSeconds(15),
) : HttpTransport {
    private val threadCounter = AtomicInteger(0)
    private val executor = Executors.newFixedThreadPool(8) { r ->
        Thread(r, "overtune-http-${threadCounter.incrementAndGet()}").apply { isDaemon = true }
    }

    private val client: HttpClient = buildClient(HttpClient.Version.HTTP_2)

    // HTTP/1.1 fallback avoids transient HTTP/2 stream resets, GOAWAYs, and ALPN/pool stalls.
    private val fallbackClient: HttpClient = buildClient(HttpClient.Version.HTTP_1_1)

    private fun buildClient(version: HttpClient.Version): HttpClient = HttpClient.newBuilder()
        .version(version)
        .connectTimeout(Duration.ofSeconds(10))
        .executor(executor)
        .followRedirects(HttpClient.Redirect.NORMAL)
        .build()

    override suspend fun post(
        url: String,
        body: String,
        headers: Map<String, String>,
    ): TransportResponse = withContext(Dispatchers.IO) {
        val request = buildRequest(url, body, headers)
        val response = try {
            client.send(request, HttpResponse.BodyHandlers.ofString())
        } catch (_: IOException) {
            fallbackClient.send(request, HttpResponse.BodyHandlers.ofString())
        }
        TransportResponse(
            statusCode = response.statusCode(),
            body = response.body(),
        )
    }

    private fun buildRequest(url: String, body: String, headers: Map<String, String>): HttpRequest {
        val builder = HttpRequest.newBuilder()
            .uri(URI.create(url))
            .timeout(timeout)
            .POST(HttpRequest.BodyPublishers.ofString(body))
        headers.forEach { (k, v) -> builder.header(k, v) }
        return builder.build()
    }
}
