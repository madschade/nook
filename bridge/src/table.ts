// One person, South, against and beside three bots: a game of Chicago bid by
// SAYC and played by the basic strategy.

import * as Bid from '../out/bid/runtime.ts'
import { Sayc } from '../out/bid/sayc.ts'
import * as basic from '../out/play/basic.ts'
import * as Play from '../out/play/runtime.ts'
import { Chicago, type Played, type Side } from '../out/score/score.ts'

type Seat = Bid.Seat

const YOU: Seat = 'S'

/** A game's saved form: its finished deals, and the seed and moves of this one. */
export interface Saved {
  deals: Played[]
  seed: number
  calls: string[]
  plays: string[]
}

export interface CallMade {
  seat: Seat
  call: string
}

export interface CardPlayed {
  seat: Seat
  card: string
}

/** What a call shows, in the system's words. */
export interface Meaning {
  display: string
  shows: string[]
  denies: string[]
  why: string
}

export interface Hint {
  /** The call or card. */
  move: string
  why: string
}

export interface Outcome {
  /** `made, +1`, `down 2` or `passed out`. */
  text: string
  /** What the deal gives North-South. */
  points: number
  total: number
  gameOver: boolean
}

/** Everything South may see. */
export interface State {
  phase: 'auction' | 'play' | 'done'
  deal: number
  dealer: Seat
  vulnerable: Side[]
  scores: readonly number[]
  total: number
  calls: CallMade[]
  contract: Bid.Contract | null
  /** Whose call or card is next, and whether South chooses it. */
  turn: Seat | null
  yours: boolean
  /** The hands in sight; every hand as dealt once the deal is done. */
  hands: Partial<Record<Seat, string[]>>
  /** The calls or cards South may choose from now. */
  legal: string[]
  /** The cards on the table: the trick being played, or else the last one. */
  trick: CardPlayed[]
  trickWinner: Seat | null
  tricks: Record<Side, number>
  canUndo: boolean
  outcome: Outcome | null
}

export class Solo {
  private readonly system = new Sayc()
  private readonly random: () => number
  private deals: Played[] = []
  private chicago = new Chicago()
  private seed = 0
  private hands: Record<string, string[]> = {}
  private auction: Bid.Auction = { dealer: 'N', calls: [] }
  private table: Play.Table | null = null

  constructor(saved: Saved | null, random: () => number = Math.random) {
    this.random = random
    if (saved === null) {
      this.start([], this.newSeed())
      return
    }
    this.start(saved.deals, saved.seed)
    for (const call of saved.calls) this.addCall(Bid.parseCall(call))
    for (const card of saved.plays) this.addCard(card)
  }

  saved(): Saved {
    return {
      deals: this.deals,
      seed: this.seed,
      calls: this.auction.calls.map(Bid.segment),
      plays: [...(this.table?.plays ?? [])],
    }
  }

  private newSeed(): number {
    return Math.floor(this.random() * 2 ** 32)
  }

  private start(deals: Played[], seed: number): void {
    this.deals = deals
    this.chicago = deals.reduce((game, d) => game.record(d), new Chicago())
    this.seed = seed
    this.hands = Play.dealBoard(seed).hands
    this.auction = { dealer: this.chicago.dealer, calls: [] }
    this.table = null
  }

  private get phase(): State['phase'] {
    if (!Bid.finished(this.auction)) return 'auction'
    return this.table !== null && !this.table.done ? 'play' : 'done'
  }

  private get contract(): Bid.Contract | null {
    return Bid.finished(this.auction) ? Bid.contractOf(this.auction) : null
  }

  /** South plays for North when North declares, being dummy. */
  private isYours(player: string): boolean {
    return player === YOU || (player === 'N' && this.contract?.declarer === 'N')
  }

  private get yours(): boolean {
    if (this.phase === 'auction') return Bid.nextSeat(this.auction) === YOU
    return this.phase === 'play' && this.isYours(this.table!.player)
  }

  private addCall(call: Bid.Call): void {
    if (Bid.finished(this.auction) || !Bid.isLegal(this.auction, call)) {
      throw new RangeError(`not a legal call: ${Bid.segment(call)}`)
    }
    this.auction = { ...this.auction, calls: [...this.auction.calls, call] }
    const c = this.contract
    if (c !== null) {
      this.table = new Play.Table(this.hands, new Play.Contract(c.level, c.denom, c.declarer, c.doubled))
    }
  }

  private addCard(card: string): void {
    if (this.phase !== 'play') throw new RangeError('no card is due')
    this.table!.apply(card)
  }

  call(call: string): void {
    if (this.phase !== 'auction' || !this.yours) throw new RangeError('it is not your call')
    this.addCall(Bid.parseCall(call))
  }

  play(card: string): void {
    if (this.phase !== 'play' || !this.yours) throw new RangeError('it is not your card')
    this.addCard(card)
  }

  /** The system's call for the seat to call; a pass where it has none. */
  private systemCall(): Bid.Call {
    const call = this.system.bid(this.auction.calls, this.hands[Bid.nextSeat(this.auction)])
    return call !== null && Bid.isLegal(this.auction, call) ? call : Bid.PASS
  }

