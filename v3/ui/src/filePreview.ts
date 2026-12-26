import { ref, watch, type Ref } from 'vue';

export function useFilePreview(file: Ref<File | undefined>) {
  const preview = ref('');
  watch(file, (selected, _previous, cleanup) => {
    if (!selected) {
      preview.value = '';
      return;
    }
    const url = URL.createObjectURL(selected);
    preview.value = url;
    cleanup(() => URL.revokeObjectURL(url));
  });
  return preview;
}
