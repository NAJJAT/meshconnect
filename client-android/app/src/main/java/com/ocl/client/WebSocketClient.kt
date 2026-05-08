package com.meshconnect.client

import android.content.Context
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.util.Log
import org.java_websocket.client.WebSocketClient
import org.java_websocket.handshake.ServerHandshake
import java.net.URI

class WebSocketManager(private val context: Context) {
    
    private var ws: WebSocketClient? = null
    private val serverUrl = "ws://20.86.120.120:8443/ws"
    private val handler = Handler(Looper.getMainLooper())
    
    fun connect() {
        try {
            val uri = URI(serverUrl)
            
            ws = object : WebSocketClient(uri) {
                override fun onOpen(handshake: ServerHandshake?) {
                    Log.d("MeshConnect", "Connected to server")
                    
                    // إرسال معلومات الجهاز
                    val deviceInfo = """
                        {
                            "type": "device_info",
                            "device_name": "${Build.MODEL}",
                            "device_os": "android",
                            "device_type": "android",
                            "os_version": "${Build.VERSION.RELEASE}"
                        }
                    """.trimIndent()
                    
                    send(deviceInfo)
                }
                
                override fun onMessage(message: String?) {
                    Log.d("MeshConnect", "Message: $message")
                }
                
                override fun onClose(code: Int, reason: String?, remote: Boolean) {
                    Log.d("MeshConnect", "Connection closed: $reason")
                    handler.postDelayed({ connect() }, 5000)
                }
                
                override fun onError(ex: Exception?) {
                    Log.e("MeshConnect", "Error: ${ex?.message}")
                }
            }

            ws?.connect()
            
        } catch (e: Exception) {
            Log.e("MeshConnect", "Connection failed: ${e.message}")
        }
    }
    
    fun disconnect() {
        ws?.close()
    }
}
