import './assets/theme.css'
import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'

document.documentElement.classList.add('js')
createApp(App).use(router).mount('#app')
