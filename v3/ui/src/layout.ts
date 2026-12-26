import type { Service, Tile } from './types.ts';

// Store positions in the original ten-column units. Only rendering and the
// layout controls use the smaller cells, so existing layouts need no migration.
export const subdivisions = 4;
export const gridColumns = 10;
const cells = gridColumns * subdivisions;
const minimumWidth = 3 / subdivisions;

export function snap(value: number) {
  return Math.round(value * subdivisions) / subdivisions;
}

export function gridArea(tile: Tile) {
  return {
    gridColumn: (tile.x * subdivisions + 1) + ' / span ' + tile.w * subdivisions,
    gridRow: (tile.y * subdivisions + 1) + ' / span ' + tile.h * subdivisions,
  };
}

export function serviceURL(value: string) {
  try {
    const url = new URL(value);
    if ((url.protocol === 'http:' || url.protocol === 'https:') && !url.username && !url.password) return url;
  } catch {
    // A broken legacy entry should still be editable.
  }
  return null;
}

export function imageURL(value = '') {
  if (/^\/(?!\/)[\w./-]+$/.test(value) || /^data:image\/(?:png|jpeg|webp|gif|avif);base64,/i.test(value)) {
    return value;
  }
  return serviceURL(value)?.href;
}

export function filtered(services: Service[], query: string, editing: boolean) {
  const word = query.trim().toLocaleLowerCase();
  return services.filter((app) => (editing || app.enabled) &&
    (app.name + ' ' + app.url).toLocaleLowerCase().includes(word));
}

export function orderedTiles(tiles: Tile[], services: Service[]) {
  const known = new Map(services.map((service) => [service.id, service]));
  const sorted = [...tiles].sort((a, b) => a.y - b.y || a.x - b.x);
  return sorted.flatMap((tile) => {
    const service = known.get(tile.i);
    if (!service) return [];
    known.delete(tile.i);
    return [{ service, tile }];
  });
}

// 0.1.1 allowed overlaps. Show those dashboards as a flowing grid so
// every tile stays reachable without rewriting the saved geometry.
export function needsFlow(tiles: Tile[]) {
  const taken = new Set<number>();
  for (const { x, y, w, h } of tiles) {
    if (x < 0 || y < 0 || w < minimumWidth || h < 1 || x + w > gridColumns || y > 2048 || h > 12) return true;
    for (let row = y * subdivisions; row < (y + h) * subdivisions; row++) {
      for (let col = x * subdivisions; col < (x + w) * subdivisions; col++) {
        const key = row * cells + col;
        if (taken.has(key)) return true;
        taken.add(key);
      }
    }
  }
  return false;
}

export function resizeTile(tile: Tile, across: number, down: number): Tile {
  return {
    ...tile,
    w: Math.min(gridColumns - tile.x, Math.max(minimumWidth, tile.w + snap(across))),
    h: Math.min(12, Math.max(1, tile.h + snap(down))),
  };
}

// Keep the active tile under the pointer. Each column tracks the first free
// row beneath the other tiles, processed in their original reading order.
function displacedRows(grid: Tile[], next: Tile) {
  const rows: Record<string, number> = Object.create(null);
  const floor = Array<number>(cells).fill(0);
  const rest = grid.filter((tile) => tile.i !== next.i).sort((a, b) => a.y - b.y || a.x - b.x);
  for (const tile of rest) {
    const right = tile.x + tile.w;
    let row = Math.max(tile.y, ...floor.slice(tile.x * subdivisions, right * subdivisions));
    if (tile.x < next.x + next.w && right > next.x && row < next.y + next.h && row + tile.h > next.y) {
      row = next.y + next.h;
    }
    if (row !== tile.y) rows[tile.i] = row;
    floor.fill(row + tile.h, tile.x * subdivisions, right * subdivisions);
  }
  return rows;
}

export function placement(grid: Tile[], original: Tile, next: Tile) {
  const growing = next.w > original.w || next.h > original.h;
  const anchored = original.x === next.x && original.y === next.y;
  return {
    action: 'place' as const, id: next.i, x: next.x, y: next.y, width: next.w, height: next.h,
    rows: anchored && growing && !needsFlow(grid) ? displacedRows(grid, next) : {},
  };
}

export function moveTile(tile: Tile, across: number, down: number): Tile {
  return {
    ...tile,
    x: Math.max(0, Math.min(gridColumns - tile.w, tile.x + snap(across))),
    y: Math.max(0, Math.min(2048, tile.y + snap(down))),
  };
}

export function sameGrid(a: Tile[], b: Tile[]) {
  return a.length === b.length && a.every((tile, index) => {
    const other = b[index];
    return tile.i === other.i && tile.x === other.x && tile.y === other.y &&
      tile.w === other.w && tile.h === other.h;
  });
}

export function arrangeTiles(grid: Tile[], next: Tile): Tile[] {
  const rows = displacedRows(grid, next);
  return grid.map((tile) => {
    if (tile.i === next.i) return next;
    return rows[tile.i] === undefined ? tile : { ...tile, y: rows[tile.i] };
  });
}

// Give overlapping legacy layouts an editable starting point. The server still
// has the original positions until the user explicitly saves the draft.
export function editableGrid(grid: Tile[]) {
  if (!needsFlow(grid)) return grid;
  const ordered = [...grid].sort((a, b) => a.y - b.y || a.x - b.x);
  const floor = Array<number>(cells).fill(0);
  const normalized = new Map<string, Tile>();
  for (const tile of ordered) {
    const x = Math.max(0, Math.min(gridColumns - minimumWidth, tile.x));
    const sized = resizeTile({ ...tile, x }, 0, 0);
    const y = Math.max(0, Math.min(2048, tile.y), ...floor.slice(x * subdivisions, (x + sized.w) * subdivisions));
    normalized.set(tile.i, { ...sized, y });
    floor.fill(y + sized.h, x * subdivisions, (x + sized.w) * subdivisions);
  }
  return grid.map((tile) => normalized.get(tile.i)!);
}
