import assert from 'node:assert/strict'
import { test } from 'node:test'
import { Solo, type State } from '../src/table.ts'

function seeded(seed: number): () => number {
  let s = seed
  return () => {
    s = (s * 1103515245 + 12345) % 2 ** 31
    return s / 2 ** 31
  }
}

/** South takes every hint until the deal is done. */
function finish(solo: Solo, each: (state: State) => void = () => {}): State {
  for (;;) {
    while (solo.step()) each(solo.state())
    const state = solo.state()
    if (state.phase === 'done') return state
    assert.ok(state.yours)
    const { move } = solo.hint()!
    assert.ok(state.legal.includes(move))
    if (state.phase === 'auction') solo.call(move)
    else solo.play(move)
    each(solo.state())
  }
}

test('games play to the end, showing only what South may see', () => {
  for (let seed = 1; seed <= 6; seed++) {
    const solo = new Solo(null, seeded(seed))
    for (let over = false; !over; solo.next()) {
      const before = solo.state().total
      const end = finish(solo, (s) => {
        if (s.phase === 'done') return
        const seen = new Set<string>(['S'])
        if (s.phase === 'play') {
          const { declarer } = s.contract!
          const dummy = { N: 'S', S: 'N', E: 'W', W: 'E' }[declarer]
          if (declarer === 'N') seen.add('N')
          if (s.trick.length > 0) seen.add(dummy)
        }
        assert.deepEqual(new Set(Object.keys(s.hands)), seen)
      })
      assert.equal(Object.values(end.hands).flat().length, 52)
      assert.equal(end.outcome!.total, before + end.outcome!.points)
      if (end.contract !== null) assert.equal(end.tricks.NS + end.tricks.EW, 13)
      over = end.outcome!.gameOver
    }
    assert.equal(solo.state().deal, 1)
    assert.equal(solo.state().total, 0)
  }
})

test('a reopened game is where it was and goes on the same way', () => {
  const solo = new Solo(null, seeded(3))
  let n = 0
  finish(solo, () => {
    if (n++ % 7 !== 0) return
    const again = new Solo(JSON.parse(JSON.stringify(solo.saved())))
    assert.deepEqual(again.state(), solo.state())
    assert.deepEqual(again.hint(), solo.hint())
  })
})

test('undo returns to each of South choices in turn', () => {
  const solo = new Solo(null, seeded(5))
  const choices: State[] = []
  while (solo.state().phase !== 'done' && choices.length < 60) {
    while (solo.step());
    const state = solo.state()
    if (state.phase === 'done') break
    choices.push(state)
    const { move } = solo.hint()!
    if (state.phase === 'auction') solo.call(move)
    else solo.play(move)
    solo.undo()
    assert.deepEqual(solo.state(), state)
    if (state.phase === 'auction') solo.call(move)
    else solo.play(move)
  }
  assert.ok(choices.some((s) => s.phase === 'play'))
})

test('South cannot move out of turn or against the laws', () => {
  const solo = new Solo(null, seeded(1))
  assert.equal(solo.state().yours, false)
  assert.throws(() => solo.call('P'))
  while (solo.step());
  assert.throws(() => solo.play('SA'))
  assert.throws(() => solo.call('X9'))
})

test('the bots calls have meanings', () => {
  let bids = 0
  let explained = 0
  for (let seed = 1; seed <= 10; seed++) {
    const solo = new Solo(null, seeded(seed))
    solo.state()
    while (solo.state().phase === 'auction') if (!solo.step()) solo.call(solo.hint()!.move)
    solo.state().calls.forEach(({ call }, i) => {
      if (call === 'P') return
      bids++
      const meaning = solo.meaning(i)
      if (meaning !== null && meaning.shows.length + meaning.why.length > 0) explained++
    })
  }
  assert.ok(bids > 0)
  assert.equal(explained, bids)
})
