<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, shallowRef, watchEffect } from 'vue';
import { Check, Grid2X2, LayoutGrid, List, LoaderCircle, LogOut, Palette, Plus, Radar, Search, X } from '@lucide/vue';
import { ApiError, DashboardApi } from './api';
import { filtered, orderedTiles } from './layout';
import type { Access, Background, Change, Dashboard, Service, ServiceInput, Theme, Tile, View } from './types';
import Appearance from './Appearance.vue';
import Backdrop from './Backdrop.vue';
import DashboardNav from './DashboardNav.vue';
import Modal from './Modal.vue';
import ServiceBoard from './ServiceBoard.vue';
import ServiceEditor from './ServiceEditor.vue';
import TileEditor from './TileEditor.vue';

type Destination = 'edit' | 'customize' | 'layout';
type Page = 'dashboard' | Destination;
type Panel =
  | { kind: 'login'; destination: Destination }
  | { kind: 'service'; service?: Service };

const api = new DashboardApi();
const config = shallowRef<Dashboard>();
const access = ref<Access>();
const view = ref<View>('grid');
const page = ref<Page>('dashboard');
const initialTile = ref<string>();
const conflict = ref(false);
const editing = computed(() => page.value === 'edit');
const searching = ref(false);
const heading = ref<HTMLElement>();
const query = ref('');
const searchBox = ref<HTMLInputElement>();
const panel = shallowRef<Panel>();
const password = ref('');
const busy = ref(false);
const scanning = ref(false);
const loading = ref(true);
const error = ref('');
const notice = ref('');
const modalError = ref('');
const hasFilter = computed(() => Boolean(query.value.trim()));
const visible = computed(() => {
  const services = filtered(config.value?.services ?? [], query.value, editing.value);
  if (editing.value || hasFilter.value || view.value === 'list') return services;
  const pinned = new Set(config.value?.layout.grid.map((tile) => tile.i));
  return services.filter((service) => pinned.has(service.id));
});
const serviceIsPinned = computed(() => {
  const editor = panel.value;
  if (editor?.kind !== 'service' || !editor.service) return true;
  return !!config.value?.layout.grid.some((tile) => tile.i === editor.service?.id);
});
const previewServices = computed(() => {
  if (!config.value) return [];
  const enabled = config.value.services.filter((service) => service.enabled);
  const ordered = orderedTiles(config.value.layout.grid, enabled);
  return view.value === 'grid' && ordered.length ? ordered.map(({ service }) => service) : enabled;
});
const hasServices = computed(() => config.value?.services.some((service) => service.enabled));
const invalid = computed(() => access.value?.mode === 'invalid');
const systemDark = matchMedia('(prefers-color-scheme: dark)');
const dark = ref(systemDark.matches);
const detectTheme = () => { dark.value = systemDark.matches; };
const custom = computed(() => {
  const bg = config.value?.background;
  return bg && (bg.image.enabled || bg.color.enabled || bg.overlay.enabled || bg.effect.enabled);
});
let hideNotice: number | undefined;

watchEffect(() => {
  const theme = config.value?.ui.theme;
  document.documentElement.dataset.theme = theme === 'system' || !theme ? (dark.value ? 'dark' : 'light') : theme;
});

function announce(message: string) {
  clearTimeout(hideNotice);
  notice.value = message;
  hideNotice = window.setTimeout(() => { notice.value = ''; }, 4400);
}

function close() {
  panel.value = undefined;
  modalError.value = '';
  password.value = '';
}

async function load() {
  loading.value = true;
  error.value = '';
  try {
    const data = await api.load();
    config.value = data.config;
    view.value = data.config.view.mode;
    access.value = data.access;
    syncPage();
  } catch (failure) {
    error.value = (failure as Error).message;
  } finally {
    loading.value = false;
  }
}

