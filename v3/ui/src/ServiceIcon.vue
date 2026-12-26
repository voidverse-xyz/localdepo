<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { imageURL } from './layout';
const props = defineProps<{ name: string; icon?: string; preview?: string }>();
const url = computed(() => props.preview || imageURL(props.icon));
const failed = ref(false);
watch(url, () => { failed.value = false; });
const colors = ['#146f68', '#4557ac', '#864296', '#9c4c26', '#365e8a', '#785634'];
const color = computed(() => {
  let hash = 0;
  for (const character of props.name) hash = (hash * 31 + character.charCodeAt(0)) >>> 0;
  return colors[hash % colors.length];
});
</script>

<template>
  <span class="service-icon" :style="{ '--tone': color }" aria-hidden="true">
    <img v-if="url && !failed" :src="url" alt="" referrerpolicy="no-referrer" @error="failed = true">
    <template v-else>{{ Array.from(name.trim())[0]?.toLocaleUpperCase() || '•' }}</template>
  </span>
</template>
