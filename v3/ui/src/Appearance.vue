<script setup lang="ts">
import { computed, onMounted, ref, toRaw } from 'vue';
import { Check } from '@lucide/vue';
import Backdrop from './Backdrop.vue';
import ServiceIcon from './ServiceIcon.vue';
import { useFilePreview } from './filePreview';
import type { Background, Service, Theme } from './types';

const props = defineProps<{
  settings: Background;
  services: Service[];
  theme: Theme;
  systemDark: boolean;
  busy: boolean;
  error: string;
}>();
const emit = defineEmits<{ close: []; save: [settings: Background, theme: Theme, file?: File] }>();
const bg = ref(structuredClone(toRaw(props.settings)));
const mode = ref(props.theme);
const previewTheme = computed(() => mode.value === 'system' ? (props.systemDark ? 'dark' : 'light') : mode.value);
const themeSelect = ref<HTMLSelectElement>();
onMounted(() => themeSelect.value?.focus({ preventScroll: true }));
const file = ref<File>();
const preview = useFilePreview(file);
const options = bg.value.effect.options;
options.density ??= 0.6;
options.speed ??= 1;
options.wind ??= 1.5;
options.trails ??= 1;
options.nebula ??= 0.85;
const palette = ['#f3f6fa', '#cfe7e4', '#eedbcb', '#cdd5ed', '#254450', '#0b1721'];

function chooseColor(value: string) {
  bg.value.color = { value, enabled: true };
}

function selectImage(event: Event) {
  file.value = (event.target as HTMLInputElement).files?.[0];
  if (file.value) bg.value.image.enabled = true;
}
</script>

<template>
  <form class="customize" @submit.prevent="!busy && emit('save', bg, mode, file)">
    <header class="topbar">
      <div class="wrap top-inner">
        <h1>Customize</h1>
        <div class="header-actions">
          <button class="top-tool" type="button" :disabled="busy" @click="emit('close')">Cancel</button>
          <button class="edit-button" type="submit" :disabled="busy"><Check />Save</button>
        </div>
      </div>
    </header>
    <main class="wrap setup">
      <div class="sample" :data-theme="previewTheme">
        <Backdrop :settings="bg" :preview-image="preview" preview />
        <div v-for="service in services.slice(0, 4)" :key="service.id" class="sample-tile"
          :style="{ backgroundColor: service.bg, color: service.fg }">
          <ServiceIcon :icon="service.icon" :name="service.name" />
          <strong>{{ service.name }}</strong>
        </div>
      </div>
      <fieldset class="fields" :disabled="busy">
        <p v-if="error" role="alert" class="form-error">{{ error }}</p>
        <label>Theme
          <select ref="themeSelect" v-model="mode" name="theme">
            <option value="system">Match device</option>
            <option value="light">Light</option>
            <option value="dark">Dark</option>
          </select>
        </label>
        <div class="section-heading">
          <h2>Background color</h2>
          <label class="switch-row"><input type="checkbox" v-model="bg.color.enabled">Enabled</label>
        </div>
        <div class="palette">
          <button v-for="shade in palette" :key="shade" type="button" :aria-label="'Set color ' + shade"
            :style="{ backgroundColor: shade }" :aria-pressed="bg.color.enabled && bg.color.value === shade"
            @click="chooseColor(shade)">
            <Check v-if="bg.color.enabled && bg.color.value === shade" :color="palette.indexOf(shade) >= 4 ? 'white' : '#0a4242'" />
          </button>
          <input type="color" aria-label="Custom color" :value="bg.color.value"
            @input="chooseColor(($event.target as HTMLInputElement).value)">
        </div>
        <details>
          <summary>Image</summary>
          <div class="details-body">
            <label>Upload background<input type="file" name="imageFile" accept="image/png,image/jpeg,image/webp,image/gif,image/avif" @change="selectImage"></label>
            <label class="switch-row" v-if="bg.image.path || file"><input type="checkbox" v-model="bg.image.enabled">Show image</label>
            <label>Fit<select v-model="bg.image.fit" name="fit">
              <option value="cover">Fill</option><option value="contain">Fit inside</option>
              <option value="center">Center</option><option value="tile">Tile</option>
            </select></label>
            <label>Blur · {{ bg.image.blur }} px<input type="range" min="0" max="40" v-model.number="bg.image.blur"></label>
          </div>
        </details>
        <details>
          <summary>Motion &amp; overlay</summary>
          <div class="details-body">
            <label>Effect<select name="effect" v-model="bg.effect.type" @change="bg.effect.enabled = ($event.target as HTMLSelectElement).value !== 'none'">
              <option value="none">None</option>
              <option value="starfield">Stars</option>
              <option value="rain">Rain</option>
              <option value="snow">Snow</option>
            </select></label>
            <template v-if="bg.effect.type !== 'none'">
              <label class="switch-row"><input type="checkbox" v-model="bg.effect.enabled">Show effect</label>
              <label>Density<input type="range" v-model.number="options.density" min="0" max="1" step="0.05"></label>
              <label>Speed<input type="range" v-model.number="options.speed" min="0" max="3" step="0.1"></label>
              <template v-if="bg.effect.type === 'starfield'">
                <label>Trail length<input type="range" v-model.number="options.trails" min="0" max="3" step="0.05"></label>
                <label>Nebula brightness<input type="range" v-model.number="options.nebula" min="0" max="1" step="0.05"></label>
              </template>
              <label v-if="bg.effect.type === 'rain' || bg.effect.type === 'snow'">Wind<input type="range" v-model.number="options.wind" min="0" max="3" step="0.1"></label>
            </template>
            <label class="switch-row"><input type="checkbox" v-model="bg.overlay.enabled">Readability overlay</label>
            <template v-if="bg.overlay.enabled">
              <label>Dim · {{ Math.round(bg.overlay.dim * 100) }}%<input type="range" min="0" max="1" step="0.01" v-model.number="bg.overlay.dim"></label>
              <label>Overlay blur<input type="range" min="0" max="40" v-model.number="bg.overlay.blur"></label>
            </template>
          </div>
        </details>
      </fieldset>
    </main>
  </form>
