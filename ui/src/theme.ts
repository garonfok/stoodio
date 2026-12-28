// src/theme.ts
import { flavors, type ColorName } from '@catppuccin/palette'
import {
  alpha,
  colorsTuple,
  darken,
  defaultVariantColorsResolver,
  type CSSVariablesResolver,
  type MantineColorsTuple,
  type MantineThemeOverride,
} from '@mantine-vue/core'

// macchiato and frappe also work here. latte is a light flavor and would need
// its own mapping.
const { colors } = flavors.mocha

const primaryColor = 'blue'

const shades = (...names: ColorName[]) =>
  names.map((name) => colors[name].hex) as unknown as MantineColorsTuple

const accents: Record<string, string> = {
  rosewater: colors.rosewater.hex,
  flamingo: colors.flamingo.hex,
  pink: colors.pink.hex,
  mauve: colors.mauve.hex,
  red: colors.red.hex,
  maroon: colors.maroon.hex,
  peach: colors.peach.hex,
  yellow: colors.yellow.hex,
  green: colors.green.hex,
  teal: colors.teal.hex,
  sky: colors.sky.hex,
  sapphire: colors.sapphire.hex,
  blue: colors.blue.hex,
  lavender: colors.lavender.hex,

  // Mantine color names that Catppuccin doesn't have
  grape: colors.mauve.hex,
  violet: colors.mauve.hex,
  indigo: colors.lavender.hex,
  cyan: colors.sky.hex,
  lime: colors.green.hex,
  orange: colors.peach.hex,
}

export const theme = {
  primaryColor,
  primaryShade: 6,
  defaultRadius: 'md',
  fontFamily: 'Poppins, system-ui, sans-serif',

  // The accents are pastel, so text on top of them has to be dark
  autoContrast: true,
  white: colors.text.hex,
  black: colors.crust.hex,

  colors: {
    // Mantine takes its dark mode colors from these positions: 0 text,
    // 2 dimmed, 3 placeholder, 4 border, 5 hover, 6 input, 7 body
    dark: shades(
      'text',
      'subtext1',
      'subtext0',
      'overlay1',
      'surface2',
      'surface1',
      'surface0',
      'base',
      'mantle',
      'crust',
    ),
    gray: shades(
      'text',
      'subtext1',
      'subtext0',
      'overlay2',
      'overlay1',
      'overlay0',
      'surface2',
      'surface1',
      'surface0',
      'base',
    ),
    // Catppuccin has one shade per accent, so blue.0 to blue.9 are all the same
    ...Object.fromEntries(
      Object.entries(accents).map(([name, hex]) => [name, colorsTuple(hex)]),
    ),
  },

  // autoContrast doesn't cover these two variants
  variantColorResolver: (input) => {
    const resolved = defaultVariantColorsResolver(input)
    return input.variant === 'gradient' || input.variant === 'white'
      ? { ...resolved, color: 'var(--mantine-color-black)' }
      : resolved
  },

  components: {
    // The default is a CSS variable, which autoContrast can't read
    Pagination: { defaultProps: { color: primaryColor } },
  },
} satisfies MantineThemeOverride

// Mantine derives these from lighter and darker shades of a color, which the
// accents don't have
export const cssVariablesResolver: CSSVariablesResolver = () => {
  const dark: Record<string, string> = {}

  for (const [name, hex] of Object.entries({
    ...accents,
    gray: colors.overlay2.hex,
  })) {
    dark[`--mantine-color-${name}-light`] = alpha(hex, 0.15)
    dark[`--mantine-color-${name}-light-hover`] = alpha(hex, 0.25)
  }
  for (const [name, hex] of Object.entries(accents)) {
    dark[`--mantine-color-${name}-filled-hover`] = darken(hex, 0.1)
  }

  return { variables: {}, dark }
}
