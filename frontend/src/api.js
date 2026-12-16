// En desarrollo se usa el proxy de Vite; en producción, las URLs definidas al compilar.
const ENDORSE_URL =
  import.meta.env.VITE_ENDORSEMENT_API_URL ?? (import.meta.env.DEV ? '/svc/endorse' : 'http://localhost:3000');
const ROUTES_URL =
  import.meta.env.VITE_ROUTE_API_URL ?? (import.meta.env.DEV ? '/svc/routes' : 'http://localhost:8080');

export class ApiError extends Error {
  constructor(status, message, data) {
    super(message);
    this.status = status;
    this.data = data;
  }
}

async function post(url, body, token) {
  let res;
  try {
    res = await fetch(url, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, 'No se pudo conectar con el servicio', null);
  }

  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  if (!res.ok) {
    throw new ApiError(res.status, data?.message || res.statusText || 'Error', data);
  }
  return data;
}

export const login = (username, password) =>
  post(`${ENDORSE_URL}/api/v1/auth/login`, { username, password });

export const translateEndorsement = (token, payload) =>
  post(`${ENDORSE_URL}/api/v1/endorse/translate`, payload, token);

export const optimalRoute = (token, payload) =>
  post(`${ROUTES_URL}/api/v1/routes/optimal`, payload, token);
