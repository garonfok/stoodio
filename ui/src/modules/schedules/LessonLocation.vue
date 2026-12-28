<script setup lang="ts">
import { computed } from 'vue'
import { IconLinkOff, IconMapPin, IconVideo } from '@tabler/icons-vue'
import { addressTitle, mapsUrl } from './address'
import type { Lesson } from './api'

const props = defineProps<{ lesson: Lesson }>()

const location = computed(() => {
  const { lesson_format, online_link, address } = props.lesson
  if (lesson_format === 'online') {
    return online_link
      ? { icon: IconVideo, text: 'Online', href: online_link }
      : { icon: IconLinkOff, text: 'Online, no link yet' }
  }
  return address
    ? { icon: IconMapPin, text: addressTitle(address), href: mapsUrl(address) }
    : { icon: IconLinkOff, text: 'No address yet' }
})
</script>

<template>
  <span class="location">
    <component :is="location.icon" :size="15" :stroke="1.75" />
    <a
      v-if="location.href"
      class="link"
      :href="location.href"
      target="_blank"
      rel="noopener noreferrer"
      >{{ location.text }}</a
    >
    <template v-else>{{ location.text }}</template>
  </span>
</template>

<style scoped>
.location {
  display: inline-flex;
  align-items: flex-start;
  gap: 5px;
}

svg {
  flex: none;
  margin-top: 2px;
}
</style>
