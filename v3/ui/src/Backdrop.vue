<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { animate } from './effects';
import type { Background } from './types';

const props = defineProps<{ settings: Background; preview?: boolean; previewImage?: string }>();
const surface = ref<HTMLCanvasElement>();
const color = computed(() => {
  const { color, effect } = props.settings;
  if (color.enabled) return color.value;
  if (effect.enabled && effect.type === 'starfield') return '#070e20';
  if (effect.enabled && effect.type === 'snow') return '#183248';
  return '';
});
const image = computed(() => {
  const { enabled, path, fit, blur } = props.settings.image;
  const source = props.previewImage || (/^\/uploads\/[\w.-]+$/.test(path) ? path : '');
  if (!enabled || !source) return {};
  return {
    backgroundImage: 'url("' + source + '")',
    backgroundSize: fit === 'cover' || fit === 'contain' ? fit : 'auto',
    backgroundRepeat: fit === 'tile' ? 'repeat' : 'no-repeat',
    filter: blur > 0 ? 'blur(' + blur + 'px)' : undefined,
  };
});
const scrim = computed(() => {
  const { enabled, dim, blur } = props.settings.overlay;
  if (!enabled) return {};
  return {
    backgroundColor: 'rgba(0, 0, 0, ' + dim + ')',
    backdropFilter: blur > 0 ? 'blur(' + blur + 'px)' : undefined,
  };
});

const activeEffect = computed(() => props.settings.effect.enabled ? props.settings.effect.type : 'none');

watch([surface, activeEffect], ([canvas, type], _, cleanup) => {
  if (!canvas || type === 'none') return;
  const animation = animate(canvas, type);
  if (!animation) return;
  const stopWatching = watch(() => props.settings.effect.options, animation.update, { immediate: true, deep: true });
  cleanup(() => {
    stopWatching();
    animation.stop();
  });
});
</script>

<template>
  <div class="backdrop" :class="{ preview }" :style="{ backgroundColor: color }" aria-hidden="true">
    <div :style="image" :class="{ frost: activeEffect === 'snow' }"></div>
    <canvas v-if="activeEffect !== 'none'" ref="surface" :class="activeEffect"></canvas>
    <div :style="scrim"></div>
  </div>
</template>

<style scoped>
.backdrop > canvas { transform: translateZ(0); }
.frost::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(#aac9eb1c, transparent 65%);
}
</style>
