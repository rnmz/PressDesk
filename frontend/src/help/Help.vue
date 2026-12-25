<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { Search, ArrowRight, BookOpen } from "@lucide/vue";
import { user } from "../api";
import { locale, t } from "../i18n";
import LanguagePicker from "../LanguagePicker.vue";
import { topics } from "./content";
const route = useRoute(),
  router = useRouter();
const query = ref("");
const current = computed(
  () => topics.find((topic) => topic.id === route.query.topic) || topics[0],
);
const results = computed(() => {
  const q = query.value.trim().toLocaleLowerCase(locale.value);
  return q
    ? topics.filter((topic) =>
        [
          topic.title,
          topic.intro,
          ...topic.steps,
          ...(topic.note ? [topic.note] : []),
        ].some((s) => s.toLocaleLowerCase(locale.value).includes(q)),
      )
    : topics;
});
function select(id: string) {
  query.value = "";
  void router.push({ path: "/help", query: { topic: id } });
}
function selectMobile(event: Event) {
  select((event.target as HTMLSelectElement).value);
}
const canOpen = computed(
  () =>
    !!user.value &&
    !!current.value.route &&
    (!current.value.permissions ||
      current.value.permissions.some((p) =>
        user.value?.permissions.some((x) => x === p),
      )),
);
</script>
<template>
  <div :class="{ 'help-standalone': !user }">
    <header v-if="!user" class="help-header">
      <RouterLink to="/">PressDesk</RouterLink>
      <LanguagePicker />
      <RouterLink to="/">{{ t("help.ui.back_to_sign_in") }}</RouterLink>
    </header>
    <article class="help-page">
      <div class="help-intro">
        <BookOpen />
        <div>
          <h1>{{ t("help.ui.title") }}</h1>
          <p>{{ t("help.ui.subtitle") }}</p>
        </div>
      </div>
      <div class="help-layout">
        <div class="help-topics">
          <label>
            {{ t("help.ui.search") }}
            <span class="help-search"
              ><Search /><input
                v-model="query"
                type="search"
                :placeholder="t('help.ui.search_placeholder')"
            /></span>
          </label>
          <label v-if="!query" class="mobile-topic-picker">
            {{ t("help.ui.topic") }}
            <select :value="current.id" @change="selectMobile">
              <option v-for="topic in topics" :key="topic.id" :value="topic.id">
                {{ topic.title }}
              </option>
            </select>
          </label>
          <nav
            :class="{ 'search-results': !!query }"
            :aria-label="t('help.ui.topics')"
          >
            <button
              v-for="topic in results"
              :key="topic.id"
              type="button"
              :aria-current="
                !query && current.id === topic.id ? 'page' : undefined
              "
              @click="select(topic.id)"
            >
              {{ topic.title }} <ArrowRight />
            </button>
            <p v-if="!results.length">
              {{ t("help.ui.no_results") }}
            </p>
          </nav>
        </div>
        <section class="help-article" :key="current.id">
          <h2>{{ current.title }}</h2>
          <p>{{ current.intro }}</p>
          <ol>
            <li v-for="step in current.steps" :key="step">
              {{ step }}
            </li>
          </ol>
          <p v-if="current.note" class="help-note">{{ current.note }}</p>
          <RouterLink v-if="canOpen" class="help-open" :to="current.route!">
            {{ t("help.ui.open_section") }} <ArrowRight />
          </RouterLink>
          <button
            v-if="current.id === 'start'"
            type="button"
            @click="select('publications')"
          >
            {{ t("help.ui.next_publications") }}
          </button>
        </section>
      </div>
    </article>
  </div>
</template>
<style scoped>
.help-page {
  max-width: 1150px;
}
.help-intro {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 24px;
}
.help-intro > svg {
  width: 36px;
  height: 36px;
  color: var(--accent);
  margin-top: 5px;
}
.help-layout {
  display: grid;
  grid-template-columns: minmax(200px, 260px) minmax(0, 1fr);
  gap: 20px;
  align-items: start;
}
.help-topics,
.help-article {
  background: white;
  border: 1px solid var(--line);
  border-radius: 14px;
  padding: 18px;
}
.help-topics {
  color: inherit;
  display: block;
  position: static;
  height: auto;
  overflow: visible;
}
.help-topics label {
  margin: 0 0 14px;
}
.help-topics .mobile-topic-picker {
  display: none;
}
.help-search {
  display: flex;
  align-items: center;
  gap: 7px;
  color: var(--muted);
}
.help-search input {
  width: 100%;
}
.help-topics nav {
  display: grid;
  gap: 5px;
}
.help-topics button {
  text-align: left;
  justify-content: space-between;
  font-weight: 500;
}
.help-topics button[aria-current="page"] {
  color: var(--accent);
  background: #e8f4ee;
  border-color: #9dc9b7;
}
.help-article {
  padding: clamp(18px, 3vw, 32px);
}
.help-article ol {
  padding-left: 25px;
}
.help-article li {
  padding: 0 0 15px 5px;
}
.help-note {
  background: #eef6f1;
  border-left: 3px solid var(--accent);
  padding: 12px 16px;
}
.help-open {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  color: var(--accent);
  font-weight: 600;
  margin: 12px 12px 0 0;
}
.help-article button {
  margin-top: 12px;
}
.help-standalone {
  min-height: 100dvh;
}
.help-header {
  justify-content: space-between;
}
@media (max-width: 700px) {
  .help-layout {
    grid-template-columns: minmax(0, 1fr);
  }
  .help-topics {
    padding: 14px;
  }
  .help-topics .mobile-topic-picker {
    display: flex;
    margin-bottom: 0;
  }
  .help-topics nav:not(.search-results) {
    display: none;
  }
  .help-topics button svg {
    display: none;
  }
}
</style>
