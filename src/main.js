import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import './style.css'
import { registerOfflineWorker } from './engines/offline.js'
createApp(App).use(createPinia()).mount('#app')
registerOfflineWorker()