async function run(change: () => Promise<void>) {
  if (busy.value) return;
  busy.value = true;
  modalError.value = error.value = notice.value = '';
  try {
    await change();
  } catch (failure) {
    const message = (failure as Error).message;
    if (failure instanceof ApiError && failure.status === 412) {
      if (page.value === 'layout') {
        conflict.value = true;
        modalError.value = 'The dashboard changed on another device. Reload to discard this draft and review the new layout.';
        return;
      }
      close();
      if (page.value === 'customize') resetPage();
      await load();
      if (!error.value) error.value = message;
    } else if (failure instanceof ApiError && failure.status === 401 && panel.value?.kind !== 'login') {
      close();
      if (access.value) access.value.authed = false;
      resetPage();
      error.value = 'Your session expired. Unlock editing to continue.';
    } else if (panel.value || page.value === 'customize' || page.value === 'layout') {
      modalError.value = message;
    } else {
      error.value = message;
    }
  } finally {
    busy.value = false;
  }
}

function setPage(next: Page) {
  const changed = page.value !== next;
  close();
  notice.value = error.value = query.value = '';
  searching.value = false;
  page.value = next;
  initialTile.value = next === 'layout' ? history.state?.tile : undefined;
  conflict.value = false;
  document.title = {
    dashboard: 'LocalDepo',
    edit: 'Edit dashboard · LocalDepo',
    customize: 'Customize · LocalDepo',
    layout: 'Arrange tiles · LocalDepo',
  }[next];
  if (changed) {
    window.scrollTo(0, 0);
    nextTick(() => {
      const focus = next === 'dashboard' ? document.querySelector<HTMLButtonElement>('.edge-tab') : heading.value;
      focus?.focus({ preventScroll: true });
    });
  }
}

function resetPage() {
  history.replaceState(null, '', location.pathname + location.search);
  setPage('dashboard');
}

function syncPage() {
  if (!access.value) return;
  const hash = location.hash.slice(1);
  if (hash !== 'edit' && hash !== 'customize' && hash !== 'layout') {
    setPage('dashboard');
  } else if (access.value.authed) {
    setPage(hash);
  } else {
    resetPage();
    if (!invalid.value) panel.value = { kind: 'login', destination: hash };
  }
}

function open(destination: Destination, tile?: string) {
  if (invalid.value || busy.value) return;
  if (!access.value?.authed) {
    panel.value = { kind: 'login', destination };
    return;
  }
  history.pushState({ from: page.value, tile }, '', '#' + destination);
  setPage(destination);
}

function goBack() {
  if (history.state?.from === 'dashboard' || history.state?.from === 'edit') {
    history.back();
  } else {
    resetPage();
  }
}

async function unlock() {
  if (panel.value?.kind !== 'login') return;
  const destination = panel.value.destination;
  await run(async () => {
    access.value = await api.login(password.value);
    close();
  });
  if (access.value?.authed) open(destination);
}

function logout() {
  run(async () => {
    await api.logout();
    access.value = { mode: 'password', authed: false };
    resetPage();
    announce('Signed out.');
  });
}

function chooseView(mode: View) {
  if (mode === view.value && (!editing.value || config.value?.view.mode === mode)) return;
  if (!editing.value) {
    view.value = mode;
    return;
  }
  run(async () => {
    config.value = await api.saveView(mode);
    view.value = mode;
  });
}

function scan() {
  run(async () => {
    scanning.value = true;
    try {
      const result = await api.scan();
      config.value = result.config;
      query.value = '';
      const summary = result.found ? `Found ${result.found} · Added ${result.added}` : 'No supported services found.';
      announce(summary + (result.partial ? ' Scan limit reached.' : ''));
    } finally {
      scanning.value = false;
    }
  });
}

function saveService(input: ServiceInput, icon?: File) {
  if (panel.value?.kind !== 'service') return;
  const id = panel.value.service?.id;
  run(async () => {
    if (icon) input.icon = await api.upload(icon);
    config.value = await api.saveService(id, input);
    query.value = '';
    close();
    announce(id ? 'Service updated.' : 'Service added.');
  });
}

function remove(service: Service) {
  run(async () => {
    config.value = await api.deleteService(service.id);
    close();
    announce('Service deleted.');
  });
}

