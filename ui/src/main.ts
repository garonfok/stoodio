// src/main.ts
import { createApp, h } from 'vue'
import { HeadlessMantineProvider } from '@mantine-vue/core'
import App from './App.vue'
import { theme } from './theme'
// Don't import '@mantine-vue/core/styles.css': Mantine only provides behavior
// here, and every style is ours
import '@fontsource/poppins/400.css'
import '@fontsource/poppins/500.css'
import '@fontsource/poppins/600.css'
import './styles/base.css'
import './styles/mantine.css'
import './styles/table.css'

createApp({
  render: () => h(HeadlessMantineProvider, { theme }, () => h(App)),
}).mount('#app')
