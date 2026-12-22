package com.overtune.streaming

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse
import java.time.Duration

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
    private val client: HttpClient = HttpClient.newBuilder()
        .connectTimeout(timeout)
        .followRedirects(HttpClient.Redirect.NORMAL)
        .build()

    override suspend fun post(
        url: String,
        body: String,
        headers: Map<String, String>,
    ): TransportResponse = withContext(Dispatchers.IO) {
        val builder = HttpRequest.newBuilder()
            .uri(URI.create(url))
            .timeout(timeout)
            .POST(HttpRequest.BodyPublishers.ofString(body))

        headers.forEach { (k, v) -> builder.header(k, v) }

        val response = client.send(builder.build(), HttpResponse.BodyHandlers.ofString())
        TransportResponse(
            statusCode = response.statusCode(),
            body = response.body(),
        )
    }
}
