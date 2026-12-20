package gg.rwx.activeirl

import android.os.Handler
import android.os.Looper
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener

/**
 * A WebSocket connection to activeirld. The wire format is described in
 * /protocol/protocol.md. Everything reported through [onLine] arrives on the
 * main thread, so it is safe to put straight into Compose state.
 */
class DaemonClient(private val onLine: (String) -> Unit) {
	private val http = OkHttpClient()
	private val main = Handler(Looper.getMainLooper())
	private var socket: WebSocket? = null

	val connected: Boolean get() = socket != null

	private fun say(line: String) {
		main.post { onLine(line) }
	}

	fun connect(url: String, token: String) {
		close()
		val request = try {
			Request.Builder().url(url).header("Authorization", "Bearer $token").build()
		} catch (e: IllegalArgumentException) {
			say("bad URL: ${e.message}")
			return
		}
		socket = http.newWebSocket(request, object : WebSocketListener() {
			override fun onOpen(webSocket: WebSocket, response: Response) = say("connected")
			override fun onMessage(webSocket: WebSocket, text: String) = say("< $text")
			override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
				socket = null
				say("closed ($code)")
			}

			override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
				socket = null
				say("failed: ${response?.code ?: ""} ${t.message}".trim())
			}
		})
	}

	fun send(text: String) {
		if (socket?.send(text) == true) say("> $text") else say("not connected")
	}

	fun close() {
		socket?.close(1000, null)
		socket = null
	}
}
