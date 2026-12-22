package com.overtune.streaming

import java.io.BufferedReader
import java.io.InputStreamReader
import java.io.OutputStreamWriter
import java.io.PrintWriter

fun main() {
    System.err.println("[overtune-streaming-adapter] Starting JSON-RPC stdio server")
    val client = InnerTubeClient()
    val reader = BufferedReader(InputStreamReader(System.`in`, Charsets.UTF_8))
    val writer = PrintWriter(OutputStreamWriter(System.out, Charsets.UTF_8), true)
    val server = JsonRpcServer(client = client, writer = writer)
    server.serve(reader)
    System.err.println("[overtune-streaming-adapter] Stdin closed, exiting")
}