function arrange(change: Change) {
  const focus = document.activeElement instanceof HTMLButtonElement ? document.activeElement : undefined;
  run(async () => {
    config.value = await api.arrange(change);
    close();
    announce('Layout saved.');
    await nextTick();
    if (focus && !focus.closest('dialog')) {
      const row = document.querySelector<HTMLElement>(`article[data-id="${CSS.escape(change.id)}"]`);
      const replacement = row?.querySelector<HTMLButtonElement>('button[aria-label="' + CSS.escape(focus.ariaLabel || '') + '"]');
      const target = replacement && !replacement.disabled ? replacement : row?.querySelector<HTMLButtonElement>('button:not(:disabled)');
      target?.focus({ preventScroll: true });
    }
  });
}

function saveGrid(grid: Tile[]) {
  run(async () => {
    config.value = await api.saveGrid(grid);
    if (page.value === 'layout') goBack();
  });
}

function saveAppearance(background: Background, theme: Theme, image?: File) {
  run(async () => {
    if (image) background.image.path = await api.upload(image);
    config.value = await api.appearance(background, theme);
    if (page.value === 'customize') goBack();
  });
}

function showSearch() {
  searching.value = !editing.value;
  nextTick(() => searchBox.value?.focus());
}

function hideSearch() {
  searching.value = false;
  query.value = '';
  document.querySelector<HTMLButtonElement>('.edge-tab')?.focus({ preventScroll: true });
}

function shortcut(event: KeyboardEvent) {
  if (panel.value || page.value === 'customize' || page.value === 'layout' || event.defaultPrevented || event.ctrlKey || event.altKey || event.metaKey) return;
  if (event.key === 'Escape' && searching.value) {
    event.preventDefault();
    hideSearch();
  } else if (event.key === '/' && event.target !== searchBox.value) {
    event.preventDefault();
    showSearch();
  }
}

onMounted(() => {
  systemDark.addEventListener('change', detectTheme);
  window.addEventListener('keydown', shortcut);
  window.addEventListener('hashchange', syncPage);
  load();
});
onUnmounted(() => {
  systemDark.removeEventListener('change', detectTheme);
  window.removeEventListener('keydown', shortcut);
  window.removeEventListener('hashchange', syncPage);
  clearTimeout(hideNotice);
});
</script>

