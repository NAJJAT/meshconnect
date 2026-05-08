import { useEffect, useMemo, useState } from 'react';
import { Activity, Laptop, LogOut, RefreshCw, ShieldCheck, Smartphone } from 'lucide-react';
import { apiRequest, clearToken, getToken, login } from './utils/api.js';
import Notifications from './components/Notifications.jsx';
import './App.css';

export default function App() {
  const [token, setTokenState] = useState(() => getToken());
  const [username, setUsername] = useState('admin');
  const [password, setPassword] = useState('change-me');
  const [devices, setDevices] = useState([]);
  const [activityLog, setActivityLog] = useState([]);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const stats = useMemo(() => {
    const online = devices.filter((device) => device.status === 'online').length;
    return {
      total: devices.length,
      online,
      offline: devices.length - online,
    };
  }, [devices]);

  async function loadDashboard() {
    setLoading(true);
    setError('');
    try {
      const [deviceData, activityData] = await Promise.all([
        apiRequest('/api/devices'),
        apiRequest('/api/activity'),
      ]);
      setDevices(deviceData.devices ?? []);
      setActivityLog(activityData.activity ?? []);
    } catch (err) {
      setError(err.message);
      if (err.message === 'invalid_token' || err.message === 'missing_token') {
        clearToken();
        setTokenState(null);
      }
    } finally {
      setLoading(false);
    }
  }

  async function handleLogin(event) {
    event.preventDefault();
    setLoading(true);
    setError('');
    try {
      const data = await login(username, password);
      setTokenState(data.token);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  function handleLogout() {
    clearToken();
    setTokenState(null);
    setDevices([]);
    setActivityLog([]);
  }

  useEffect(() => {
    if (token) {
      loadDashboard();
    }
  }, [token]);

  if (!token) {
    return (
      <main className="login-screen">
        <form className="login-panel" onSubmit={handleLogin}>
          <ShieldCheck size={36} />
          <div>
            <h1>MeshConnect</h1>
            <p>Authorized device management dashboard</p>
          </div>
          <label>
            Username
            <input value={username} onChange={(event) => setUsername(event.target.value)} />
          </label>
          <label>
            Password
            <input
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
          </label>
          {error && <div className="error-box">{error}</div>}
          <button disabled={loading}>{loading ? 'Signing in...' : 'Sign in'}</button>
        </form>
      </main>
    );
  }

  return (
    <main className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <ShieldCheck size={28} />
          <span>MeshConnect</span>
        </div>
        <nav>
          <a className="active">Dashboard</a>
          <a>Devices</a>
          <a>Activity</a>
        </nav>
        <button className="ghost-button" onClick={handleLogout}>
          <LogOut size={18} />
          Logout
        </button>
      </aside>

      <section className="content">
        <header className="topbar">
          <div>
            <p className="eyebrow">VPS control plane</p>
            <h1>Device Overview</h1>
          </div>
          <button className="icon-button" onClick={loadDashboard} disabled={loading} title="Refresh">
            <RefreshCw size={18} />
          </button>
          <Notifications token={token} />
        </header>

        {error && <div className="error-box">{error}</div>}

        <section className="stats-grid">
          <StatCard label="Total Devices" value={stats.total} />
          <StatCard label="Online" value={stats.online} tone="success" />
          <StatCard label="Offline" value={stats.offline} tone="muted" />
        </section>

        <section className="section-block">
          <h2>Devices</h2>
          <div className="device-grid">
            {devices.map((device) => (
              <DeviceCard key={device.id} device={device} />
            ))}
          </div>
        </section>

        <section className="section-block">
          <h2>Activity</h2>
          <div className="activity-list">
            {activityLog.map((item) => (
              <div className="activity-row" key={item.id}>
                <span>{new Date(item.timestamp).toLocaleString()}</span>
                <strong>{item.action}</strong>
                <code>{item.device_id}</code>
              </div>
            ))}
          </div>
        </section>
      </section>
    </main>
  );
}

function StatCard({ label, value, tone = 'default' }) {
  return (
    <article className={`stat-card ${tone}`}>
      <span>{label}</span>
      <strong>{value}</strong>
    </article>
  );
}

function DeviceCard({ device }) {
  const Icon = device.device_type === 'android' || device.device_type === 'ios' ? Smartphone : Laptop;

  return (
    <article className="device-card">
      <div className="device-heading">
        <Icon size={22} />
        <div>
          <h3>{device.name}</h3>
          <p>{device.ip}</p>
        </div>
        <span className={`status ${device.status}`}>{device.status}</span>
      </div>
      <dl>
        <div>
          <dt>OS</dt>
          <dd>{device.os}</dd>
        </div>
        <div>
          <dt>Last Seen</dt>
          <dd>{new Date(device.last_seen).toLocaleString()}</dd>
        </div>
      </dl>
      <div className="device-actions">
        <button>Files</button>
        <button>Screenshot</button>
        <button>Remote</button>
      </div>
    </article>
  );
}
