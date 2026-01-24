import './style.css'
import { createApp } from 'vue'
// Idk why this is giving import error... meh
// @ts-ignore
import App from './App.vue'
import router from './router'
import Vue3MapChart from 'vue3-map-chart'
import 'vue3-map-chart/dist/style.css'

const app = createApp(App)

app.use(router)

app.mount('#app')
