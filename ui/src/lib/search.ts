const simplify = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
    .trim()

/** Ignores capitals and accents, so "nunez" finds Núñez. */
export const textIncludes = (text: string, query: string) =>
  simplify(text).includes(simplify(query))
