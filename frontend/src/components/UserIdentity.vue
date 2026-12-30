<script setup lang="ts">
// Adapted from the single-user identity in upstream frontend/src/components/UserMenu.vue (MIT).
import { computed } from 'vue'
import { useWorkspace } from '../workspace'
const s = useWorkspace()
const userName = computed(() => s.w!.Profile.Nickname)
const userInitial = computed(() => Array.from(userName.value)[0]?.toUpperCase())
</script>
<template>
  <span class="user-avatar" aria-hidden="true">
    <img v-if="s.w!.Profile.Avatar" :src="s.w!.Profile.Avatar" alt="" />
    <span v-else>{{ userInitial }}</span>
  </span>
  <span class="user-info">
    <span class="user-name" :title="userName">{{ userName }}</span>
    <span class="user-email" :title="s.w!.Email">{{ s.w!.Email }}</span>
  </span>
</template>
<style scoped>
.user-avatar {
  display: grid;
  place-items: center;
  flex: none;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  overflow: hidden;
  color: white;
  background: var(--brand);
  font-size: 15px;
  font-weight: 600;
}
.user-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.user-info {
  flex: 1;
  min-width: 0;
  text-align: left;
  display: flex;
  flex-direction: column;
  gap: 2px;
  justify-content: center;
}
.user-name,
.user-email {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  line-height: 1.45;
}
.user-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
}
.user-email {
  font-size: 12px;
  color: var(--muted);
}
</style>
