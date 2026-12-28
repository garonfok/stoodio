const money = new Intl.NumberFormat(undefined, {
  style: 'currency',
  currency: 'USD',
})

/** The API sends money in whole cents: 7050 is $70.50 */
export const formatCents = (cents: number) => money.format(cents / 100)

/** 1 lesson, 2 lessons */
export const plural = (count: number, noun: string) =>
  `${count} ${noun}${count === 1 ? '' : 's'}`
