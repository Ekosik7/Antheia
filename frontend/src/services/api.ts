const baseUrl = (import.meta.env?.VITE_API_BASE_URL?.trim() || '/api/v1').replace(/\/+$/, '');
const guestKey = 'antheia:guest:' + baseUrl;
const guestIdPattern = /^[0-9a-f]{32}$/;

export type FieldErrors = Record<string, string>;

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields: FieldErrors;

  constructor(status: number, code: string, message: string, fields: FieldErrors = {}) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.fields = fields;
  }
}

interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  json?: object;
}

async function request<T>(path: string, { method = 'GET', json }: RequestOptions, guestId?: string): Promise<T> {
  const headers = new Headers({ Accept: 'application/json' });
  if (guestId) headers.set('X-Guest-ID', guestId);
  if (json) headers.set('Content-Type', 'application/json');

  let response: Response;
  try {
    response = await fetch(baseUrl + path, {
      method,
      headers,
      body: json ? JSON.stringify(json) : undefined,
      credentials: 'omit',
      redirect: 'error',
      signal: AbortSignal.timeout(15000),
    });
  } catch {
    throw new ApiError(0, 'network_error', 'Could not reach ANTHEIA. Check the local server and try again.');
  }

  if (response.status === 204) return undefined as T;
  if (!response.ok) {
    const envelope: { error?: { code?: string; message?: string; fields?: FieldErrors } } | null =
      await response.json().catch(() => null);
    const detail = envelope?.error;
    throw new ApiError(
      response.status,
      detail?.code ?? 'request_failed',
      detail?.message ?? 'The server could not complete the request. Please try again.',
      detail?.fields,
    );
  }

  try {
    return await response.json() as T;
  } catch {
    throw new ApiError(response.status, 'invalid_response', 'ANTHEIA returned an unreadable response.');
  }
}

function storedGuest(): string | undefined {
  try {
    const id = sessionStorage.getItem(guestKey);
    return id && guestIdPattern.test(id) ? id : undefined;
  } catch {
    return undefined;
  }
}

let activeGuest = storedGuest();
let registration: Promise<string> | undefined;

function rememberGuest(id: string | undefined) {
  activeGuest = id;
  try {
    if (id) sessionStorage.setItem(guestKey, id);
    else sessionStorage.removeItem(guestKey);
  } catch {
    // Keep the guest available in memory when browser storage is disabled.
  }
}

async function getGuest(): Promise<string> {
  if (activeGuest) return activeGuest;
  registration ??= request<{ guestId: string }>('/guests', { method: 'POST' }).then(({ guestId }) => {
    if (typeof guestId !== 'string' || !guestIdPattern.test(guestId)) {
      throw new ApiError(201, 'invalid_response', 'ANTHEIA returned an invalid guest session.');
    }
    rememberGuest(guestId);
    return guestId;
  }).finally(() => {
    registration = undefined;
  });
  return registration;
}

export async function guestRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const id = await getGuest();
  try {
    return await request<T>(path, options, id);
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401 || error.code !== 'invalid_guest_id') throw error;
    // The middleware rejects the old guest before a write reaches its handler.
    if (activeGuest === id) rememberGuest(undefined);
    return request<T>(path, options, await getGuest());
  }
}
