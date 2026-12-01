import { createSSRApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import { syncDocumentTitle } from './utils/pageTitle'

export function createApp() {
  const app = createSSRApp(App)
  app.use(createPinia())

  // #ifdef H5
  app.mixin({
    onShow() {
      syncDocumentTitle()
    },
  })
  syncDocumentTitle()
  // #endif

  return { app }
}