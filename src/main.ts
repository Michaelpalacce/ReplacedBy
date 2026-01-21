import './style.css'
import { createApp } from 'vue'
// Idk why this is giving import error... meh
// @ts-ignore
import App from './App.vue'
import router from './router'

const app = createApp(App)

app.use(router)

app.mount('#app')
