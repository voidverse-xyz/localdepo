<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue';
import ServiceCard from './ServiceCard.vue';
import { gridArea, gridColumns, needsFlow, orderedTiles, placement, snap, subdivisions } from './layout';
import type { Change, Service, Tile, View } from './types';

const props = defineProps<{
  services: Service[];
  layout: Tile[];
  view: View;
  editing: boolean;
  busy: boolean;
  filtered: boolean;
}>();
const emit = defineEmits<{
  edit: [service: Service];
  size: [tile: Tile];
  arrange: [edit: Change];
}>();

const grid = ref<HTMLElement>();
const entries = computed(() => orderedTiles(props.layout, props.services));
const pinned = computed(() => new Set(props.layout.map((slot) => slot.i)));
const others = computed(() => props.view === 'list' ? props.services
  : props.services.filter((service) => !pinned.value.has(service.id)));
const flow = computed(() => props.filtered || needsFlow(props.layout));
const resizing = shallowRef<Tile>();
const preview = computed(() => {
  const tile = resizing.value;
  if (!tile) return;
  const original = props.layout.find((item) => item.i === tile.i);
  if (!original) return;
  return placement(props.layout, original, tile);
});

function displayedTile(tile: Tile) {
  if (resizing.value?.i === tile.i) return resizing.value;
  const row = preview.value?.rows[tile.i];
  return row === undefined ? tile : { ...tile, y: row };
}

function resize(next: Tile) {
  resizing.value = next;
  if (preview.value) emit('arrange', preview.value);
}

watch(() => props.busy, (busy) => {
  if (!busy) resizing.value = undefined;
});
watch(() => [props.view, props.editing, props.filtered], () => { resizing.value = undefined; });

const drag = shallowRef<{
  tile: Tile; id: number; left: number; top: number;
  width: number; height: number; pointer: HTMLElement;
}>();
const destination = shallowRef<{ slot: Tile; change: Change }>();
const swapID = computed(() => {
  const change = destination.value?.change;
  return change?.action === 'swap' ? change.target : undefined;
});

function start(event: PointerEvent, tile: Tile) {
  const board = grid.value;
  if (!board || props.busy || resizing.value || drag.value || !event.isPrimary || event.button !== 0) return;
  const pointer = event.currentTarget as HTMLElement;
  const card = pointer.closest('article')!;
  const rect = card.getBoundingClientRect();
  const css = getComputedStyle(board);
  const gap = parseFloat(css.columnGap);
  const height = (parseFloat(css.gridAutoRows) + parseFloat(css.rowGap)) * subdivisions;
  if (!flow.value && !Number.isFinite(height)) return;
  event.preventDefault();
  pointer.setPointerCapture(event.pointerId);
  drag.value = {
    tile, pointer, id: event.pointerId, left: event.clientX - rect.left, top: event.clientY - rect.top,
    width: (board.getBoundingClientRect().width + gap) / gridColumns, height,
  };
}

function move(event: PointerEvent) {
  const board = grid.value;
  const from = drag.value;
  if (!board || !from || from.id !== event.pointerId) return;
  const rect = board.getBoundingClientRect();
  const left = event.clientX - rect.left;
  const top = event.clientY - rect.top;
  destination.value = undefined;
  if (left < 0 || top < 0 || left >= rect.width || top >= rect.height) return;
  if (flow.value) {
    const pointed = document.elementFromPoint(event.clientX, event.clientY);
    const id = pointed?.closest<HTMLElement>('article')?.dataset.id;
    const slot = props.layout.find((item) => item.i === id);
    if (slot && slot.i !== from.tile.i) {
      destination.value = { slot, change: { action: 'swap', id: from.tile.i, target: slot.i } };
    }
    return;
  }
  const x = left / from.width;
  const y = top / from.height;
  const target = props.layout.find((slot) => slot.i !== from.tile.i &&
    x >= slot.x && x < slot.x + slot.w && y >= slot.y && y < slot.y + slot.h);
  if (target) {
    destination.value = { slot: target, change: { action: 'swap', id: from.tile.i, target: target.i } };
    return;
  }
  const column = Math.max(0, Math.min(gridColumns - from.tile.w, snap((left - from.left) / from.width)));
  const row = Math.max(0, snap((top - from.top) / from.height));
  if (column === from.tile.x && row === from.tile.y) return;
  destination.value = {
    slot: { ...from.tile, x: column, y: row },
    change: { action: 'move', id: from.tile.i, x: column, y: row },
  };
}

function finish(event: PointerEvent, save: boolean) {
  const from = drag.value;
  if (from?.id !== event.pointerId) return;
  if (save) move(event);
  const change = destination.value?.change;
  drag.value = undefined;
  destination.value = undefined;
  if (from.pointer.hasPointerCapture(event.pointerId)) from.pointer.releasePointerCapture(event.pointerId);
  if (save && change) emit('arrange', change);
}
</script>

<template>
  <div v-if="view === 'grid' && entries.length" ref="grid" class="board" :data-resize-grid="!flow ? true : undefined"
    :class="{ flow, editing, dragging: drag, sizing: resizing }" @pointermove="move" @pointerup="finish($event, true)"
    @pointercancel="finish($event, false)" @lostpointercapture="finish($event, false)">
    <ServiceCard v-for="({ tile, service }, index) in entries" :key="service.id"
      :service="service" :tile="displayedTile(tile)" :editing="editing" :pinned="true" :busy="busy"
      :first="index === 0" :last="index === entries.length - 1" :filtered="filtered"
      :class="{ moving: drag?.tile.i === tile.i, resizing: resizing?.i === tile.i, swapping: flow && swapID === tile.i }"
      @preview="resizing = $event" @resize="resize"
      @edit="emit('edit', service)" @arrange="emit('arrange', $event)" @size="emit('size', tile)" @drag="start" />
    <output v-if="resizing" class="size-label">{{ resizing.w * subdivisions }} × {{ resizing.h * subdivisions }}</output>
    <div v-if="destination && !flow" class="drop-target" aria-hidden="true"
      :style="gridArea(destination.slot)">
      {{ destination.change.action === 'swap' ? 'Swap' : 'Move here' }}
    </div>
  </div>
  <section v-if="others.length" class="catalog" aria-label="Service list">
    <h2 v-if="view === 'grid'">{{ entries.length ? 'Other services' : 'Unpinned services' }}</h2>
    <div class="list">
      <ServiceCard v-for="service in others" :key="service.id" :service="service"
        :pinned="pinned.has(service.id)" :busy="busy" :editing="editing" :filtered="filtered"
        @edit="emit('edit', service)" @arrange="emit('arrange', $event)" />
    </div>
  </section>
</template>
