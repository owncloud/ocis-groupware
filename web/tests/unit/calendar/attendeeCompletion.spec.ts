import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import EventDialog from '../../../src/calendar/EventDialog.vue'
import { blankForm } from '../../../src/calendar/eventForm'
import type { GraphCalendar } from '../../../src/api/types'
import calendars from '../../../../internal/graphapi/testdata/contract/calendars.json'

vi.mock('vue3-gettext', () => ({
  useGettext: () => ({
    $gettext: (s: string, vars?: Record<string, string>) =>
      s.replace(/%\{(\w+)\}/g, (_m, k: string) => vars?.[k] ?? '')
  })
}))

const editable = (calendars.value as GraphCalendar[]).filter((c) => c.canEdit)
const searchContacts = vi.fn()

function open() {
  return mount(EventDialog, {
    props: {
      title: 'New event',
      calendars: editable,
      searchContacts,
      form: blankForm({
        calendarId: editable[0].id,
        zone: 'UTC',
        start: '2026-11-10T09:00:00.000Z',
        end: '2026-11-10T09:30:00.000Z',
        allDay: false
      })
    }
  })
}

async function type(wrapper: ReturnType<typeof open>, text: string, wait = 400) {
  await wrapper.get('[data-testid="attendee-input"]').setValue(text)
  await vi.advanceTimersByTimeAsync(wait)
  await flushPromises()
}

beforeEach(() => {
  vi.useFakeTimers()
  searchContacts.mockReset()
  searchContacts.mockResolvedValue([])
})
afterEach(() => vi.useRealTimers())

