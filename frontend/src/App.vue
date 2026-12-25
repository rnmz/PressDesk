<script setup lang="ts">
import { ref, onMounted } from "vue";
import { api, user } from "./api";
import Login from "./Login.vue";
import Help from "./help/Help.vue";
import { useRoute } from "vue-router";
const route = useRoute();
const loading = ref(true);
onMounted(async () => {
  try {
    await api.me();
  } catch {
    user.value = undefined;
  } finally {
    loading.value = false;
  }
});
</script>
<template>
  <RouterView v-if="user" />
  <Help v-else-if="!loading && route.params.section === 'help'" />
  <Login v-else-if="!loading" />
</template>
