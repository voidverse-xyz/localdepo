<script setup lang="ts">
import { computed } from 'vue';
import { ArrowDown, ArrowUp, ArrowUpRight, GripVertical, Pencil, Pin, PinOff } from '@lucide/vue';
import ServiceIcon from './ServiceIcon.vue';
import ResizeHandle from './ResizeHandle.vue';
import { serviceURL, subdivisions } from './layout';
import type { Change, Service, Tile } from './types';

const props = defineProps<{
  service: Service;
  tile?: Tile;
  editing: boolean;
  busy: boolean;
  pinned: boolean;
  first?: boolean;
  last?: boolean;
  filtered: boolean;
}>();
const emit = defineEmits<{
  edit: [service: Service];
  size: [tile: Tile];
  arrange: [edit: Change];
  drag: [event: PointerEvent, tile: Tile];
  preview: [tile?: Tile];
  resize: [tile: Tile];
}>();
const url = computed(() => serviceURL(props.service.url));
const style = computed(() => {
  const { bg, fg, bgOpacity } = props.service;
  const hex = /^#[0-9a-f]{6}$/i;
  return {
    '--bg': bg && hex.test(bg) ? bg : undefined,
    '--fg': fg && hex.test(fg) ? fg : undefined,
    '--opacity': (bgOpacity ?? 100) / 100,
    '--x': (props.tile?.x ?? 0) * subdivisions + 1, '--y': (props.tile?.y ?? 0) * subdivisions + 1,
    '--w': (props.tile?.w ?? 1) * subdivisions, '--h': (props.tile?.h ?? 1) * subdivisions,
  };
});

function reorder(action: 'earlier' | 'later') {
  emit('arrange', { action, id: props.service.id });
}
</script>

<template>
  <article class="service" :style="style" :class="{ hidden: !service.enabled, short: tile && tile.h < 1.5 }"
    :data-id="service.id" :aria-label="service.name">
    <component :is="editing ? 'button' : url && service.enabled ? 'a' : 'div'"
      class="destination" :title="editing ? 'Edit service' : url?.host || service.name"
      v-bind="editing ? { type: 'button', disabled: busy, 'aria-haspopup': 'dialog' }
        : { href: url?.href, target: '_blank', rel: 'noopener noreferrer' }"
      @click="editing && emit('edit', service)">
      <ServiceIcon :name="service.name" :icon="service.icon" />
      <span class="service-info">
        <strong>{{ service.name }}</strong>
        <small v-if="editing || !tile">{{ service.enabled ? url?.host || 'Check service address' : 'Hidden' }}</small>
      </span>
      <ArrowUpRight v-if="!tile && !editing && service.enabled" class="out" />
    </component>
    <div v-if="editing" class="card-tools">
      <span v-if="tile && !filtered" class="grip" title="Drag to move or swap tiles" aria-hidden="true"
        @pointerdown="emit('drag', $event, tile)"><GripVertical /></span>
      <template v-if="tile">
        <button class="square quiet" :disabled="busy || first || filtered" :aria-label="'Move ' + service.name + ' earlier'"
          title="Move earlier" @click="reorder('earlier')"><ArrowUp /></button>
        <button class="square quiet" :disabled="busy || last || filtered" :aria-label="'Move ' + service.name + ' later'"
          title="Move later" @click="reorder('later')"><ArrowDown /></button>
      </template>
      <button class="square quiet pin" :disabled="busy" :aria-label="(pinned ? 'Unpin ' : 'Pin ') + service.name"
        :title="pinned ? 'Unpin from grid' : 'Pin to grid'"
        @click="emit('arrange', { action: pinned ? 'unpin' : 'pin', id: service.id })">
        <PinOff v-if="pinned" /><Pin v-else />
      </button>
      <button class="square quiet" :disabled="busy" :aria-label="'Edit ' + service.name" title="Edit service"
        @click="emit('edit', service)"><Pencil /></button>
    </div>
    <ResizeHandle v-if="editing && tile" :tile="tile" :name="service.name" :busy="busy"
      @open="emit('size', tile)" @preview="emit('preview', $event)" @commit="emit('resize', $event)" />
  </article>
</template>
