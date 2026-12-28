// src/main.ts
import { createApp, h } from 'vue'
import { HeadlessMantineProvider } from '@mantine-vue/core'
import App from './App.vue'
import { theme } from './theme'
// Don't import '@mantine-vue/core/styles.css': Mantine only provides behavior
// here, and every style is ours
import '@fontsource/poppins'
import './styles/base.css'
import './styles/mantine.css'

createApp({
  render: () => h(HeadlessMantineProvider, { theme }, () => h(App)),
}).mount('#app')
