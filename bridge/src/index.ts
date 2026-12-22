// The bundle's functions, for a host that has only a JavaScript engine: one
// game at a time, everything in and out as text.

import { Solo } from './table.ts'

let solo: Solo

/** Opens a game `saved` wrote; a new one for null. */
export function open(saved: string | null): void {
  solo = new Solo(saved === null ? null : JSON.parse(saved))
}

export const saved = (): string => JSON.stringify(solo.saved())
export const state = (): string => JSON.stringify(solo.state())
export const meaning = (i: number): string => JSON.stringify(solo.meaning(i))
export const hint = (): string => JSON.stringify(solo.hint())
export const step = (): boolean => solo.step()
export const call = (call: string): void => solo.call(call)
export const play = (card: string): void => solo.play(card)
export const undo = (): void => solo.undo()
export const next = (): void => solo.next()
export const newGame = (): void => solo.newGame()
