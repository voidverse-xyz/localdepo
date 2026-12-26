<script setup lang="ts">
import { ref } from 'vue';
import { Trash2 } from '@lucide/vue';
import Modal from './Modal.vue';
import { useFilePreview } from './filePreview';
import ServiceIcon from './ServiceIcon.vue';
import type { Service, ServiceInput } from './types';

const props = defineProps<{ service?: Service; pinned: boolean; busy: boolean; error: string }>();
const emit = defineEmits<{
  close: [];
  remove: [service: Service];
  save: [data: ServiceInput, icon?: File];
}>();
const original = props.service;
const draft = ref<ServiceInput>({
  name: original?.name ?? '', url: original?.url ?? '', icon: original?.icon ?? '',
  bg: original?.bg ?? '', fg: original?.fg ?? '', bgOpacity: original?.bgOpacity ?? 100,
  enabled: original?.enabled ?? true, pinned: props.pinned,
});
const file = ref<File>();
const preview = useFilePreview(file);
const removing = ref(false);
function save() {
  if (removing.value && original) emit('remove', original);
  else emit('save', { ...draft.value }, file.value);
}
</script>

<template>
  <Modal :title="removing ? 'Delete service?' : original ? 'Edit service' : 'Add service'" :busy="busy" :error="error"
    @close="removing ? removing = false : emit('close')" @save="save">
    <p v-if="removing" class="detail">
      Delete <strong>{{ original?.name }}</strong> from the dashboard?
      <template v-if="original?.source === 'discovered'">Future scans will skip it.</template>
    </p>
    <template v-else>
      <div class="identity">
        <ServiceIcon :name="draft.name" :icon="draft.icon" :preview="preview" />
        <label>Name<input v-model.trim="draft.name" name="name" maxlength="120" required placeholder="Media server" autofocus></label>
      </div>
      <label>Service address<input v-model.trim="draft.url" name="url" required maxlength="2048"
        inputmode="url" autocapitalize="none" spellcheck="false" placeholder="http://server.local:8096"></label>
      <label class="switch-row"><input v-model="draft.pinned" type="checkbox" name="pinned">Pin to grid</label>
      <label class="switch-row"><input v-model="draft.enabled" type="checkbox" name="enabled">Show outside edit mode</label>
      <details>
        <summary>Icon &amp; colors</summary>
        <div class="details-body">
          <label>Icon URL<input v-model.trim="draft.icon" name="icon" placeholder="https://…" maxlength="2048" :disabled="!!file"></label>
          <label>Upload icon<input type="file" name="iconFile" accept="image/png,image/jpeg,image/webp,image/gif,image/avif"
            @change="file = ($event.target as HTMLInputElement).files?.[0]"></label>
          <div class="pair">
            <label>Tile color<input type="color" :value="draft.bg || '#ffffff'" @input="draft.bg = ($event.target as HTMLInputElement).value"></label>
            <label>Text color<input type="color" :value="draft.fg || '#192f38'" @input="draft.fg = ($event.target as HTMLInputElement).value"></label>
          </div>
          <label>Tile opacity · {{ draft.bgOpacity }}%<input v-model.number="draft.bgOpacity" type="range" min="0" max="100"></label>
          <button type="button" class="secondary" @click="draft.bg = ''; draft.fg = ''; draft.bgOpacity = 100">Use theme colors</button>
        </div>
      </details>
    </template>
    <template #left>
      <button v-if="original && !removing" class="square danger" type="button" aria-label="Delete service" title="Delete service"
        :disabled="busy" @click="removing = true"><Trash2 /></button>
    </template>
    <template #save>{{ removing ? 'Delete' : original ? 'Save changes' : 'Add service' }}</template>
  </Modal>
</template>
