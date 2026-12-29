<script setup lang="ts">
import DateField from '../../components/DateField.vue'

defineProps<{ dateError: string; timeError: string }>()
const date = defineModel<string>('date', { required: true })
const time = defineModel<string>('time', { required: true })
const duration = defineModel<number>('duration', { required: true })
</script>

<template>
  <div class="when">
    <div class="fields">
      <DateField v-model="date" class="date" label="Date" :error="dateError" />
      <label class="field">
        <span class="required">Starts at</span>
        <input v-model="time" type="time" required />
      </label>
      <label class="field">
        <span class="required">Length</span>
        <span class="length">
          <input
            v-model.number="duration"
            type="number"
            inputmode="numeric"
            min="1"
            required
          />
          <span>min</span>
        </span>
      </label>
    </div>
    <p v-if="timeError" class="error" role="alert">{{ timeError }}</p>
  </div>
</template>

<style scoped>
.when {
  container-type: inline-size;
}

.fields {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.date {
  grid-column: span 2;
}

/* All three fit on one line in a wide form */
@container (min-width: 370px) {
  .fields {
    grid-template-columns: 1.2fr 1.15fr 0.85fr;
    align-items: start;
  }

  .date {
    grid-column: auto;
  }
}

.length {
  position: relative;
}

.length input {
  padding-right: 44px;
}

.length span {
  position: absolute;
  top: 50%;
  right: 12px;
  color: var(--text-muted);
  pointer-events: none;
  transform: translateY(-50%);
}

.error {
  margin-top: 4px;
  color: var(--text-strong);
  font-size: 12px;
}
</style>
