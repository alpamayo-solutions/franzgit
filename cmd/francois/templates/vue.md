## Vue.js Guidelines

### Tech Stack

All Vue projects use:
- **Vue 3.5.x** with Composition API
- **Vite** (v6+) as build tool
- **TypeScript** (strict mode)
- **PrimeVue 4.x** as UI component library
- **Tailwind CSS** with `tailwindcss-primeui` integration
- **Pinia** with `pinia-plugin-persistedstate` for state management
- **Vue Router 4.x** with TypeScript support
- **vue-i18n** (v11.x) for internationalization

### Component Structure

Use `<script setup lang="ts">` with typed props and emits:

```vue
<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'

const props = defineProps<{
  title: string
  count?: number
}>()

const emit = defineEmits<{
  update: [value: string]
}>()

const isLoading = ref(false)
const displayTitle = computed(() => props.title.toUpperCase())

function handleClick() {
  emit('update', 'new value')
}
</script>

<template>
  <!-- template -->
</template>

<style scoped>
/* styles */
</style>
```

### File Organization

```
src/
├── assets/
│   ├── css/
│   ├── fonts/
│   └── js/
├── components/
├── composables/ or compositions/
├── i18n/
├── layouts/
├── plugins/
├── router/
├── services/
├── store/
├── types/
├── utils/
├── views/
├── App.vue
└── main.ts
```

### Naming Conventions

- Components: PascalCase (`UserProfile.vue`)
- Composables: camelCase with `use` prefix (`useAuth.ts`)
- Stores: camelCase with `.store` suffix (`settings.store.ts`)
- Services: camelCase with middleware pattern (`errorhandling-middleware.ts`)

### State Management (Pinia)

Use composition API style with persistence:

```typescript
// store/settings.store.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useSettingsStore = defineStore('settings', () => {
  const darkMode = ref(false)
  const isMobile = ref(false)
  const isTablet = ref(false)
  const isDesktop = ref(true)
  const isOnline = ref(true)

  return { darkMode, isMobile, isTablet, isDesktop, isOnline }
}, {
  persist: {
    storage: localStorage,
    paths: ['darkMode']
  }
})
```

### Common Composables

Projects should include these composables:
- `useAuth()` - authentication state and methods
- `useIsAuthenticated()` - authentication status check
- `useCssVariables()` - dynamic CSS variable management for theming

### Authentication

Use either MSAL (Azure AD) or Keycloak with a navigation client pattern:

```typescript
const authProviderInstance = getAuthProvider()
await authProviderInstance.initialize()
authProviderInstance.setNavigationClient(navigationClient)
```

### Service Layer

Organize API services with:
- `apiConfiguration.ts` - endpoint configuration
- `errorhandling-middleware.ts` - centralized error handling
- `cache.ts` - response caching (optional)

### Styling

- Use Tailwind CSS with PrimeVue integration via `tailwindcss-primeui`
- Enable dark mode via CSS class: `darkMode: 'class'`
- Use CSS variables for theming (PrimeVue design tokens)

### Icon Systems

Projects use multiple icon libraries:
- **PrimeIcons** (via PrimeVue)
- **Font Awesome** (`@fortawesome/fontawesome-free`)
- **Material Symbols**

### Common Dependencies

```json
{
  "dependencies": {
    "vue": "^3.5.x",
    "vue-router": "^4.5.x",
    "vue-i18n": "^11.x",
    "pinia": "^2.x",
    "pinia-plugin-persistedstate": "^4.x",
    "primevue": "^4.x",
    "@primevue/auto-import-resolver": "^4.x",
    "primeicons": "^7.x",
    "tailwindcss-primeui": "^0.4.x",
    "lodash": "^4.x",
    "chroma-js": "^3.x",
    "plotly.js-cartesian-dist-min": "^2.x",
    "uuid": "^11.x"
  }
}
```

### Build Configuration

**vite.config.ts:**
```typescript
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src')
    },
    extensions: ['.js', '.vue', '.json', '.ts', '.tsx', '.jsx', '.mjs', '.md']
  },
  build: {
    target: 'esnext',
    chunkSizeWarningLimit: 1000
  },
  optimizeDeps: {
    include: ['plotly.js-cartesian-dist-min']
  }
})
```

**tsconfig.json:**
```json
{
  "compilerOptions": {
    "strict": true,
    "target": "esnext",
    "module": "esnext",
    "moduleResolution": "node",
    "lib": ["ESNext", "DOM"],
    "noEmit": true,
    "paths": {
      "@/*": ["src/*"]
    }
  }
}
```

### Code Quality

**ESLint** with these plugins:
- `@typescript-eslint/eslint-plugin`
- `eslint-plugin-vue` (v9+)
- `eslint-plugin-import`
- `eslint-plugin-prettier`

**Prettier** with:
- `prettier-plugin-tailwindcss` for class sorting
- Semicolons enforced

**Git hooks:**
- `husky` for pre-commit hooks
- `lint-staged` for staged file linting

### Common Commands

```bash
npm run dev          # Development server
npm run build        # Production build
npm run lint         # Lint and fix
npm run lint:fix     # Auto-fix linting issues
```
