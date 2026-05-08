package com.meshconnect.client

import android.content.Context
import android.os.Build
import android.os.Handler
import android.os.Looper
import org.java_websocket.client.WebSocketClient
import org.java_websocket.handshake.ServerHandshake
import java.net.URI
import javax.net.ssl.SSLContext
import javax.net.ssl.X509TrustManager
import javax.net.ssl.TrustManager
import java.security.cert.X509Certificate

class WebSocketManager(private val context: Context) {
    private var webSocketClient: WebSocketClient? = null
    private val serverUri = URI("ws://20.86.120.120:8443/ws")
    private val handler = Handler(Looper.getMainLooper())
    private val reconnectDelay = 5000L

    fun connect() {
        val trustAllCerts = arrayOf<TrustManager>(object : X509TrustManager {
            override fun checkClientTrusted(chain: Array<X509Certificate>, authType: String) {}
            override fun checkServerTrusted(chain: Array<X509Certificate>, authType: String) {}
            override fun getAcceptedIssuers(): Array<X509Certificate> = arrayOf()
        })

        val sslContext = SSLContext.getInstance("TLS")
        sslContext.init(null, trustAllCerts, java.security.SecureRandom())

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

        webSocketClient?.setSocketFactory(sslContext.socketFactory)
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
