import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

describe('apiBase', () => {
  it('uses a relative /api path when the env var is unset/empty', async () => {
    vi.stubEnv('VITE_API_BASE_URL', '');
    vi.resetModules();

    const { apiUrl } = await import('../apiBase');
    expect(apiUrl('/accounts')).toBe('/api/accounts');
  });

  it('builds an absolute URL from a configured base', async () => {
    vi.stubEnv('VITE_API_BASE_URL', 'http://api.test');
    vi.resetModules();

    const { apiUrl } = await import('../apiBase');
    expect(apiUrl('/accounts')).toBe('http://api.test/api/accounts');
  });

  it('strips trailing slashes from the configured base', async () => {
    vi.stubEnv('VITE_API_BASE_URL', 'http://localhost:8080/');
    vi.resetModules();

    const { apiUrl } = await import('../apiBase');
    expect(apiUrl('/accounts')).toBe('http://localhost:8080/api/accounts');
  });

  afterEach(() => {
    vi.unstubAllEnvs();
    vi.resetModules();
  });
});

describe('authApiUrl', () => {
  beforeEach(() => {
    vi.resetModules();
    vi.stubEnv('VITE_AUTH_BASE_URL', 'http://localhost:8081/');
  });

  it('joins the configured auth origin with the auth prefix', async () => {
    const { authApiUrl } = await import('../apiBase');
    expect(authApiUrl('/login')).toBe('http://localhost:8081/api/auth/login');
  });

  it('falls back to a same-origin path when unset', async () => {
    vi.stubEnv('VITE_AUTH_BASE_URL', '');
    vi.resetModules();
    const { authApiUrl } = await import('../apiBase');
    expect(authApiUrl('/login')).toBe('/api/auth/login');
  });

  afterEach(() => {
    vi.unstubAllEnvs();
    vi.resetModules();
  });
});
