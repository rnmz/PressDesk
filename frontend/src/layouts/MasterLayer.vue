<script setup lang="ts">
import { computed } from "vue";
import { expand, type Design } from "./design";
const props = defineProps<{
  design: Design;
  index: number;
  width: number;
  height: number;
  margin: number;
  bleed: number;
  issue: string;
  date: string;
  page: number;
  total: number;
  guides: boolean;
  artwork?: boolean;
}>();
const master = computed(() => props.design.masters[props.index]);
const x = (v: number) => (v / props.width) * 100 + "%",
  y = (v: number) => (v / props.height) * 100 + "%";
const band = computed(() => ({
  left: x(props.margin),
  right: x(props.margin),
  height: y(Math.max(6, props.margin - 2)),
  fontSize: ((9 * 25.4) / 72 / props.width) * 100 + "cqw",
  color: props.design.accent,
}));
function fill(text: string) {
  return expand(text, props.issue, props.date, props.page, props.total);
}
</script>
<template>
  <template v-if="master">
    <img
      v-if="master.background"
      class="under"
      :src="master.background"
      alt=""
      :style="{
        left: x(-bleed),
        top: y(-bleed),
        width: x(width + 2 * bleed),
        height: y(height + 2 * bleed),
      }"
    />
    <div v-if="!artwork" class="running" :style="{ ...band, top: y(1) }">
      <img
        v-if="master.logo && design.logo"
        :src="design.logo"
        alt=""
      /><span>{{ fill(master.header) }}</span>
    </div>
    <div
      v-if="!artwork"
      class="running foot"
      :style="{ ...band, bottom: y(1) }"
    >
      <span>{{ fill(master.footer) }}</span>
    </div>
  </template>
  <div
    v-if="guides"
    class="grid-guide"
    :style="{
      inset: y(margin) + ' ' + x(margin),
      gridTemplateColumns: 'repeat(' + design.columns + ',1fr)',
      columnGap: (design.gap / width) * 100 + 'cqw',
    }"
  >
    <i v-for="i in design.columns" :key="i"></i>
  </div>
</template>
<style scoped>
.under,
.running,
.grid-guide {
  position: absolute;
  pointer-events: none;
}
.under {
  max-width: none;
  object-fit: fill;
}
.running {
  display: flex;
  align-items: center;
  line-height: 1.15;
  font-family: inherit;
}
.running span {
  flex: 1;
  overflow: hidden;
  white-space: nowrap;
}
.running img {
  width: 24%;
  height: 100%;
  object-fit: contain;
  object-position: left center;
  margin-right: 2cqw;
}
.foot {
  text-align: right;
}
.grid-guide {
  display: grid;
  z-index: 2;
}
.grid-guide i {
  border-inline: 1px solid #1979ae44;
  background: #1979ae07;
}
</style>
