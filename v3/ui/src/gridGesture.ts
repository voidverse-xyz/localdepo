import { onUnmounted } from 'vue';
import { gridColumns, subdivisions } from './layout';
import type { Tile } from './types';

interface Session {
  element: HTMLElement;
  pointer: number;
  tile: Tile;
  startX: number;
  startY: number;
  colSize: number;
  rowSize: number;
}

export function useGridGesture(
  transform: (tile: Tile, across: number, down: number) => Tile,
  preview: (tile?: Tile) => void,
  commit: (tile: Tile) => void,
) {
  let session: Session | undefined;
  let dragged = false;

  function begin(event: PointerEvent, tile: Tile) {
    if (session || !event.isPrimary || event.button !== 0) return;
    dragged = false;
    const element = event.currentTarget as HTMLElement;
    const grid = element.closest<HTMLElement>('[data-resize-grid]');
    if (!grid) return;
    const css = getComputedStyle(grid);
    const colSize = (grid.clientWidth + parseFloat(css.columnGap)) / gridColumns;
    const rowSize = (parseFloat(css.gridAutoRows) + parseFloat(css.rowGap)) * subdivisions;
    if (!Number.isFinite(rowSize) || !Number.isFinite(colSize)) return;
    element.setPointerCapture(event.pointerId);
    session = {
      element, pointer: event.pointerId, tile,
      startX: event.pageX, startY: event.pageY, colSize, rowSize,
    };
    window.addEventListener('keydown', escape, true);
  }

  function position(event: PointerEvent) {
    if (!session || session.pointer !== event.pointerId) return;
    const dx = event.pageX - session.startX;
    const dy = event.pageY - session.startY;
    if (Math.hypot(dx, dy) > 5) dragged = true;
    return transform(session.tile, dx / session.colSize, dy / session.rowSize);
  }

  function move(event: PointerEvent) {
    const next = position(event);
    if (next && dragged) preview(next);
  }

  function finish(event: PointerEvent) {
    const next = position(event);
    if (!next || !session) return;
    const original = session.tile;
    release();
    if (next.x !== original.x || next.y !== original.y || next.w !== original.w || next.h !== original.h) {
      commit(next);
    } else {
      preview();
    }
  }

  function release() {
    const current = session;
    session = undefined;
    window.removeEventListener('keydown', escape, true);
    if (current?.element.hasPointerCapture(current.pointer)) {
      current.element.releasePointerCapture(current.pointer);
    }
  }

  function cancel() {
    if (!session) return;
    dragged = true;
    release();
    preview();
  }

  function escape(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      event.preventDefault();
      event.stopPropagation();
      cancel();
    }
  }

  onUnmounted(release);
  return { begin, move, finish, cancel, wasDragged: () => dragged };
}
