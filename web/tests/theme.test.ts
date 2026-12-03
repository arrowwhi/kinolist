import test from 'node:test'
import assert from 'node:assert/strict'
import {
  parseTheme,
  parseThemePref,
  resolveTheme,
  systemTheme,
  themePrefs,
} from '../src/shared/lib/theme.ts'

test('only an explicit light value turns the light theme on', () => {
  assert.equal(parseTheme('light'), 'light')
  for (const value of ['dark', '', null, undefined, 'LIGHT', 'sepia'])
    assert.equal(parseTheme(value), 'dark')
})

test('values saved by the two-mode toggle stay an explicit choice', () => {
  assert.equal(parseThemePref('light'), 'light')
  assert.equal(parseThemePref('dark'), 'dark')
})

test('missing or broken preference follows Telegram', () => {
  assert.equal(parseThemePref('system'), 'system')
  for (const value of ['', null, undefined, 'LIGHT', 'sepia', 'auto'])
    assert.equal(parseThemePref(value), 'system')
})

test('toggle lists the modes in the layout order', () => {
  assert.deepEqual(themePrefs, ['system', 'light', 'dark'])
})

test('system theme comes from Telegram first, then from the OS', () => {
  assert.equal(systemTheme({ telegram: 'light' }), 'light')
  assert.equal(systemTheme({ telegram: 'dark' }), 'dark')
  assert.equal(systemTheme({ prefers: 'light' }), 'light')
  assert.equal(systemTheme({ prefers: 'dark' }), 'dark')
  assert.equal(systemTheme({ telegram: 'dark', prefers: 'light' }), 'dark')
})

test('unknown environment gives no system theme', () => {
  assert.equal(systemTheme({}), null)
  assert.equal(systemTheme({ telegram: undefined, prefers: null }), null)
  assert.equal(systemTheme({ telegram: 'sepia', prefers: '' }), null)
})

test('system preference resolves both ways and falls back to dark', () => {
  assert.equal(resolveTheme('system', 'light'), 'light')
  assert.equal(resolveTheme('system', 'dark'), 'dark')
  assert.equal(resolveTheme('system', null), 'dark')
})

test('explicit preference wins over the environment', () => {
  assert.equal(resolveTheme('light', 'dark'), 'light')
  assert.equal(resolveTheme('dark', 'light'), 'dark')
  assert.equal(resolveTheme('light', null), 'light')
})
