export type View = 'list' | 'grid';
export type Theme = 'system' | 'dark' | 'light';
export type Access = {
  mode: 'passwordless' | 'password' | 'invalid';
  authed: boolean;
};

export interface Service {
  id: string;
  name: string;
  url: string;
  icon?: string;
  source: 'manual' | 'discovered';
  definitionId?: string;
  enabled: boolean;
  bg?: string;
  fg?: string;
  bgOpacity?: number;
}

export type ServiceInput = Omit<Service, 'id' | 'source' | 'definitionId'> & { pinned: boolean };
export type Tile = { i: string; x: number; y: number; w: number; h: number };
export type Change =
  | { action: 'earlier' | 'later' | 'pin' | 'unpin'; id: string }
  | { action: 'swap'; id: string; target: string }
  | { action: 'place'; id: string; x: number; y: number; width: number; height: number; rows?: Record<string, number> }
  | { action: 'move'; id: string; x: number; y: number };

export interface Background {
  color: { enabled: boolean; value: string };
  image: { enabled: boolean; path: string; fit: 'cover' | 'contain' | 'tile' | 'center'; blur: number };
  effect: { enabled: boolean; type: 'starfield' | 'rain' | 'snow' | 'none'; options: Record<string, number> };
  overlay: { enabled: boolean; dim: number; blur: number };
}

export interface Dashboard {
  services: Service[];
  layout: { grid: Tile[] };
  background: Background;
  ui: { theme: Theme };
  view: { mode: View };
}

export type Scan = { config: Dashboard; added: number; found: number; partial: boolean };
