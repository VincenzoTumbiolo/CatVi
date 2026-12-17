import {
  createRouter,
  createWebHistory,
  type RouteComponent,
  type RouteRecordRaw,
} from 'vue-router'
import { pageByName } from '@/content/pages'
import HomeView from '@/views/HomeView.vue'

function page(
  name: string,
  component: RouteComponent | (() => Promise<RouteComponent>),
): RouteRecordRaw {
  const { path, title, description } = pageByName(name)
  return { path, name, component, meta: { title, description } }
}

export const routes: RouteRecordRaw[] = [
  page('home', HomeView),
  page('servizi', () => import('@/views/ServicesView.vue')),
  page('lavori', () => import('@/views/WorksView.vue')),
  page('chi-siamo', () => import('@/views/AboutView.vue')),
  page('contatti', () => import('@/views/ContactView.vue')),
  page('privacy', () => import('@/views/PrivacyView.vue')),
  {
    path: '/:path(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
    meta: { title: 'Pagina non trovata · CatVi', description: '' },
  },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
  // Waits for the page transition (App.vue) so the old page does not jump before leaving.
  scrollBehavior: (to, from, saved) =>
    new Promise((resolve) => {
      const samePage = to.path === from.path
      setTimeout(
        () =>
          resolve(
            saved ??
              (to.hash
                ? { el: to.hash, behavior: samePage ? 'smooth' : 'instant' }
                : { top: 0, behavior: 'instant' }),
          ),
        samePage ? 0 : 380,
      )
    }),
})

router.afterEach((to) => {
  document.title = String(to.meta.title ?? '')
  document
    .querySelector('meta[name="description"]')
    ?.setAttribute('content', String(to.meta.description ?? ''))
  document.querySelector('link[rel="canonical"]')?.setAttribute('href', location.origin + to.path)
})
