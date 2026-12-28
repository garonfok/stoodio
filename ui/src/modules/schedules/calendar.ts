import type { Lesson } from './api'
import { endOf, startOf } from './lessons'

export const HOUR_HEIGHT = 64

const hoursInto = (date: Date) => date.getHours() + date.getMinutes() / 60

/** The hours a week has to show. Grows to fit early and late lessons. */
export function hoursFor(lessons: Lesson[]) {
  const starts = lessons.map((lesson) => startOf(lesson).getHours())
  const ends = lessons.map(
    (lesson) => Math.ceil(hoursInto(startOf(lesson)) + lesson.duration_mins / 60),
  )
  const first = Math.min(10, ...starts)
  const last = Math.min(24, Math.max(19, ...ends))
  return Array.from({ length: last - first }, (_, i) => first + i)
}

/** How far down the day a time is, in pixels. */
export const offsetOf = (date: Date, firstHour: number) =>
  (hoursInto(date) - firstHour) * HOUR_HEIGHT

export interface PlacedLesson {
  lesson: Lesson
  /** Lessons at the same time sit side by side, each in its own lane. */
  lane: number
  lanes: number
}

/** Takes one day's lessons, earliest first. */
export function placeLessons(lessons: Lesson[]): PlacedLesson[] {
  const placed: PlacedLesson[] = []
  let group: PlacedLesson[] = []
  let laneEnds: Date[] = []

  const closeGroup = () => {
    for (const item of group) item.lanes = laneEnds.length
    placed.push(...group)
    group = []
    laneEnds = []
  }

  for (const lesson of lessons) {
    const start = startOf(lesson)
    if (laneEnds.every((end) => end <= start)) closeGroup()

    const free = laneEnds.findIndex((end) => end <= start)
    const lane = free === -1 ? laneEnds.length : free
    laneEnds[lane] = endOf(lesson)
    group.push({ lesson, lane, lanes: 1 })
  }
  closeGroup()
  return placed
}
