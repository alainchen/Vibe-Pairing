import { createI18n } from 'vue-i18n'

import en from './i18n/locales/en.json'
import zh from './i18n/locales/zh.json'
import ja from './i18n/locales/ja.json'

const i18n = createI18n({
  legacy: false, // Set to false to use Composition API
  locale: 'en', // Default locale
  fallbackLocale: 'en',
  messages: {
    en,
    zh,
    ja
  }
})

export default i18n
