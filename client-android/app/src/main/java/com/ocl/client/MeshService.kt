package com.ocl.client

import androidx.core.content.ContextCompat.getSystemService
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Intent
import android.os.Build
import android.os.IBinder
import androidx.core.app.NotificationCompat
import android.util.Log

class MeshService : Service() {

    private var wsManager: WebSocketManager? = null

    override fun onCreate() {
        super.onCreate()
        Log.d("MeshConnect", "Service created")
        wsManager = WebSocketManager()
        createNotificationChannel()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        Log.d("MeshConnect", "Service starting")

        val notification = buildNotification()
        startForeground(1001, notification)

        // Connect to server
        wsManager?.connect()

        return START_STICKY
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onDestroy() {
        Log.d("MeshConnect", "Service destroyed")
        wsManager?.disconnect()
        super.onDestroy()
    }

    private fun createNotificationChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val channel = NotificationChannel(
                "meshconnect",
                "MeshConnect Service",
                NotificationManager.IMPORTANCE_LOW
            ).apply {
                description = "Background service"
                setShowBadge(false)
            }
            val manager = getSystemService(NotificationManager::class.java)
            manager.createNotificationChannel(channel)
        }
    }

    private fun buildNotification(): Notification {
        return NotificationCompat.Builder(this, "meshconnect")
            .setContentTitle("MeshConnect")
            .setContentText("Service running...")
            .setSmallIcon(android.R.drawable.ic_menu_manage)
            .setPriority(NotificationCompat.PRIORITY_LOW)
            .setOngoing(true)
            .build()
    }
}