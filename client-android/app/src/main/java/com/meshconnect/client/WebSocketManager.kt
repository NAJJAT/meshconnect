package com.meshconnect.client

import android.content.Context
import android.os.Build
import android.os.Handler
import android.os.Looper
import org.java_websocket.client.WebSocketClient
import org.java_websocket.handshake.ServerHandshake
import java.net.URI

class WebSocketManager(private val context: Context) {
    private var webSocketClient: WebSocketClient? = null
private val serverUri = URI("ws://20.86.120.120:8081/ws")
    private val handler = Handler(Looper.getMainLooper())
    private val reconnectDelay = 5000L

    fun connect() {
        webSocketClient = object : WebSocketClient(serverUri) {
            override fun onOpen(handshakedata: ServerHandshake) {
                sendDeviceInfo()
            }

            override fun onMessage(message: String) {
            }

            override fun onClose(code: Int, reason: String, remote: Boolean) {
                scheduleReconnect()
            }

            override fun onError(ex: Exception) {
                scheduleReconnect()
            }
        }

        webSocketClient?.connect()
    }

    private fun sendDeviceInfo() {
        val deviceInfo = mapOf(
            "type" to "device_info",
            "device_name" to Build.MODEL,
            "device_os" to "android",
            "device_type" to "android",
            "os_version" to Build.VERSION.RELEASE,
            "manufacturer" to Build.MANUFACTURER
        )
        val json = org.json.JSONObject(deviceInfo).toString()
        webSocketClient?.send(json)
    }

    private fun scheduleReconnect() {
        handler.postDelayed({
            connect()
        }, reconnectDelay)
    }

    fun disconnect() {
        handler.removeCallbacksAndMessages(null)
        webSocketClient?.close()
    }
}