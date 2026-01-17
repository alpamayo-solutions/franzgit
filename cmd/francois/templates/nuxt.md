## Nuxt.js Guidelines

### Package Stack

Core dependencies used across projects:

```json
{
  "dependencies": {
    "nuxt": "^4.1.2",
    "@nuxt/content": "^3.7.1",
    "@nuxt/image": "^1.11.0",
    "@nuxtjs/i18n": "^10.1.0",
    "vue-i18n": "^11.1.12",
    "primevue": "^4.3.9",
    "@primevue/themes": "^4.3.9",
    "@primevue/nuxt-module": "^4.3.9",
    "primeicons": "^7.0.0",
    "tailwindcss": "^4.1.13",
    "@tailwindcss/postcss": "^4.1.13",
    "tailwind-merge": "^3.3.1",
    "tailwindcss-primeui": "^0.6.1",
    "embla-carousel-vue": "^8.6.0",
    "nuxt-umami": "^3.2.1"
  },
  "devDependencies": {
    "eslint": "^8.57.1",
    "@nuxtjs/eslint-config-typescript": "^12.1.0",
    "prettier": "^3.6.2",
    "prettier-plugin-tailwindcss": "^0.6.14",
    "vue-tsc": "^3.0.8"
  }
}
```

### Directory Structure

```
├── assets/
│   ├── layout/layout.css          # Global layout styles
│   └── tailwind.css               # Tailwind imports
├── components/
│   ├── UI/                        # Compound UI components (Dropdown, Carousel)
│   ├── blog/                      # Blog components (Hero, List, BasePost)
│   ├── icon/                      # Icon components
│   ├── Navbar.vue
│   ├── Footer.vue
│   ├── Logo.vue
│   ├── CookieConsent.vue
│   ├── DarkModeToggle.vue
│   ├── LanguageSelector.vue
│   └── SmartImg.vue               # @nuxt/image wrapper
├── composables/
│   ├── use-layout.ts              # Layout state, dark mode, responsive
│   ├── use-cookie-consent.ts      # Cookie consent with localStorage
│   └── use-umami-tracking.ts      # Analytics event tracking
├── content/
│   ├── en/blog/                   # English blog posts
│   ├── de/blog/                   # German blog posts
│   ├── de-ch/blog/                # Swiss German blog posts
│   └── [locale]/drafts/           # Draft posts per locale
├── i18n/
│   ├── i18n.config.ts             # Vue-i18n setup
│   ├── datetime.config.ts         # Date formatting per locale
│   ├── number.config.ts           # Number formatting per locale
│   └── locales/
│       ├── en/index.ts
│       ├── de/index.ts
│       └── de-ch/index.ts
├── layouts/
│   ├── AppLayout.vue              # Main layout with i18n head
│   ├── AppConfig.vue
│   ├── account.vue
│   └── default.vue
├── middleware/
│   ├── auth.global.ts             # Authentication guard
│   └── drafts-guard.global.ts     # Block /drafts in production
├── pages/
│   ├── index.vue
│   ├── about/index.vue
│   ├── blog/index.vue
│   ├── blog/[slug].vue
│   ├── drafts/index.vue
│   ├── drafts/[slug].vue
│   ├── imprint/index.vue
│   └── privacy/index.vue
├── plugins/
│   ├── primevue.ts                # PrimeVue registration (unstyled + Prekit)
│   └── umami-optout.client.ts     # Analytics opt-out
├── presets/
│   └── prekit/                    # PrimeVue theme preset
├── server/
│   ├── api/                       # API endpoints
│   └── routes/
│       ├── sitemap.xml.get.ts
│       └── robots.txt.get.ts
├── types/                         # TypeScript definitions
├── utils/
│   └── constants.ts               # URLs, customer data, testimonials
├── volt/                          # Custom PrimeVue wrappers (40+ components)
├── content.config.ts              # Content collections with Zod schemas
├── nuxt.config.ts
└── tailwind.config.ts
```

### Nuxt Configuration

```typescript
// nuxt.config.ts
export default defineNuxtConfig({
  compatibilityDate: '2024-11-01',
  devtools: { enabled: false },

  modules: [
    '@nuxt/image',
    '@nuxt/content',
    '@nuxtjs/i18n',
    'nuxt-umami'
  ],

  nitro: {
    preset: 'cloudflare_pages',
    compressPublicAssets: true
  },

  i18n: {
    baseUrl: process.env.NUXT_PUBLIC_SITE_URL,
    defaultLocale: 'de-CH',
    strategy: 'prefix_except_default',
    locales: [
      { code: 'en', language: 'en', file: 'en/index.ts', name: 'English' },
      { code: 'de', language: 'de', file: 'de/index.ts', name: 'Deutsch' },
      { code: 'de-CH', language: 'de-CH', file: 'de-ch/index.ts', name: 'Deutsch (CH)' }
    ],
    lazy: true,
    langDir: 'i18n/locales',
    detectBrowserLanguage: {
      useCookie: true,
      cookieKey: 'i18n_redirected',
      redirectOn: 'root'
    }
  },

  runtimeConfig: {
    public: {
      cdnBase: process.env.NUXT_PUBLIC_CDN_BASE || '',
      siteUrl: process.env.NUXT_PUBLIC_SITE_URL || ''
    }
  },

  postcss: {
    plugins: {
      '@tailwindcss/postcss': {},
      autoprefixer: {}
    }
  },

  css: [
    '@/assets/layout/layout.css',
    '@/assets/tailwind.css'
  ],

  hooks: {
    'pages:extend'(pages) {
      pages.push({
        name: 'notFound',
        path: '/:pathMatch(.*)*',
        file: resolve(__dirname, 'error.vue')
      })
    }
  }
})
```

