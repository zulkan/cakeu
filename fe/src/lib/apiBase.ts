const rawBase = (import.meta.env.VITE_API_BASE_URL ?? '').trim().replace(/\/+$/, '');
const rawAuthBase = (import.meta.env.VITE_AUTH_BASE_URL ?? '').trim().replace(/\/+$/, '');

export const API_BASE_URL = rawBase;
export const AUTH_API_BASE_URL = rawAuthBase;

export function apiUrl(path: string): string {
  return `${API_BASE_URL}/api${path}`;
}

export function authApiUrl(path: string): string {
  return `${AUTH_API_BASE_URL}/api/auth${path}`;
}
