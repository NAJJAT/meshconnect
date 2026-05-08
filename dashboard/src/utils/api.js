const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? '';

export function getToken() {
  return window.localStorage.getItem('meshconnect_token');
}

export function setToken(token) {
  window.localStorage.setItem('meshconnect_token', token);
}

export function clearToken() {
  window.localStorage.removeItem('meshconnect_token');
}

export async function apiRequest(path, options = {}) {
  const headers = new Headers(options.headers);
  headers.set('Content-Type', 'application/json');

  const token = getToken();
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }

  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    headers,
  });

  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(data.error ?? 'request_failed');
  }
  return data;
}

export async function login(username, password) {
  const data = await apiRequest('/api/login', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  });
  setToken(data.token);
  return data;
}
