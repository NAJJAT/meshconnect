import React, { useEffect, useRef, useState } from 'react';
import { apiRequest } from '../utils/api.js';

function RemoteDesktop({ token, deviceId = 'demo-windows-01', onBack }) {
  const canvasRef = useRef(null);
  const wsRef = useRef(null);

  const [connected, setConnected] = useState(false);
  const [streaming, setStreaming] = useState(false);
  const [sessionId, setSessionId] = useState(null);
  const [error, setError] = useState('');

  const startRemoteSession = async () => {
    try {
      setError('');
      const response = await apiRequest('/api/remote/start', {
        method: 'POST',
        body: JSON.stringify({
          device_id: deviceId,
        }),
      });

      const session = response.session_id;
      setSessionId(session);
      connectWebRTC(session);
    } catch (err) {
      setError('Failed to start remote desktop session');
    }
  };

  const connectWebRTC = (session) => {
    const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws';
    const host = window.location.host.replace(':5173', ':8443');
    const wsUrl = `${protocol}://${host}/ws/remote?role=viewer&id=${session}&peer_id=viewer_${Date.now()}`;

    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;

    ws.onopen = () => {
      setConnected(true);
    };

    ws.onmessage = (event) => {
      const msg = JSON.parse(event.data);

      switch (msg.type) {
        case 'connected':
          break;
        case 'offer':
          handleRTCSignal(msg);
          break;
        case 'frame':
          displayFrame(msg.data);
          break;
        default:
          break;
      }
    };

    ws.onerror = () => {
      setError('Remote signaling connection failed');
    };

    ws.onclose = () => {
      setConnected(false);
      setStreaming(false);
    };
  };

  const handleRTCSignal = () => {
    // Placeholder for full WebRTC offer/answer flow.
  };

  const displayFrame = (base64Data) => {
    if (!canvasRef.current) return;

    const canvas = canvasRef.current;
    const ctx = canvas.getContext('2d');
    const img = new Image();

    img.onload = () => {
      canvas.width = img.width;
      canvas.height = img.height;
      ctx.drawImage(img, 0, 0);
      if (!streaming) setStreaming(true);
    };

    img.src = `data:image/png;base64,${base64Data}`;
  };

  const sendRemoteEvent = (payload) => {
    if (!wsRef.current || wsRef.current.readyState !== WebSocket.OPEN) return;
    wsRef.current.send(JSON.stringify(payload));
  };

  const handleMouseMove = (event) => {
    if (!canvasRef.current) return;

    const canvas = canvasRef.current;
    const rect = canvas.getBoundingClientRect();
    const x = (event.clientX - rect.left) / rect.width;
    const y = (event.clientY - rect.top) / rect.height;

    sendRemoteEvent({
      type: 'mouse_move',
      x,
      y,
    });
  };

  const handleMouseClick = (event) => {
    const button = event.button === 0 ? 'left' : event.button === 2 ? 'right' : 'middle';
    sendRemoteEvent({
      type: 'mouse_click',
      button,
    });
  };

  const handleContextMenu = (event) => {
    event.preventDefault();
    handleMouseClick(event);
  };

  const handleWheel = (event) => {
    sendRemoteEvent({
      type: 'mouse_scroll',
      delta: event.deltaY,
    });
  };

  const handleKeyDown = (event) => {
    if (['Tab', 'Escape', 'F5'].includes(event.key)) {
      event.preventDefault();
    }

    sendRemoteEvent({
      type: 'key_press',
      key: event.key,
      code: event.code,
      ctrlKey: event.ctrlKey,
      altKey: event.altKey,
      shiftKey: event.shiftKey,
    });
  };

  useEffect(() => {
    return () => {
      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, []);

  return (
    <div className="remote-desktop-page">
      <div className="remote-header">
        <button onClick={onBack} className="btn btn-outline">
          Back
        </button>
        <h2>Remote Desktop</h2>
        <div className="remote-status">
          <span className={`badge ${connected ? 'badge-online' : 'badge-offline'}`}>
            {connected ? 'Connected' : 'Disconnected'}
          </span>
          {!streaming && (
            <button onClick={startRemoteSession} className="btn btn-primary">
              Start Control
            </button>
          )}
        </div>
      </div>

      {error && <div className="error-message">{error}</div>}

      <div className="remote-viewport">
        {!streaming ? (
          <div className="remote-placeholder">
            <div className="spinner" />
            <p>Press Start Control to connect to the device</p>
            {sessionId && <p>Session: {sessionId}</p>}
          </div>
        ) : (
          <canvas
            ref={canvasRef}
            className="remote-canvas"
            onMouseMove={handleMouseMove}
            onClick={handleMouseClick}
            onContextMenu={handleContextMenu}
            onWheel={handleWheel}
            tabIndex={0}
            onKeyDown={handleKeyDown}
          />
        )}
      </div>

      <div className="remote-controls">
        <div className="control-group">
          <h4>Mouse</h4>
          <button className="btn btn-outline" onClick={() => sendRemoteEvent({ type: 'mouse_click', button: 'left' })}>
            Left
          </button>
          <button className="btn btn-outline" onClick={() => sendRemoteEvent({ type: 'mouse_click', button: 'right' })}>
            Right
          </button>
          <button className="btn btn-outline" onClick={() => sendRemoteEvent({ type: 'mouse_click', button: 'middle' })}>
            Middle
          </button>
        </div>

        <div className="control-group">
          <h4>Keyboard</h4>
          <button className="btn btn-outline" onClick={() => sendRemoteEvent({ type: 'key_press', key: 'Escape' })}>
            Esc
          </button>
          <button className="btn btn-outline" onClick={() => sendRemoteEvent({ type: 'key_press', key: 'Tab' })}>
            Tab
          </button>
          <button className="btn btn-outline" onClick={() => sendRemoteEvent({ type: 'key_press', key: 'Enter' })}>
            Enter
          </button>
        </div>

        <button
          className="btn btn-danger"
          onClick={() => {
            wsRef.current?.close();
            setStreaming(false);
          }}
        >
          Stop
        </button>
      </div>

      <style>{`
        .remote-desktop-page {
          padding: 20px 0;
        }

        .remote-header {
          display: flex;
          align-items: center;
          justify-content: space-between;
          margin-bottom: 20px;
          gap: 20px;
        }

        .remote-status {
          display: flex;
          align-items: center;
          gap: 15px;
        }

        .remote-viewport {
          background: #000;
          border-radius: 12px;
          min-height: 600px;
          display: flex;
          align-items: center;
          justify-content: center;
          border: 2px solid var(--border, #334155);
          overflow: auto;
          position: relative;
        }

        .remote-canvas {
          display: block;
          max-width: 100%;
          height: auto;
          cursor: crosshair;
        }

        .remote-canvas:focus {
          outline: 2px solid var(--primary, #10b981);
        }

        .remote-placeholder {
          text-align: center;
          padding: 60px;
        }

        .remote-controls {
          display: flex;
          gap: 20px;
          margin-top: 20px;
          padding: 20px;
          background: var(--bg-card, #1e293b);
          border-radius: 10px;
          border: 1px solid var(--border, #334155);
          flex-wrap: wrap;
          align-items: center;
        }

        .control-group {
          display: flex;
          align-items: center;
          gap: 8px;
        }

        .control-group h4 {
          margin: 0 10px 0 0;
          color: var(--text-muted, #94a3b8);
          font-size: 12px;
        }

        .error-message {
          background: rgba(239, 68, 68, 0.1);
          border: 1px solid rgba(239, 68, 68, 0.3);
          color: #ef4444;
          padding: 12px;
          border-radius: 8px;
          margin-bottom: 20px;
        }
      `}</style>
    </div>
  );
}

export default RemoteDesktop;
