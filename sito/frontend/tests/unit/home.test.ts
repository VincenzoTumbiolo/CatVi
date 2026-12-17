import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { router } from '@/router'
import { areas, hero } from '@/content/site'
import HomeView from '@/views/HomeView.vue'

describe('HomeView', () => {
  it('shows the hero and the three service areas', async () => {
    await router.push('/')
    const wrapper = mount(HomeView, { global: { plugins: [router] } })
    expect(wrapper.find('h1').text()).toBe(hero.title)
    for (const a of areas) expect(wrapper.text()).toContain(a.title)
  })
})
