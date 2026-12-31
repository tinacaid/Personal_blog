<script setup lang="ts">
defineProps<{ title: string; description?: string; index?: string }>()
</script>

<template>
  <div class="section-heading">
    <div class="section-heading-title"><span v-if="index" class="section-index">{{ index }}</span><h2>{{ title }}</h2></div>
    <p v-if="description">{{ description }}</p>
  </div>
</template>

<style scoped>
.section-heading { display: flex; align-items: baseline; justify-content: space-between; gap: 16px; margin-bottom: 20px; }
.section-heading-title { display: flex; align-items: baseline; gap: 11px; }
.section-heading h2 { margin: 0; color: var(--ink); font: 400 26px/1.2 Georgia, 'Songti SC', serif; }
.section-index { color: var(--accent); font: 10px var(--mono); letter-spacing: .08em; }
.section-heading p { margin: 0; color: var(--muted); font-size: 13px; }
@media (max-width: 540px) {
  .section-heading { display: block; }
  .section-heading-title { align-items: baseline; }
  .section-heading h2 { font-size: 22px; }
  .section-heading p { margin-top: 5px; }
}
</style>