### PrimeVue Plugin Setup

```typescript
// plugins/primevue.ts
import PrimeVue from 'primevue/config'
import Prekit from '@/presets/prekit'
import ToastService from 'primevue/toastservice'
import Tooltip from 'primevue/tooltip'
// Import all PrimeVue components...

export default defineNuxtPlugin((nuxtApp) => {
  nuxtApp.vueApp.use(PrimeVue, { unstyled: true, pt: Prekit })
  nuxtApp.vueApp.use(ToastService)
  nuxtApp.vueApp.directive('tooltip', Tooltip)

  // Register components globally
  nuxtApp.vueApp.component('Button', Button)
  nuxtApp.vueApp.component('Card', Card)
  // ... etc
})
```

### Composables Pattern

State management via Composition API (no Pinia/Vuex):

```typescript
// composables/use-layout.ts
const layoutConfig = reactive({
  primary: 'teal',
  surface: 'slate',
  darkTheme: false
})

export function useLayout() {
  const isDarkTheme = computed(() => layoutConfig.darkTheme)
  const isMobile = computed(() => window.innerWidth < 1024)

  const toggleDarkMode = () => {
    layoutConfig.darkTheme = !layoutConfig.darkTheme
    localStorage.setItem('dark-mode', String(layoutConfig.darkTheme))
  }

  return { isDarkTheme, isMobile, toggleDarkMode }
}
```

```typescript
// composables/use-umami-tracking.ts
export function useUmamiTracking() {
  const trackEvent = (name: string, data?: Record<string, unknown>) => {
    if (window.umami) {
      window.umami.track(name, data)
    }
  }

  const trackCTAClick = (type: string, location: string) => {
    trackEvent('cta_click', { type, location })
  }

  return { trackEvent, trackCTAClick }
}
```

### Content Configuration

```typescript
// content.config.ts
import { defineCollection, z } from '@nuxt/content'

const blogSchema = z.object({
  path: z.string().optional(),
  title: z.string(),
  description: z.string().optional(),
  date: z.string().optional(),
  cover: z.string().optional(),
  isFeatured: z.boolean().optional(),
  author: z.object({
    name: z.string(),
    avatar: z.string().optional()
  }).optional()
})

export const collections = {
  blog_en: defineCollection({ type: 'page', source: 'en/blog/**', schema: blogSchema }),
  blog_de: defineCollection({ type: 'page', source: 'de/blog/**', schema: blogSchema }),
  blog_de_ch: defineCollection({ type: 'page', source: 'de-ch/blog/**', schema: blogSchema }),
  drafts_en: defineCollection({ type: 'page', source: 'en/drafts/**', schema: blogSchema }),
  drafts_de: defineCollection({ type: 'page', source: 'de/drafts/**', schema: blogSchema }),
  drafts_de_ch: defineCollection({ type: 'page', source: 'de-ch/drafts/**', schema: blogSchema })
}
```

### i18n Usage

```typescript
// In components
const { t } = useI18n()
const localePath = useLocalePath()

// Template
{{ t('common.home.title') }}
<NuxtLink :to="localePath('/about')">
```

### Middleware

```typescript
// middleware/drafts-guard.global.ts
export default defineNuxtRouteMiddleware((to) => {
  if (to.path.includes('/drafts')) {
    const host = window?.location?.hostname || ''
    const isProduction = host.includes('your-production-domain.com')
    if (isProduction) {
      return navigateTo('/')
    }
  }
})
```

### Server API Routes

```typescript
// server/api/example.post.ts
export default defineEventHandler(async (event) => {
  const body = await readBody(event)
  return { success: true, data: body }
})

// server/routes/sitemap.xml.get.ts
export default defineEventHandler(async (event) => {
  setHeader(event, 'content-type', 'application/xml')
  // Generate sitemap XML
  return xml
})
```

### Component Pattern

```vue
<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { twMerge } from 'tailwind-merge'

const { t } = useI18n()
const { isDarkTheme, isMobile } = useLayout()
const localePath = useLocalePath()

defineProps<{
  className?: string
}>()

const isActive = ref(false)
</script>

<template>
  <div :class="twMerge('base-class', className)">
    <NuxtLink :to="localePath('/')">
      {{ t('nav.home') }}
    </NuxtLink>
  </div>
</template>
```

### Styling

- PrimeVue in unstyled mode with Prekit preset in `presets/prekit/`
- Tailwind CSS 4 with `tailwindcss-primeui` for integration
- Dark mode via class strategy
- Use `twMerge()` for class composition

### Common Commands

```bash
npm run dev        # Development server
npm run build      # Build for production
npm run preview    # Preview production build
npm run generate   # Generate static site
npm run lint       # Run ESLint
npm run typecheck  # Run vue-tsc
```
