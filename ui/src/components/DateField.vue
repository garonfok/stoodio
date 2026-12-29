<script setup lang="ts">
import { ref, useId } from 'vue'
import { Popover } from '@mantine-vue/core'
import { IconCalendar } from '@tabler/icons-vue'
import { parseDateInput, startOfMonth, toDateInput } from '../lib/dates'
import { studioNow } from '../lib/timeZone'
import MiniCalendar from './MiniCalendar.vue'

defineProps<{ label: string; error?: string }>()
/** What was typed, like 2027/01/06. See parseDateInput. */
const text = defineModel<string>({ required: true })

const id = useId()
const opened = ref(false)
const month = ref(studioNow())

function toggle() {
  month.value = startOfMonth(parseDateInput(text.value) ?? studioNow())
  opened.value = !opened.value
}

function onSelect(day: Date) {
  text.value = toDateInput(day)
  opened.value = false
}
</script>

<template>
  <div class="field">
    <label class="required" :for="id">{{ label }}</label>
    <div class="box">
      <input
        :id="id"
        v-model="text"
        inputmode="numeric"
        placeholder="YYYY/MM/DD"
        maxlength="10"
        autocomplete="off"
        required
        :aria-invalid="!!error"
        :aria-describedby="error ? `${id}-error` : undefined"
      />
      <!-- Stays inside the dialog, so Tab can reach it -->
      <Popover
        v-model:opened="opened"
        position="bottom-end"
        :offset="6"
        :within-portal="false"
        trap-focus
      >
        <Popover.Target>
          <button
            type="button"
            class="icon-button"
            aria-label="Choose a date"
            @click="toggle"
          >
            <IconCalendar :size="16" :stroke="1.75" />
          </button>
        </Popover.Target>
        <Popover.Dropdown aria-label="Choose a date">
          <MiniCalendar
            v-model:month="month"
            :selected="parseDateInput(text) ?? undefined"
            @select="onSelect"
          />
        </Popover.Dropdown>
      </Popover>
    </div>
    <p v-if="error" :id="`${id}-error`" class="error" role="alert">{{ error }}</p>
  </div>
</template>

<style scoped>
.box {
  position: relative;
}

input {
  padding-right: 44px;
  font-variant-numeric: tabular-nums;
}

input[aria-invalid='true'] {
  border-color: var(--required);
}

.icon-button {
  position: absolute;
  top: 2px;
  right: 2px;
}

.error {
  color: var(--text-strong);
  font-size: 12px;
}

@media (max-width: 767px) {
  .icon-button {
    top: 0;
    right: 0;
    width: 44px;
    height: 44px;
  }
}
</style>
