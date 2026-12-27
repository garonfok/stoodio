// src/main.ts
import { createApp, h } from 'vue'
import { MantineProvider } from '@mantine-vue/core'
import App from './App.vue'
import { theme } from './theme'
import '@mantine-vue/core/styles.css'
import './style.css'

createApp({
  render: () => h(MantineProvider, { theme, defaultColorScheme: 'auto' }, () => h(App)),
}).mount('#app')
