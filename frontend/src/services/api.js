import { jwtDecode } from 'jwt-decode';

const root = process.env.REACT_APP_API_URL || '/api/v1';
const key = 'taskify.session';
export const swaggerURL =
  process.env.NODE_ENV === 'development' && !process.env.REACT_APP_API_URL
    ? 'http://localhost:8080/swagger/index.html'
    : root.replace(/\/api\/v1$/, '') + '/swagger/index.html';
function restore() {
  try {
    const saved = JSON.parse(sessionStorage.getItem(key));
    if (
      saved?.refresh_token &&
      jwtDecode(saved.access_token).exp * 1000 > Date.now()
    )
      return saved;
  } catch {}
  sessionStorage.removeItem(key);
  return null;
}
let session = restore();
const listeners = new Set();
export const subscribe = (fn) => {
  listeners.add(fn);
  return () => listeners.delete(fn);
};
export const snapshot = () => session;
function save(pair) {
  if (pair) sessionStorage.setItem(key, JSON.stringify(pair));
  else sessionStorage.removeItem(key);
  session = pair;
  listeners.forEach((fn) => fn());
}
export function logout() {
  save(null);
}

async function send(path, method, body, token, signal) {
  const headers = {};
  if (token) headers.Authorization = 'Bearer ' + token;
  if (body) headers['Content-Type'] = 'application/json';
  const response = await fetch(root + path, {
    method,
    headers,
    body: JSON.stringify(body),
    signal,
  });
  if (response.status === 204) return { data: null };
  const data = await response.json().catch(() => null);
  if (!response.ok || data === null) {
    const error = new Error(
      data?.error || 'Could not reach Taskify. Try again.',
    );
    error.status = response.status;
    throw error;
  }
  return { data, total: Number(response.headers.get('X-Total-Count')) };
}

export async function signIn(credentials) {
  const { data } = await send('/auth/login', 'POST', credentials);
  save(data);
}
export const register = (body) => send('/auth/register', 'POST', body);

// One refresh at a time per tab. Discard late results if the user signed out.
let rotation;
export async function renew() {
  const previous = session;
  if (!previous) return;
  const remaining = jwtDecode(previous.access_token).exp * 1000 - Date.now();
  if (remaining <= 0) {
    logout();
    return;
  }
  if (remaining > 60000) return;
  if (rotation?.previous === previous) return rotation.promise;
  const promise = send('/auth/refresh', 'POST', {
    refresh_token: previous.refresh_token,
  })
    .then(({ data }) => {
      if (session === previous) save(data);
    })
    .catch((error) => {
      if (session === previous && [401, 403].includes(error.status)) logout();
      throw error;
    })
    .finally(() => {
      if (rotation?.previous === previous) rotation = null;
    });
  rotation = { previous, promise };
  return promise;
}

export async function api(path, method = 'GET', body, signal) {
  const current = session;
  await renew();
  if (
    !session ||
    !current ||
    jwtDecode(session.access_token).user_id !==
      jwtDecode(current.access_token).user_id
  )
    throw new Error('Sign in to continue.');
  const token = session.access_token;
  try {
    return await send(path, method, body, token, signal);
  } catch (error) {
    if (error.status === 401 && session?.access_token === token) logout();
    throw error;
  }
}
