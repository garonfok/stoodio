// src/theme.ts
import type { MantineThemeOverride } from '@mantine-vue/core'

// Class names for the parts of each Mantine component we use. Their styles are
// in styles/mantine.css. A component that isn't listed here renders unstyled
export const theme = {
  components: {
    NavLink: {
      classNames: {
        root: 'nav-link',
        section: 'nav-link-section',
        label: 'nav-link-label',
      },
    },
    Menu: {
      classNames: {
        dropdown: 'menu',
        label: 'menu-label',
        item: 'menu-item',
        itemLabel: 'menu-item-label',
        itemIndicator: 'menu-item-indicator',
        divider: 'menu-divider',
      },
    },
    Popover: {
      classNames: { dropdown: 'popover' },
    },
    Tooltip: {
      classNames: { tooltip: 'tooltip' },
    },
    Drawer: {
      classNames: {
        overlay: 'drawer-overlay',
        content: 'drawer',
        body: 'drawer-body',
      },
    },
    Modal: {
      classNames: {
        overlay: 'modal-overlay',
        inner: 'modal-inner',
        content: 'modal',
        header: 'modal-header',
        title: 'modal-title',
      },
    },
  },
} satisfies MantineThemeOverride