  private strategyCard(): Play.Decision {
    const table = this.table!
    // Seeded by the position, so a reopened game goes on the same way.
    const rng = new Play.Rng(this.seed * 64 + table.plays.length)
    return basic.choose(table.view(table.player, basic.visibility), rng)
  }

  /** One bot's call or card; false when it is South's turn or the deal is done. */
  step(): boolean {
    if (this.phase === 'done' || this.yours) return false
    if (this.phase === 'auction') this.addCall(this.systemCall())
    else this.addCard(this.strategyCard().card)
    return true
  }

  /** What a bot would do in South's place. */
  hint(): Hint | null {
    if (!this.yours) return null
    if (this.phase === 'play') {
      const { card, why } = this.strategyCard()
      return { move: card, why }
    }
    const call = this.systemCall()
    return { move: Bid.segment(call), why: this.explain(this.auction.calls, call)?.why ?? '' }
  }

  /** What call `i` of the auction means; null where the system has no words for it. */
  meaning(i: number): Meaning | null {
    return this.explain(this.auction.calls.slice(0, i), this.auction.calls[i])
  }

  private explain(before: Bid.Call[], call: Bid.Call): Meaning | null {
    // The system describes openings from the first seat.
    const auction = before.every((c) => c.kind === 'pass') ? [] : before
    const option = this.system.calls(auction).find((o) => Bid.callsEqual(o.call, call))
    if (option === undefined) return null
    return { display: option.display, shows: option.promises, denies: option.denies, why: option.why }
  }

  /** Where in this phase's calls or cards South last chose; -1 if nowhere. */
  private get lastChoice(): number {
    if (this.phase === 'auction') {
      return this.auction.calls.findLastIndex((_, i) => Bid.seatOf(this.auction, i) === YOU)
    }
    if (this.phase === 'done') return -1
    const replay = new Play.Table(this.hands, this.table!.contract)
    let last = -1
    this.table!.plays.forEach((card, i) => {
      if (this.isYours(replay.player)) last = i
      replay.apply(card)
    })
    return last
  }

  /** Back to South's last choice in this phase. */
  undo(): void {
    const i = this.lastChoice
    if (i < 0) return
    if (this.phase === 'auction') this.auction = { ...this.auction, calls: this.auction.calls.slice(0, i) }
    else while (this.table!.plays.length > i) this.table!.undo()
  }

  private get played(): Played | null {
    const c = this.contract
    return c === null ? null : { ...c, tricks: this.table!.wonBy('declarer') }
  }

  /** After a deal is done: the next one, or a new game after the last. */
  next(): void {
    if (this.phase !== 'done') return
    const deals = this.played === null ? this.deals : [...this.deals, this.played]
    this.start(this.outcome()!.gameOver ? [] : deals, this.newSeed())
  }

  newGame(): void {
    this.start([], this.newSeed())
  }

  private outcome(): Outcome | null {
    if (this.phase !== 'done') return null
    const played = this.played
    if (played === null) return { text: 'passed out', points: 0, total: this.chicago.total, gameOver: false }
    const after = this.chicago.record(played)
    return {
      text: Bid.result(played, played.tricks),
      points: after.scores.at(-1)!,
      total: after.total,
      gameOver: after.over,
    }
  }

  private inSight(): State['hands'] {
    if (this.phase === 'done') return this.hands
    if (this.table === null) return { [YOU]: this.hands[YOU] }
    const { contract, dummyExposed, remaining } = this.table
    const seats = new Set<string>([YOU])
    if (contract.declarer === 'N') seats.add('N')
    if (dummyExposed) seats.add(contract.dummy)
    return Object.fromEntries([...seats].map((s) => [s, Play.ordered(remaining[s])]))
  }

  state(): State {
    const { phase, table, chicago } = this
    const last = table?.tricks.at(-1)
    const trick = table === null ? undefined : table.current.cards.length > 0 ? table.current : last
    const wonByDeclarer = table?.wonBy('declarer') ?? 0
    const wonByDefenders = table?.wonBy('defenders') ?? 0
    const northSouth = this.contract !== null && Bid.sideOf(this.contract.declarer) === 'NS'
    let legal: string[] = []
    if (this.yours) legal = phase === 'play' ? table!.legal() : Bid.legalCalls(this.auction).map(Bid.segment)
    return {
      phase,
      deal: chicago.deal,
      dealer: this.auction.dealer,
      vulnerable: (['NS', 'EW'] as const).filter((s) => chicago.vulnerable(s)),
      scores: chicago.scores,
      total: chicago.total,
      calls: this.auction.calls.map((c, i) => ({ seat: Bid.seatOf(this.auction, i), call: Bid.segment(c) })),
      contract: this.contract,
      turn:
        phase === 'auction' ? Bid.nextSeat(this.auction) : phase === 'play' ? (table!.toPlay as Seat) : null,
      yours: this.yours,
      hands: this.inSight(),
      legal,
      trick: trick?.cards.map((card, i) => ({ seat: trick.seatOf(i) as Seat, card })) ?? [],
      trickWinner: trick !== undefined && trick === last ? (table!.winners.at(-1) as Seat) : null,
      tricks: {
        NS: northSouth ? wonByDeclarer : wonByDefenders,
        EW: northSouth ? wonByDefenders : wonByDeclarer,
      },
      canUndo: this.lastChoice >= 0,
      outcome: this.outcome(),
    }
  }
}
