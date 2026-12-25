<script setup lang="ts">
import { onMounted, ref } from "vue";
defineProps<{ label: string }>();
const emit = defineEmits<{ close: [] }>();
const dialog = ref<HTMLDialogElement>();
onMounted(() => dialog.value?.showModal());
</script>
<template>
  <dialog
    ref="dialog"
    class="detail-dialog"
    :aria-label="label"
    @cancel.prevent="emit('close')"
    @click.self="emit('close')"
  >
    <div class="detail-content"><slot /></div>
  </dialog>
</template>
<style>
dialog.detail-dialog {
  width: min(840px, 94vw);
  max-height: 92dvh;
  overflow: auto;
  background: white;
}
.detail-content {
  padding: clamp(16px, 3vw, 30px);
}
.detail-content .heading > div {
  flex: 1;
  min-width: 0;
}
.detail-content h2 {
  max-width: none;
}
.detail-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 12px 0;
}
.detail-content h2,
.detail-content p,
.ad-builder {
  overflow-wrap: anywhere;
}
.ad-builder {
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 16px;
  margin: 18px 0;
  background: #f7faf8;
}
.ad-builder h3 {
  margin-top: 0;
}
.issue-select {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 12px;
  max-height: 190px;
  overflow: auto;
  margin: 12px 0;
}
.issue-select .choice {
  display: flex;
  flex-direction: row;
  align-items: center;
  margin: 0;
  padding: 6px 10px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: white;
}
.attachment-list,
.history-list {
  overflow-wrap: anywhere;
}
.attachment-list a {
  display: block;
  color: var(--accent);
  margin: 6px 0;
}
.detail-content .tools {
  margin-bottom: 0;
}
</style>
