import React, { useEffect, useRef, useState } from 'react';

function Notifications({ token }) {
  const [notifications, setNotifications] = useState([]);
  const [showPanel, setShowPanel] = useState(false);
  const [unreadCount, setUnreadCount] = useState(0);
  const wsRef = useRef(null);

  useEffect(() => {
    connectNotificationsWS();
    return () => {
      if (wsRef.current) wsRef.current.close();
    };
  }, []);

  const connectNotificationsWS = () => {
    const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws';
    const host = window.location.host.replace(':5173', ':8443');
    const ws = new WebSocket(`${protocol}://${host}/ws/notifications?token=${token}`);
    wsRef.current = ws;

    ws.onmessage = (event) => {
      const notification = JSON.parse(event.data);
      addNotification(notification);
    };

    ws.onclose = () => {
      setTimeout(connectNotificationsWS, 5000);
    };
  };

  const addNotification = (notification) => {
    const newNotification = {
      id: Date.now(),
      ...notification,
      timestamp: notification.timestamp ?? new Date().toISOString(),
      read: false,
    };

    setNotifications((prev) => [newNotification, ...prev].slice(0, 50));
    setUnreadCount((prev) => prev + 1);

    if (window.Notification?.permission === 'granted') {
      new Notification(notification.title, {
        body: notification.message,
        icon: '/favicon.ico',
      });
    }
  };

  const markAllRead = () => {
    setNotifications((prev) => prev.map((item) => ({ ...item, read: true })));
    setUnreadCount(0);
  };

  const clearAll = () => {
    setNotifications([]);
    setUnreadCount(0);
  };

  const getNotificationIcon = (type) => {
    switch (type) {
      case 'connect': return 'ONLINE';
      case 'disconnect': return 'OFF';
      case 'file': return 'FILE';
      case 'screenshot': return 'SHOT';
      case 'location': return 'GPS';
      case 'alert': return 'WARN';
      default: return 'NOTE';
    }
  };

  const getTimeAgo = (timestamp) => {
    const seconds = Math.floor((Date.now() - new Date(timestamp).getTime()) / 1000);
    if (seconds < 60) return 'now';
    if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`;
    if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`;
    return `${Math.floor(seconds / 86400)}d ago`;
  };

  useEffect(() => {
    if (window.Notification?.permission === 'default') {
      Notification.requestPermission();
    }
  }, []);

  return (
    <>
      <button
        className="notification-bell"
        onClick={() => {
          setShowPanel(!showPanel);
          if (!showPanel) markAllRead();
        }}
        title="Notifications"
      >
        Alerts
        {unreadCount > 0 && <span className="notification-badge">{unreadCount}</span>}
      </button>

      {showPanel && (
        <div className="notification-panel">
          <div className="notification-header">
            <h3>Notifications</h3>
            <div className="notification-actions">
              <button onClick={markAllRead}>Read all</button>
              <button onClick={clearAll}>Clear</button>
              <button onClick={() => setShowPanel(false)}>Close</button>
            </div>
          </div>

          <div className="notification-list">
            {notifications.length === 0 ? (
              <div className="notification-empty">
                <p>No notifications</p>
              </div>
            ) : (
              notifications.map((notif) => (
                <div key={notif.id} className={`notification-item ${notif.read ? '' : 'unread'}`}>
                  <div className="notification-icon">{getNotificationIcon(notif.type)}</div>
                  <div className="notification-content">
                    <div className="notification-title">{notif.title}</div>
                    <div className="notification-message">{notif.message}</div>
                    <div className="notification-time">{getTimeAgo(notif.timestamp)}</div>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      )}

      <style>{`
        .notification-bell {
          position: relative;
          min-height: 40px;
          padding: 0 12px;
          border: 0;
          border-radius: 6px;
          color: #f4f8fa;
          background: #263038;
          cursor: pointer;
        }

        .notification-badge {
          position: absolute;
          top: -6px;
          right: -6px;
          background: #ef4444;
          color: white;
          border-radius: 50%;
          width: 20px;
          height: 20px;
          font-size: 12px;
          display: flex;
          align-items: center;
          justify-content: center;
        }

        .notification-panel {
          position: absolute;
          top: 72px;
          right: 28px;
          width: min(380px, calc(100vw - 32px));
          max-height: 500px;
          background: #171b1f;
          border: 1px solid #2b353d;
          border-radius: 8px;
          box-shadow: 0 10px 40px rgba(0, 0, 0, 0.3);
          z-index: 1000;
          display: flex;
          flex-direction: column;
        }

        .notification-header {
          display: flex;
          justify-content: space-between;
          align-items: center;
          gap: 12px;
          padding: 15px;
          border-bottom: 1px solid #2b353d;
        }

        .notification-header h3 {
          margin: 0;
        }

        .notification-actions {
          display: flex;
          gap: 8px;
        }

        .notification-actions button {
          background: transparent;
          border: none;
          color: #98a5ad;
          cursor: pointer;
          font-size: 12px;
        }

        .notification-list {
          overflow-y: auto;
          flex: 1;
        }

        .notification-item {
          display: flex;
          gap: 12px;
          padding: 12px 15px;
          border-bottom: 1px solid rgba(51, 65, 85, 0.3);
        }

        .notification-item.unread {
          background: rgba(38, 123, 156, 0.12);
          border-right: 3px solid #267b9c;
        }

        .notification-icon {
          width: 46px;
          color: #55b4d8;
          font-size: 12px;
          font-weight: 800;
        }

        .notification-content {
          flex: 1;
        }

        .notification-title {
          font-weight: 700;
          margin-bottom: 4px;
        }

        .notification-message,
        .notification-time,
        .notification-empty {
          color: #98a5ad;
          font-size: 13px;
        }

        .notification-empty {
          padding: 32px;
          text-align: center;
        }
      `}</style>
    </>
  );
}

export default Notifications;
