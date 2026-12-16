import test from 'node:test'
import assert from 'node:assert/strict'
import { greeting, tagsDescription } from '../src/pages/home/model.ts'

test('home greets the current user and handles an absent or empty name', () => {
  assert.equal(greeting(' Иван '), 'Привет, Иван!')
  for (const name of [undefined, '', '   '])
    assert.equal(greeting(name), 'Привет!')
})

test('home tags item counts own tags with Russian plurals', () => {
  for (const count of [undefined, 0])
    assert.equal(
      tagsDescription(count),
      'Свои метки: настроение, компания, повод.',
    )
  assert.equal(tagsDescription(1), '1 своя метка: настроение, компания, повод.')
  assert.equal(tagsDescription(2), '2 свои метки: настроение, компания, повод.')
  assert.equal(
    tagsDescription(8),
    '8 своих меток: настроение, компания, повод.',
  )
  assert.equal(
    tagsDescription(21),
    '21 своя метка: настроение, компания, повод.',
  )
})
