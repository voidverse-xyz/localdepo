<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, shallowRef } from 'vue';
import { Check, Minus, Plus, Redo2, Undo2 } from '@lucide/vue';
import { arrangeTiles, editableGrid, gridArea, moveTile, needsFlow, resizeTile, sameGrid, subdivisions } from './layout';
import { useGridGesture } from './gridGesture';
import ResizeHandle from './ResizeHandle.vue';
import ServiceIcon from './ServiceIcon.vue';
import type { Service, Tile } from './types';

const props = defineProps<{
  layout: Tile[];
  services: Service[];
  initialId?: string;
  busy: boolean;
  error: string;
  conflict: boolean;
}>();
const emit = defineEmits<{ save: [grid: Tile[]]; close: [] }>();
const heading = ref<HTMLElement>();
const board = ref<HTMLElement>();
const services = computed(() => new Map(props.services.map((item) => [item.id, item])));
const draft = shallowRef(editableGrid(props.layout));
const selected = ref(props.layout.find((tile) => tile.i === props.initialId)?.i ?? draft.value[0]?.i);
const undoStack = shallowRef<Tile[][]>([]);
const redoStack = shallowRef<Tile[][]>([]);
const preview = shallowRef<Tile>();
const visible = computed(() => preview.value ? arrangeTiles(draft.value, preview.value) : draft.value);
const current = computed(() => visible.value.find((tile) => tile.i === selected.value));
const changed = computed(() => !sameGrid(props.layout, draft.value));
const blocked = computed(() => props.busy || !!preview.value);
const rows = computed(() => visible.value.reduce((count, tile) => Math.max(count, tile.y + tile.h + 2), 8));
const movement = useGridGesture(moveTile, showPreview, commit);
const steps = [
  { field: 'w', label: 'Width' },
  { field: 'h', label: 'Height' },
  { field: 'x', label: 'Column' },
  { field: 'y', label: 'Row' },
] as const;
type Field = typeof steps[number]['field'];

function name(id: string) {
  return services.value.get(id)?.name || 'Unavailable service';
}

function showPreview(tile?: Tile) {
  preview.value = tile;
}

function commit(tile: Tile) {
  preview.value = undefined;
  if (props.busy) return;
  const next = arrangeTiles(draft.value, tile);
  if (sameGrid(next, draft.value) || needsFlow(next)) return;
  undoStack.value = [...undoStack.value.slice(-79), draft.value];
  redoStack.value = [];
  draft.value = next;
  selected.value = tile.i;
}

function undo() {
  if (blocked.value || !undoStack.value.length) return;
  redoStack.value = [...redoStack.value, draft.value];
  draft.value = undoStack.value.at(-1)!;
  undoStack.value = undoStack.value.slice(0, -1);
}

function redo() {
  if (blocked.value || !redoStack.value.length) return;
  undoStack.value = [...undoStack.value, draft.value];
  draft.value = redoStack.value.at(-1)!;
  redoStack.value = redoStack.value.slice(0, -1);
}

function step(tile: Tile, field: Field, cells: number) {
  const delta = cells / subdivisions;
  switch (field) {
    case 'w': return resizeTile(tile, delta, 0);
    case 'h': return resizeTile(tile, 0, delta);
    case 'x': return moveTile(tile, delta, 0);
    case 'y': return moveTile(tile, 0, delta);
  }
}

function nudge(event: KeyboardEvent, tile: Tile) {
  if (blocked.value || event.altKey || event.metaKey || event.ctrlKey) return;
  const dx = Number(event.key === 'ArrowRight') - Number(event.key === 'ArrowLeft');
  const dy = Number(event.key === 'ArrowDown') - Number(event.key === 'ArrowUp');
  if (!dx && !dy) return;
  event.preventDefault();
  selected.value = tile.i;
  const change = event.shiftKey ? resizeTile : moveTile;
  commit(change(tile, dx / subdivisions, dy / subdivisions));
  revealTile();
}

function shortcuts(event: KeyboardEvent) {
  if ((!event.ctrlKey && !event.metaKey) || event.key.toLowerCase() !== 'z') return;
  event.preventDefault();
  if (event.shiftKey) redo();
  else undo();
}

function revealTile() {
  nextTick(() => board.value?.querySelector('.selected')?.scrollIntoView({ block: 'nearest' }));
}

function reload() {
  window.location.reload();
}

onMounted(() => {
  window.addEventListener('keydown', shortcuts);
  heading.value?.focus({ preventScroll: true });
  if (props.initialId) revealTile();
});
onUnmounted(() => window.removeEventListener('keydown', shortcuts));
</script>

