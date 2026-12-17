import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { router } from '@/router'
import { areas, hero } from '@/content/site'
import HomeView from '@/views/HomeView.vue'

describe('HomeView', () => {
  it('shows the hero and the three service areas', async () => {
    await router.push('/')
    const wrapper = mount(HomeView, { global: { plugins: [router] } })
    expect(wrapper.find('h1').text().replace(/\s+/g, ' ')).toBe(hero.title)
    expect(wrapper.findAll('h1')).toHaveLength(1)
    for (const a of areas) expect(wrapper.text()).toContain(a.title)
  })

  it('opens one service area at a time', async () => {
    await router.push('/')
    const wrapper = mount(HomeView, { global: { plugins: [router] } })
    const buttons = wrapper.findAll('button[aria-controls^="panel-"]')
    expect(buttons.map((b) => b.attributes('aria-expanded'))).toEqual(['true', 'false', 'false'])
    await buttons[1]?.trigger('click')
    expect(buttons.map((b) => b.attributes('aria-expanded'))).toEqual(['false', 'true', 'false'])
  })
})