<template>
  <Backdrop v-if="config && (editing || page === 'dashboard')" :settings="config.background" />
  <DashboardNav v-if="page === 'dashboard' && access" :view="view" :access="access" :busy="busy"
    :has-tiles="!!config?.layout.grid.length" @search="showSearch" @view="chooseView" @edit="open('edit')"
    @layout="open('layout')" @customize="open('customize')" @logout="logout" />

  <TileEditor v-if="page === 'layout' && config" :layout="config.layout.grid" :services="config.services"
    :initial-id="initialTile" :busy="busy" :error="modalError" :conflict="conflict" @save="saveGrid" @close="goBack" />
  <Appearance v-else-if="page === 'customize' && config" :settings="config.background"
    :services="previewServices" :system-dark="dark" :theme="config.ui.theme" :busy="busy"
    :error="modalError" @save="saveAppearance" @close="goBack" />
  <template v-else>
    <header v-if="editing" class="topbar">
      <div class="wrap top-inner">
        <a class="brand" href="/"><img src="/mark.svg" alt="">LocalDepo</a>
        <div class="header-actions">
          <button class="top-tool" title="Customize" aria-label="Customize" :disabled="busy" @click="open('customize')">
            <Palette /><span>Customize</span>
          </button>
          <button v-if="access?.mode === 'password' && access.authed" class="top-tool" title="Sign out"
            aria-label="Sign out" :disabled="busy" @click="logout"><LogOut /></button>
          <button class="edit-button" :disabled="busy" @click="goBack"><Check />Done</button>
        </div>
      </div>
    </header>

    <main class="wrap" :class="{ custom, home: !editing }" :aria-busy="loading" :aria-label="editing ? 'Edit dashboard' : 'Dashboard'">
      <div v-if="config && (editing || searching)" class="command-row">
        <div v-if="editing" class="title">
          <h1 ref="heading" tabindex="-1">Edit dashboard</h1>
          <span v-if="visible.length" class="count">{{ visible.length }}</span>
        </div>
        <div class="navigation">
          <label class="search">
            <Search />
            <input v-model="query" ref="searchBox" id="search" type="search" placeholder="Search services"
              aria-label="Search services" maxlength="256">
            <kbd v-if="!query">/</kbd>
          </label>
          <button v-if="!editing" class="square secondary" aria-label="Close search" @click="hideSearch"><X /></button>
          <div v-else role="group" class="views" aria-label="Service view">
            <button class="square" title="Grid view" aria-label="Grid view" :aria-pressed="view === 'grid'"
              :disabled="busy" @click="chooseView('grid')"><LayoutGrid /></button>
            <button class="square" title="List view" aria-label="List view" :aria-pressed="view === 'list'"
              :disabled="busy" @click="chooseView('list')"><List /></button>
          </div>
        </div>
      </div>
      <div v-if="error || invalid" role="alert" class="alert">
        <span>{{ invalid ? 'Editing is locked. Check the server’s admin password and signing secret.' : error }}</span>
        <button v-if="!invalid" class="secondary" @click="load" :disabled="busy || loading">Reload</button>
      </div>
      <div v-if="loading && !config" role="status" class="empty"><LoaderCircle class="spin" />Loading services…</div>
      <template v-if="config">
        <div v-if="editing" class="toolbar">
          <button class="primary" :disabled="busy" @click="panel = { kind: 'service' }"><Plus />Add service</button>
          <button class="secondary" :disabled="busy" @click="scan">
            <LoaderCircle v-if="scanning" class="spin" /><Radar v-else />{{ scanning ? 'Scanning…' : 'Scan network' }}
          </button>
          <button v-if="config.layout.grid.length" class="secondary" :disabled="busy" @click="open('layout')">
            <Grid2X2 />Arrange tiles
          </button>
        </div>

        <div v-if="!visible.length" class="empty" :class="{ welcome: !hasFilter }">
          <template v-if="hasFilter">
            <Search class="empty-icon" />
            <h2>No matching services</h2>
            <button class="secondary" @click="query = ''; searchBox?.focus()">Clear search</button>
          </template>
          <template v-else>
            <img class="network-art" src="/network.svg" alt="">
            <template v-if="!editing && hasServices">
              <h2>No pinned services</h2>
              <button class="secondary" @click="chooseView('list')"><List />Show all services</button>
            </template>
            <template v-else-if="editing">
              <h2>Add your first service</h2>
              <p>Discover services on your network or add a link manually.</p>
            </template>
            <template v-else>
              <h2>{{ config.services.length || invalid ? 'No visible services' : 'No services yet' }}</h2>
              <p v-if="!invalid">Open the tab on the left and choose Edit dashboard.</p>
            </template>
          </template>
        </div>
        <ServiceBoard v-else :services="visible" :layout="config.layout.grid" :view="view" :editing="editing" :busy="busy"
          :filtered="hasFilter" @arrange="arrange" @edit="panel = { kind: 'service', service: $event }"
          @size="(tile) => open('layout', tile.i)" />
      </template>
      <div class="notice" role="status" aria-live="polite">
        <div v-if="notice"><Check />{{ notice }}<button class="square quiet" aria-label="Dismiss" @click="notice = ''"><X /></button></div>
      </div>
    </main>
  </template>

  <Modal v-if="panel?.kind === 'login'" title="Unlock editing" :busy="busy" :error="modalError" @close="close" @save="unlock">
    <label>Admin password<input v-model="password" type="password" autocomplete="current-password" name="password" autofocus required></label>
    <template #save>Unlock</template>
  </Modal>
  <ServiceEditor v-else-if="panel?.kind === 'service'" :service="panel.service" :busy="busy" :error="modalError"
    :pinned="serviceIsPinned"
    @save="saveService" @close="close" @remove="remove" />
</template>
