// Lightweight, self-contained API helpers.
//
// The plugin frontend does not depend on Answer's internal request module so
// that it stays portable. It reads the same auth token Answer stores in
// localStorage and sends it as the `Authorization` header, exactly like the
// host's request interceptor does.

const TOKEN_KEY = '_a_ltk_';

export const API = {
  pending: '/answer/api/v1/plugin/tandc_dpp/pending',
  accept: '/answer/api/v1/plugin/tandc_dpp/accept',
  adminDocuments: '/answer/admin/api/plugin/tandc_dpp/admin/documents',
  adminRequired: (doc: string) =>
    `/answer/admin/api/plugin/tandc_dpp/admin/documents/${doc}/required`,
  adminVersions: (doc: string) =>
    `/answer/admin/api/plugin/tandc_dpp/admin/documents/${doc}/versions`,
};

export function authToken(): string {
  try {
    return localStorage.getItem(TOKEN_KEY) || '';
  } catch {
    return '';
  }
}

export function apiGet(path: string): Promise<Response> {
  return fetch(path, {
    headers: { Authorization: authToken() },
  });
}

export function apiPost(path: string, body?: unknown): Promise<Response> {
  return fetch(path, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: authToken(),
    },
    body: JSON.stringify(body || {}),
  });
}
