<script setup lang="ts">
import { useTheme } from './composables/useTheme'
// 在根组件初始化一次，确保 html 上的 class 始终正确（跨页面持久化）
useTheme()
</script>

<template>
  <router-view />
</template>
