<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { Check, Grid2X2, GripVertical, LayoutGrid, List, LogOut, Palette, Pencil, Search, X } from '@lucide/vue';
import type { Access, View } from './types';

defineProps<{ access: Access; busy: boolean; view: View; hasTiles: boolean }>();
const emit = defineEmits<{
  search: [];
  view: [mode: View];
  edit: [];
  layout: [];
  customize: [];
  logout: [];
}>();

const root = ref<HTMLElement>();
const trigger = ref<HTMLButtonElement>();
const state = ref<'closed' | 'hover' | 'open'>('closed');
const expanded = computed(() => state.value !== 'closed');

function toggle() {
  state.value = state.value === 'open' ? 'closed' : 'open';
}

function reveal(event: PointerEvent) {
  if (event.pointerType === 'mouse' && !expanded.value) state.value = 'hover';
}

function leave() {
  if (state.value === 'hover' && !root.value?.querySelector(':focus-visible')) dismiss();
}

function dismiss(restoreFocus = false) {
  state.value = 'closed';
  if (restoreFocus) trigger.value?.focus({ preventScroll: true });
}

function outside(event: Event) {
  if (expanded.value && !root.value?.contains(event.target as Node)) dismiss();
}

function escape(event: KeyboardEvent) {
  if (expanded.value && event.key === 'Escape') {
    event.preventDefault();
    dismiss(true);
  }
}

onMounted(() => {
  document.addEventListener('pointerdown', outside);
  document.addEventListener('focusin', outside);
  document.addEventListener('keydown', escape);
});
onUnmounted(() => {
  document.removeEventListener('pointerdown', outside);
  document.removeEventListener('focusin', outside);
  document.removeEventListener('keydown', escape);
});
</script>

<template>
  <div v-if="state === 'open'" class="edge-dismiss" aria-hidden="true" @pointerdown.stop @click="dismiss(true)"></div>
  <nav ref="root" aria-label="Dashboard navigation" class="edge-nav" @pointerleave="leave">
    <button ref="trigger" type="button" class="edge-tab" aria-label="Dashboard controls"
      aria-controls="dashboard-menu" :aria-expanded="expanded" @pointerenter="reveal" @click="toggle">
      <span><GripVertical /></span>
    </button>
    <div v-show="expanded" id="dashboard-menu" class="edge-panel">
      <div class="edge-heading">
        <img src="/mark.svg" alt="">LocalDepo
        <button class="square quiet" aria-label="Close controls" @click="dismiss(true)"><X /></button>
      </div>
      <button aria-label="Search services" @click="dismiss(true); emit('search')"><Search />Search services<kbd>/</kbd></button>
      <button :aria-pressed="view === 'grid'" @click="dismiss(true); emit('view', 'grid')">
        <LayoutGrid />Grid view<Check v-if="view === 'grid'" class="selected" />
      </button>
      <button :aria-pressed="view === 'list'" @click="dismiss(true); emit('view', 'list')">
        <List />List view<Check v-if="view === 'list'" class="selected" />
      </button>
      <template v-if="access.mode !== 'invalid'">
        <hr>
        <button :disabled="busy" @click="dismiss(true); emit('edit')"><Pencil />Edit dashboard</button>
        <button v-if="hasTiles" :disabled="busy" @click="dismiss(true); emit('layout')"><Grid2X2 />Arrange tiles</button>
        <button :disabled="busy" @click="dismiss(true); emit('customize')"><Palette />Customize</button>
        <button v-if="access.mode === 'password' && access.authed" :disabled="busy"
          @click="dismiss(true); emit('logout')"><LogOut />Sign out</button>
      </template>
    </div>
  </nav>
</template>

<style scoped>
.edge-dismiss {
  position: fixed;
  inset: 0;
  z-index: 4;
}
.edge-nav {
  position: fixed;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  z-index: 5;
  display: flex;
  align-items: center;
}
.edge-tab {
  width: 32px;
  height: 76px;
  padding: 0;
  justify-content: flex-start;
  border: 0;
  border-radius: 0 14px 14px 0;
}
.edge-tab span {
  display: grid;
  place-items: center;
  width: 23px;
  height: 64px;
  background: var(--paper);
  color: var(--dim);
  border: 1px solid var(--line);
  border-left: 0;
  border-radius: 0 12px 12px 0;
  box-shadow: 0 3px 12px #102c3812;
  transition: width 140ms, color 140ms;
}
.edge-tab[aria-expanded=true] span, .edge-tab:focus-visible span {
  width: 28px;
  color: var(--primary);
}
.edge-panel {
  width: min(228px, 100vw - 60px);
  max-height: calc(100dvh - 24px);
  overflow-y: auto;
  background: var(--paper);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 7px;
  box-shadow: 0 12px 48px #102c3829, 0 3px 8px #102c3812;
}
.edge-heading, .edge-panel > button {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 12px;
  justify-content: flex-start;
}
.edge-heading {
  font-size: 1.08rem;
  font-weight: 720;
  letter-spacing: -0.04em;
  gap: 8px;
  padding-right: 0;
  margin-bottom: 5px;
}
.edge-heading img { width: 24px; }
.edge-heading button, .selected, kbd { margin-left: auto; }
.edge-panel > button { width: 100%; font-weight: 540; }
.edge-panel > button[aria-pressed=true] { color: var(--primary); background: var(--tint); }
.edge-panel > button:enabled:hover { background: var(--base); }
hr { margin: 7px 6px; border: 0; border-top: 1px solid var(--rule); }
@media (pointer: coarse) {
  .edge-tab { width: 44px; }
  .edge-tab span { width: 22px; }
}
</style>
