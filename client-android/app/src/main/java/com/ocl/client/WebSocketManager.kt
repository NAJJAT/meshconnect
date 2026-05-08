package com.ocl.client


import android.os.Build
import android.os.Handler
import android.os.Looper
import android.util.Log
import org.java_websocket.client.WebSocketClient
import org.java_websocket.handshake.ServerHandshake
import java.net.URI
import javax.net.ssl.SSLContext
import javax.net.ssl.TrustManager
import javax.net.ssl.X509TrustManager
import java.security.cert.X509Certificate

class WebSocketManager {

    private var ws: WebSocketClient? = null
    private val serverUrl = "wss://20.86.120.120:443/ws"
    private val handler = Handler(Looper.getMainLooper())
    private var isConnecting = false

    fun connect() {
        if (isConnecting) return
        isConnecting = true

        try {
            val uri = URI(serverUrl)

            ws = object : WebSocketClient(uri) {

                override fun onOpen(handshake: ServerHandshake?) {
                    isConnecting = false
                    Log.d("MeshConnect", "✅ Connected to server")

                    // Send device info immediately
                    val deviceInfo = """
                        {
                            "type": "device_info",
                            "device_name": "${Build.MODEL}",
                            "device_os": "android",
                            "device_type": "android",
                            "os_version": "${Build.VERSION.RELEASE}",
                            "manufacturer": "${Build.MANUFACTURER}"
                        }
                    """.trimIndent()

                    send(deviceInfo)
                }

                override fun onMessage(message: String?) {
                    Log.d("MeshConnect", "📩 Received: $message")
                }

                override fun onClose(code: Int, reason: String?, remote: Boolean) {
                    isConnecting = false
                    Log.d("MeshConnect", "⚠️ Disconnected. Reconnecting in 5s...")
                    handler.postDelayed({ connect() }, 5000)
                }

                override fun onError(ex: Exception?) {
                    isConnecting = false
                    Log.e("MeshConnect", "❌ Error: ${ex?.message}")
                    handler.postDelayed({ connect() }, 5000)
                }
            }

            // Trust all certificates for self-signed SSL
            val sslContext = SSLContext.getInstance("TLS")
            sslContext.init(null, arrayOf<TrustManager>(object : X509TrustManager {
                override fun checkClientTrusted(chain: Array<out X509Certificate>?, authType: String?) {}
                override fun checkServerTrusted(chain: Array<out X509Certificate>?, authType: String?) {}
                override fun getAcceptedIssuers(): Array<X509Certificate> = arrayOf()
            }), java.security.SecureRandom())

            ws?.setSocketFactory(sslContext.socketFactory)
            ws?.connect()

        } catch (e: Exception) {
            isConnecting = false
            Log.e("MeshConnect", "❌ Connection failed: ${e.message}")
            handler.postDelayed({ connect() }, 5000)
        }
    }

    fun disconnect() {
        handler.removeCallbacksAndMessages(null)
        ws?.close()
        ws = null
    }
}