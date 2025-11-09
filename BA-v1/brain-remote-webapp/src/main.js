import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'

import './assets/main.css' // 引入全局样式

const app = createApp(App)

app.use(createPinia()) // 启用Pinia
app.use(router)      // 启用Vue Router

app.mount('#app')