</template>

<style scoped>
.customize { min-height: 100svh; background: var(--base); }
.topbar { position: sticky; top: 0; z-index: 1; }
h1 { font-size: clamp(1.15rem, 3vw, 1.5rem); }
h2 { font-size: 1rem; }
.top-tool { width: auto; }
.setup {
  display: grid;
  gap: clamp(20px, 3vw, 40px);
  grid-template-columns: minmax(320px, 440px) 1fr;
  align-items: start;
  padding-top: 36px;
}
.fields, .sample {
  background: var(--paper);
  border-radius: 18px;
  border: 1px solid var(--line);
  box-shadow: var(--shadow);
  min-width: 0;
}
.fields { grid-area: 1 / 1; }
.sample {
  position: sticky;
  top: 104px;
  overflow: hidden;
  isolation: isolate;
  min-height: 360px;
  padding: 26px;
  display: grid;
  align-content: center;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  color: var(--ink);
}
.sample .preview { position: absolute; inset: 0; height: 100%; z-index: -1; border: none; }
.sample-tile {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 7px;
  padding: 18px 10px;
  border-radius: 12px;
  border: 1px solid var(--line);
  background: var(--paper);
}
.sample-tile strong { max-width: 100%; text-overflow: ellipsis; overflow: hidden; white-space: nowrap; }
@media (max-width: 800px) {
  .setup { display: flex; flex-direction: column; max-width: 520px; padding-top: 18px; }
  .fields, .sample { width: 100%; }
  .sample { position: relative; top: auto; min-height: 144px; padding: 15px; }
  .sample-tile { font-size: 0.9rem; }
  .sample-tile:nth-child(n+4) { display: none; }
}
</style>
