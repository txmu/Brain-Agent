import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
// [CRITICAL FIX] Do NOT import the router here yet.

import './assets/main.css'

console.log("main.js: Starting application setup...");

// 1. Create the Vue app instance first.
const app = createApp(App)

// 2. CRITICAL: Create and install Pinia BEFORE doing anything else, especially before using the router.
const pinia = createPinia()
app.use(pinia)
console.log("main.js: Pinia has been installed.");

// 3. NOW it is safe to import and use the router, because any stores
//    used by the router's components will find an active Pinia instance.
import router from './router'
app.use(router)
console.log("main.js: Router has been installed.");

// 4. Finally, mount the application.
app.mount('#app')

console.log("main.js: Application mounted to #app.");
