import { api, renew, signIn, register, logout, snapshot } from './api';
function pair(seconds, refresh_token) {
  const claims = {
    user_id: 'member',
    exp: Math.floor(Date.now() / 1000) + seconds,
  };
  return {
    access_token: 'test.' + btoa(JSON.stringify(claims)) + '.sig',
    refresh_token,
  };
}
function response(data, status = 200) {
  return {
    ok: status < 400,
    status,
    json: async () => data,
    headers: { get: () => '12' },
  };
}
beforeEach(() => {
  global.fetch = jest.fn();
});
afterEach(() => {
  logout();
  delete global.fetch;
});
test('register and reject invalid credentials', async () => {
  fetch
    .mockResolvedValueOnce(response({}, 201))
    .mockResolvedValueOnce(response({ error: 'Denied' }, 401));
  await register({ username: 'test' });
  await expect(signIn({})).rejects.toThrow('Denied');
  expect(snapshot()).toBeNull();
});
test('parallel calls share a single refresh and send the new access token', async () => {
  const fresh = pair(3600, 'next');
  fetch
    .mockResolvedValueOnce(response(pair(30, 'first')))
    .mockResolvedValueOnce(response(fresh))
    .mockResolvedValue(response([]));
  await signIn({});
  const [first] = await Promise.all([api('/tasks'), api('/tasks')]);
  expect(fetch).toHaveBeenCalledTimes(4);
  expect(fetch.mock.calls[2][1].headers.Authorization).toBe(
    'Bearer ' + fresh.access_token,
  );
  expect(first.total).toBe(12);
  expect(snapshot()).toEqual(fresh);
});
test('sign out during rotation cannot restore a session', async () => {
  fetch
    .mockResolvedValueOnce(response(pair(30, 'old')))
    .mockResolvedValueOnce(response(pair(3600, 'new')));
  await signIn({});
  const pending = renew();
  logout();
  await pending;
  expect(snapshot()).toBeNull();
});
test('expire the session if a refresh is denied', async () => {
  fetch
    .mockResolvedValueOnce(response(pair(30, 'old')))
    .mockResolvedValueOnce(response({ error: 'Expired' }, 401));
  await signIn({});
  await expect(renew()).rejects.toThrow('Expired');
  expect(snapshot()).toBeNull();
});