describe('attendee completion', () => {
  it('suggests nothing below two characters and makes no request', async () => {
    const wrapper = open()
    await type(wrapper, 'a')
    expect(searchContacts).not.toHaveBeenCalled()
    expect(wrapper.findAll('[data-testid="attendee-suggestion"]')).toHaveLength(0)
  })

  it('shows the matches for what was typed', async () => {
    searchContacts.mockResolvedValue([{ name: 'Ada Lovelace', address: 'ada@example.org' }])
    const wrapper = open()
    await type(wrapper, 'ada')
    expect(searchContacts).toHaveBeenCalledWith('ada')
    expect(wrapper.findAll('[data-testid="attendee-suggestion"]').map((s) => s.text())).toEqual([
      'Ada Lovelace <ada@example.org>'
    ])
  })

  it('adds a chosen suggestion like a typed address, with its name', async () => {
    searchContacts.mockResolvedValue([{ name: 'Ada Lovelace', address: 'ada@example.org' }])
    const wrapper = open()
    await type(wrapper, 'ada')
    await wrapper.get('[data-testid="attendee-suggestion"]').trigger('click')
    expect(wrapper.findAll('[data-testid="attendee"]').map((a) => a.text())).toEqual([
      expect.stringContaining('Ada Lovelace <ada@example.org>')
    ])
    expect((wrapper.get('[data-testid="attendee-input"]').element as HTMLInputElement).value).toBe('')
    expect(wrapper.findAll('[data-testid="attendee-suggestion"]')).toHaveLength(0)
    await wrapper.get('form').trigger('submit')
    const [[saved]] = wrapper.emitted('save')!
    expect(saved.input.attendees).toEqual([
      { type: 'required', emailAddress: { name: 'Ada Lovelace', address: 'ada@example.org' } }
    ])
  })

  it('does not suggest a person who is already invited', async () => {
    searchContacts.mockResolvedValue([{ name: 'Ada Lovelace', address: 'ada@example.org' }])
    const wrapper = open()
    await type(wrapper, 'ada')
    await wrapper.get('[data-testid="attendee-suggestion"]').trigger('click')
    await type(wrapper, 'ada')
    expect(wrapper.findAll('[data-testid="attendee-suggestion"]')).toHaveLength(0)
  })

  it('does not suggest an entry without an address', async () => {
    searchContacts.mockResolvedValue([
      { name: 'No Mail', address: '' },
      { name: 'Ada Lovelace', address: 'ada@example.org' }
    ])
    const wrapper = open()
    await type(wrapper, 'ada')
    expect(wrapper.findAll('[data-testid="attendee-suggestion"]')).toHaveLength(1)
  })

  it('sends one request for two keystrokes within 200 ms', async () => {
    const wrapper = open()
    await type(wrapper, 'ad', 100)
    await type(wrapper, 'ada', 400)
    expect(searchContacts).toHaveBeenCalledTimes(1)
    expect(searchContacts).toHaveBeenCalledWith('ada')
  })

  describe('with the keyboard', () => {
    const two = [
      { name: 'Ada Lovelace', address: 'ada@example.org' },
      { name: 'Adam Smith', address: 'adam@example.org' }
    ]
    const input = (w: ReturnType<typeof open>) => w.get('[data-testid="attendee-input"]')
    const who = (w: ReturnType<typeof open>) => w.findAll('[data-testid="attendee"]').map((a) => a.text())

    it('adds the first suggestion on ArrowDown and Enter', async () => {
      searchContacts.mockResolvedValue(two)
      const wrapper = open()
      await type(wrapper, 'ad')
      await input(wrapper).trigger('keydown', { key: 'ArrowDown' })
      await input(wrapper).trigger('keydown', { key: 'Enter' })
      expect(who(wrapper)).toEqual([expect.stringContaining('Ada Lovelace <ada@example.org>')])
    })

    it('adds the second suggestion on two ArrowDown and Enter', async () => {
      searchContacts.mockResolvedValue(two)
      const wrapper = open()
      await type(wrapper, 'ad')
      await input(wrapper).trigger('keydown', { key: 'ArrowDown' })
      await input(wrapper).trigger('keydown', { key: 'ArrowDown' })
      await input(wrapper).trigger('keydown', { key: 'Enter' })
      expect(who(wrapper)).toEqual([expect.stringContaining('Adam Smith <adam@example.org>')])
    })

    it('closes the list on Escape', async () => {
      searchContacts.mockResolvedValue(two)
      const wrapper = open()
      await type(wrapper, 'ad')
      await input(wrapper).trigger('keydown', { key: 'Escape' })
      expect(wrapper.findAll('[data-testid="attendee-suggestion"]')).toHaveLength(0)
      expect(input(wrapper).attributes('aria-expanded')).toBe('false')
    })

    it('adds the typed address on Enter when no suggestion is highlighted', async () => {
      searchContacts.mockResolvedValue(two)
      const wrapper = open()
      await type(wrapper, 'bob@example.org')
      await input(wrapper).trigger('keydown', { key: 'Enter' })
      expect(who(wrapper)).toEqual([expect.stringContaining('bob@example.org')])
    })

    it('tells a screen reader about the list and the highlighted option', async () => {
      searchContacts.mockResolvedValue(two)
      const wrapper = open()
      expect(input(wrapper).attributes('role')).toBe('combobox')
      expect(input(wrapper).attributes('aria-expanded')).toBe('false')
      await type(wrapper, 'ad')
      const options = wrapper.findAll('[data-testid="attendee-suggestion"]')
      expect(input(wrapper).attributes('aria-expanded')).toBe('true')
      expect(input(wrapper).attributes('aria-controls')).toBe('gw-attendee-suggestions')
      expect(input(wrapper).attributes('aria-activedescendant')).toBeUndefined()
      expect(options.map((o) => o.attributes('aria-selected'))).toEqual(['false', 'false'])
      await input(wrapper).trigger('keydown', { key: 'ArrowDown' })
      await input(wrapper).trigger('keydown', { key: 'ArrowDown' })
      expect(input(wrapper).attributes('aria-activedescendant')).toBe(options[1].attributes('id'))
      expect(options.map((o) => o.attributes('aria-selected'))).toEqual(['false', 'true'])
    })
  })

  it('works without a search, as typing an address does', async () => {
    const wrapper = mount(EventDialog, {
      props: { title: 'New event', calendars: editable, form: blankForm({ calendarId: editable[0].id, zone: 'UTC', start: '2026-11-10T09:00:00.000Z', end: '2026-11-10T09:30:00.000Z', allDay: false }) }
    })
    await type(wrapper as unknown as ReturnType<typeof open>, 'ada')
    expect(wrapper.findAll('[data-testid="attendee-suggestion"]')).toHaveLength(0)
  })
})
