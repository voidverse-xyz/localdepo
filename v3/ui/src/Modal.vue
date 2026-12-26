<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref } from 'vue';
import { X } from '@lucide/vue';

defineProps<{ title: string; busy: boolean; error?: string }>();
const emit = defineEmits<{ close: []; save: [] }>();
const dialog = ref<HTMLDialogElement>();

onMounted(() => dialog.value?.showModal());
onBeforeUnmount(() => dialog.value?.close());
</script>

<template>
  <dialog ref="dialog" aria-labelledby="modal-title" @cancel.prevent="!busy && emit('close')">
    <form @submit.prevent="!busy && emit('save')">
      <header class="modal-heading">
        <h2 id="modal-title">{{ title }}</h2>
        <button class="square quiet" type="button" aria-label="Close" :disabled="busy" @click="emit('close')"><X /></button>
      </header>
      <fieldset class="fields" :disabled="busy">
        <slot />
      </fieldset>
      <p v-if="error" role="alert" class="form-error">{{ error }}</p>
      <footer class="modal-footer">
        <slot name="left" />
        <button type="button" class="secondary" :disabled="busy" @click="emit('close')">Cancel</button>
        <button type="submit" class="primary" :disabled="busy"><slot name="save">Save</slot></button>
      </footer>
    </form>
  </dialog>
</template>
