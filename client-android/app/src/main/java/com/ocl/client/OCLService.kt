package com.meshconnect.client

import android.app.*
import android.content.Intent
import android.os.Build
import android.os.IBinder
import android.app.Service
import androidx.core.app.NotificationCompat

class OCLService : Service() {
    
    private lateinit var wsManager: WebSocketManager
    
    override fun onCreate() {
        super.onCreate()
        wsManager = WebSocketManager(this)
    }
    
    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val channelId = "meshconnect_channel"
        
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val channel = NotificationChannel(
                channelId,
                "MeshConnect Service",
                NotificationManager.IMPORTANCE_LOW
            )
            val manager = getSystemService(NotificationManager::class.java)
            manager.createNotificationChannel(channel)
        }
        
        val notification = NotificationCompat.Builder(this, channelId)
            .setContentTitle("MeshConnect")
            .setContentText("Connected service is running")
            .setSmallIcon(android.R.drawable.ic_menu_manage)
            .setPriority(NotificationCompat.PRIORITY_LOW)
            .setOngoing(true)
            .build()
        
        startForeground(1001, notification)
        
        // بدء اتصال WebSocket
        wsManager.connect()
        
        return START_STICKY
    }
    
    override fun onBind(intent: Intent?): IBinder? = null
    
    override fun onDestroy() {
        wsManager.disconnect()
        super.onDestroy()
    }
}