<template>
  <header class="topbar">
    <div class="wrap top-inner">
      <h1 ref="heading" tabindex="-1">Arrange tiles</h1>
      <div class="header-actions">
        <button class="top-tool" :disabled="busy" @click="emit('close')">Cancel</button>
        <button class="edit-button" :disabled="blocked || !changed || conflict" @click="emit('save', draft)">
          <Check />{{ busy ? 'Saving…' : 'Save' }}
        </button>
      </div>
    </div>
  </header>

  <main class="wrap workspace">
    <div v-if="error" role="alert" class="alert">
      {{ error }}
      <button v-if="conflict" class="secondary" @click="reload">Reload layout</button>
    </div>
    <template v-if="current">
      <section class="canvas-panel" aria-label="Pinned services">
        <div class="canvas-tools">
          <p>Drag a tile to move it. Drag its corner to resize.</p>
          <div class="history">
            <button class="square quiet" aria-label="Undo" title="Undo" :disabled="blocked || !undoStack.length" @click="undo"><Undo2 /></button>
            <button class="square quiet" aria-label="Redo" title="Redo" :disabled="blocked || !redoStack.length" @click="redo"><Redo2 /></button>
          </div>
        </div>
        <div ref="board" class="layout-grid" data-resize-grid :style="{ '--rows': rows }">
          <div v-for="tile in visible" :key="tile.i" class="layout-tile" :data-id="tile.i"
            :class="{ selected: tile.i === selected, changing: tile.i === preview?.i }"
            :style="gridArea(tile)"
            @pointerdown.capture="!blocked && (selected = tile.i)">
            <button class="tile-face" :disabled="busy" :aria-label="name(tile.i)" :aria-pressed="tile.i === selected"
              :title="name(tile.i)" @click="selected = tile.i" @keydown="nudge($event, tile)"
              @touchstart.prevent @pointerdown="!blocked && movement.begin($event, tile)" @pointermove="movement.move"
              @pointerup="movement.finish" @pointercancel="movement.cancel" @lostpointercapture="movement.cancel">
              <ServiceIcon :name="name(tile.i)" :icon="services.get(tile.i)?.icon" />
              <strong>{{ name(tile.i) }}</strong>
            </button>
            <ResizeHandle :tile="tile" :name="name(tile.i)" :busy="busy" miniature
              @preview="showPreview" @commit="commit" />
          </div>
        </div>
      </section>

      <aside class="inspector">
        <label for="selected-tile">Selected tile</label>
        <select id="selected-tile" v-model="selected" :disabled="blocked" @change="revealTile">
          <option v-for="tile in draft" :key="tile.i" :value="tile.i">{{ name(tile.i) }}</option>
        </select>
        <div class="pair">
          <div v-for="{ field, label } in steps" :key="field" class="step">
            <span>{{ label }}</span>
            <div class="buttons">
              <button class="square quiet" :aria-label="'Decrease ' + label.toLowerCase()"
                :disabled="blocked || step(current, field, -1)[field] === current[field]"
                @click="commit(step(current, field, -1))"><Minus /></button>
              <output>{{ current[field] * subdivisions + (field === 'x' || field === 'y' ? 1 : 0) }}</output>
              <button class="square quiet" :aria-label="'Increase ' + label.toLowerCase()"
                :disabled="blocked || step(current, field, 1)[field] === current[field]"
                @click="commit(step(current, field, 1))"><Plus /></button>
            </div>
          </div>
        </div>
        <p class="keyboard-hint">Use arrow keys on a tile to move it. Hold Shift to resize.</p>
      </aside>
    </template>
    <div v-else class="empty">
      <h2>No pinned services</h2>
      <p>Pin services in Edit dashboard to arrange them here.</p>
      <button class="secondary" @click="emit('close')">Go back</button>
    </div>
  </main>
</template>

