<script setup lang="ts">
import { useGridGesture } from './gridGesture';
import { resizeTile } from './layout';
import type { Tile } from './types';

defineProps<{ tile: Tile; name: string; busy: boolean; miniature?: boolean }>();
const emit = defineEmits<{
  preview: [tile?: Tile];
  commit: [tile: Tile];
  open: [];
}>();
const gesture = useGridGesture(resizeTile, (next) => emit('preview', next), (next) => emit('commit', next));

function activate(event: MouseEvent) {
  if (!gesture.wasDragged() || event.detail === 0) emit('open');
}
</script>

<template>
  <component :is="miniature ? 'span' : 'button'" :type="miniature ? undefined : 'button'"
    :aria-hidden="miniature" class="resize-handle" :class="{ miniature }" :disabled="busy"
    :aria-label="'Position and size ' + name" :title="miniature ? 'Drag to resize' : 'Drag to resize or select for more options'"
    @touchstart="miniature && $event.preventDefault()"
    @pointerdown.stop="!busy && gesture.begin($event, tile)" @pointermove.stop="gesture.move" @pointerup.stop="gesture.finish"
    @pointercancel="gesture.cancel" @lostpointercapture="gesture.cancel" @click.stop="activate">
    <span aria-hidden="true"></span>
  </component>
</template>

<style scoped>
.resize-handle {
  position: absolute;
  inset: auto 0 0 auto;
  display: grid;
  place-items: center;
  width: 40px;
  min-height: 40px;
  padding: 0;
  color: var(--fg, var(--muted));
  user-select: none;
  touch-action: none;
  cursor: nwse-resize;
}
.resize-handle span {
  width: 16px;
  height: 16px;
  background: repeating-linear-gradient(135deg, currentColor 0 2px, transparent 2px 5px);
  clip-path: polygon(100% 0,100% 100%,0 100%);
}
.resize-handle:enabled:hover, .resize-handle:focus-visible, .resize-handle:active {
  color: var(--primary);
  background: var(--tint);
}
.resize-handle.miniature {
  right: -14px;
  bottom: -14px;
  min-height: 36px;
  width: 36px;
  border-radius: 50%;
  border: 2px solid var(--paper);
  background: var(--primary);
  color: var(--on-primary);
  box-shadow: var(--shadow);
}
.miniature span { width: 12px; height: 12px; transform: translate(-1px, -1px); }
@media (max-width: 899px) {
  .resize-handle:not(.miniature) { height: 50px; width: 44px; touch-action: manipulation; cursor: pointer; }
}
</style>
