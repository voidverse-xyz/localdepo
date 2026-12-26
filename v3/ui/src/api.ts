import type { Access, Background, Change, Dashboard, Scan, ServiceInput, Theme, Tile, View } from './types';

export class ApiError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
  }
}

export class DashboardApi {
  private revision = '';

  load() {
    return this.request<{ config: Dashboard; access: Access }>('dashboard');
  }

  login(password: string) {
    return this.request<Access>('auth', 'POST', { password });
  }

  logout() {
    return this.request<void>('auth', 'DELETE');
  }

  scan() {
    return this.request<Scan>('scan', 'POST');
  }

  saveService(id: string | undefined, data: ServiceInput) {
    return id
      ? this.request<Dashboard>('services/' + encodeURIComponent(id), 'PUT', data)
      : this.request<Dashboard>('services', 'POST', data);
  }

  deleteService(id: string) {
    return this.request<Dashboard>('services/' + encodeURIComponent(id), 'DELETE');
  }

  saveView(view: View) {
    return this.request<Dashboard>('preferences', 'PUT', { view });
  }

  arrange(change: Change) {
    return this.request<Dashboard>('layout', 'POST', change);
  }

  saveGrid(grid: Tile[]) {
    return this.request<Dashboard>('layout', 'PUT', { grid });
  }

  appearance(background: Background, theme: Theme) {
    return this.request<Dashboard>('background', 'PUT', { ...background, theme });
  }

  async upload(file: File) {
    if (file.size > 8 * 1024 * 1024) throw new Error('Choose an image up to 8 MiB.');
    const body = new FormData();
    body.set('file', file);
    const result = await this.request<{ path: string }>('upload', 'POST', body);
    return result.path;
  }

  private async request<T>(path: string, method = 'GET', input?: object): Promise<T> {
    const headers = new Headers();
    let body: BodyInit | undefined;
    if (input instanceof FormData) {
      body = input;
    } else if (input) {
      headers.set('Content-Type', 'application/json');
      body = JSON.stringify(input);
    }
    if (this.revision && method !== 'GET') headers.set('If-Match', this.revision);
    let response: Response;
    try {
      response = await fetch('/api/' + path, { method, body, headers });
    } catch {
      throw new ApiError('Can’t reach LocalDepo. Check the connection and reload to confirm any changes.', 0);
    }
    if (response.status === 204) return undefined as T;
    const data = await response.json().catch(() => null);
    if (!response.ok || !data) {
      throw new ApiError(data?.error || 'The server returned an unexpected response.', response.status);
    }
    const revision = response.headers.get('etag');
    if (revision) this.revision = revision;
    return data as T;
  }
}