<style scoped>
.topbar { position: sticky; top: 0; z-index: 5; }
.top-inner { gap: 5px; }
h1 { font-size: clamp(1.1rem, 3vw, 1.5rem); }
h1:focus { outline: none; }
.top-tool { width: auto; }
.workspace {
  padding-top: 32px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 308px;
  gap: 22px;
  align-items: start;
}
.alert, .empty { grid-column: 1 / -1; }
.inspector, .canvas-panel {
  min-width: 0;
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 18px;
  box-shadow: var(--shadow);
  padding: 20px;
}
.canvas-panel { padding-top: 10px; }
.canvas-tools, .history { display: flex; align-items: center; justify-content: space-between; }
.canvas-tools { gap: 8px; margin-bottom: 13px; }
.canvas-tools p, .keyboard-hint { font-size: 0.88rem; line-height: 1.45; color: var(--muted); }
.history { gap: 2px; }
.layout-grid {
  --row-size: clamp(42px, 4.6vw, 60px);
  display: grid;
  grid-template-columns: repeat(40, minmax(0, 1fr));
  grid-auto-rows: calc(var(--row-size) / 4);
  min-height: calc(var(--rows) * var(--row-size));
  align-content: start;
  gap: 0;
  border-radius: 9px;
  background-color: var(--base);
  --fine: color-mix(in srgb, var(--line) 50%, transparent);
  background-image: linear-gradient(to right, var(--line) 1px, transparent 1px),
                    linear-gradient(to bottom, var(--line) 1px, transparent 1px),
                    linear-gradient(to right, var(--fine) 1px, transparent 1px),
                    linear-gradient(to bottom, var(--fine) 1px, transparent 1px);
  background-size: 10% var(--row-size), 10% var(--row-size),
                   2.5% calc(var(--row-size) / 4), 2.5% calc(var(--row-size) / 4);
  box-shadow: inset -1px -1px var(--line);
}
.layout-tile {
  position: relative;
  margin: 4px;
  min-width: 0;
  border-radius: 11px;
  border: 1px solid var(--button-line);
  background: var(--paper);
  box-shadow: var(--shadow);
  scroll-margin: 100px 0 16px;
  container-type: size;
}
.layout-tile.selected {
  z-index: 2;
  border-color: var(--primary);
  box-shadow: inset 0 0 0 1px var(--primary);
  background: var(--tint);
}
.layout-tile.changing { box-shadow: inset 0 0 0 2px var(--primary); }
.tile-face {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  min-height: 0;
  padding: 5px;
  flex-direction: column;
  gap: 6px;
  cursor: grab;
  touch-action: none;
  user-select: none;
  -webkit-touch-callout: none;
}
.tile-face:active { cursor: grabbing; }
.tile-face :deep(img) { pointer-events: none; }
.tile-face strong { max-width: 100%; overflow: hidden; text-overflow: ellipsis; font-weight: 630; }
.tile-face .service-icon { width: 36px; height: 36px; border-radius: 10px; }
.layout-tile:not(.selected) :deep(.miniature) {
  background: transparent;
  box-shadow: none;
  color: var(--dim);
  border: 0;
  bottom: -3px;
  right: -3px;
  width: 29px;
  min-height: 29px;
}
@container (max-height: 55px) {
  .tile-face { flex-direction: row; }
  .tile-face .service-icon { width: 28px; height: 28px; font-size: 0.86rem; }
}
@container (max-width: 125px) {
  .tile-face { gap: 3px; }
  .tile-face .service-icon { width: 25px; height: 25px; font-size: 0.86rem; }
  .tile-face strong { font-size: 0.78rem; }
}
@container (max-width: 68px) or ((max-height: 55px) and (max-width: 125px)) {
  .tile-face strong { display: none; }
}
.inspector { position: sticky; top: 100px; }
.inspector label { font-weight: 680; }
.inspector select {
  width: 100%;
  height: 46px;
  margin: 8px 0 20px;
  padding: 0 12px;
  background: var(--field);
  border: 1px solid var(--button-line);
  border-radius: 9px;
  font-size: 1rem;
}
.step { font-size: 0.91rem; font-weight: 610; }
.buttons { display: flex; justify-content: space-between; align-items: center; margin-top: 5px; border-radius: 10px; border: 1px solid var(--line); }
output { font-variant-numeric: tabular-nums; }
.keyboard-hint { margin-top: 18px; }
@media (max-width: 899px) {
  .workspace { grid-template-columns: minmax(0, 1fr); gap: 16px; padding-block: 16px 40px; }
  .inspector { position: static; }
  .keyboard-hint { display: none; }
  .canvas-panel { padding: 10px 12px 18px; }
  .layout-grid { --row-size: clamp(34px, 8vw, 46px); }
  .layout-tile { margin: 2px; border-radius: 8px; }
  .layout-tile:not(.selected) :deep(.miniature) { display: none; }
  .tile-face { font-size: 0.8rem; gap: 3px; }
  .tile-face .service-icon { width: 24px; height: 24px; font-size: 0.8rem; border-radius: 7px; }
  .tile-face strong { font-size: 0.74rem; }
  .header-actions { gap: 10px; }
}
@media (max-width: 380px) {
  .buttons button { width: 36px; }
  .inspector { padding: 14px; }
  .pair { gap: 10px; }
  .edit-button { padding-inline: 12px; }
}
</style>
