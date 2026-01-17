## Nuxt.js Guidelines

### Directory Structure

Nuxt uses convention-based routing and auto-imports:

- `pages/` - File-based routing (auto-generates routes)
- `components/` - Auto-imported Vue components
- `composables/` - Auto-imported composition functions
- `server/api/` - Server API routes (Nitro)
- `server/middleware/` - Server middleware
- `middleware/` - Route middleware (client-side)
- `layouts/` - Page layouts
- `plugins/` - Vue plugins and app initialization
- `public/` - Static assets (served at root)
- `assets/` - Build-processed assets (CSS, images)

### Pages and Routing

```vue
<!-- pages/users/[id].vue -->
<script setup lang="ts">
const route = useRoute()
const userId = route.params.id

// Fetch data with automatic SSR support
const { data: user } = await useFetch(`/api/users/${userId}`)
</script>
```

### Data Fetching

Use Nuxt composables for data fetching:

```typescript
// useFetch - for API calls with SSR support
const { data, pending, error, refresh } = await useFetch('/api/data')

// useAsyncData - for custom async operations
const { data } = await useAsyncData('key', () => fetchSomething())

// useLazyFetch - non-blocking fetch
const { data, pending } = useLazyFetch('/api/data')
```

### Server API Routes

```typescript
// server/api/users/[id].get.ts
export default defineEventHandler(async (event) => {
  const id = getRouterParam(event, 'id')
  // Return data (auto-serialized to JSON)
  return { id, name: 'User' }
})

// server/api/users.post.ts
export default defineEventHandler(async (event) => {
  const body = await readBody(event)
  // Handle POST request
  return { created: true }
})
```

### Middleware

```typescript
// middleware/auth.ts
export default defineNuxtRouteMiddleware((to, from) => {
  const user = useUserState()
  if (!user.value && to.path !== '/login') {
    return navigateTo('/login')
  }
})
```

Apply to pages:
```vue
<script setup>
definePageMeta({
  middleware: 'auth'
})
</script>
```

### Runtime Config

```typescript
// nuxt.config.ts
export default defineNuxtConfig({
  runtimeConfig: {
    // Server-only (not exposed to client)
    apiSecret: '',
    // Public (exposed to client)
    public: {
      apiBase: ''
    }
  }
})
```

Access in code:
```typescript
const config = useRuntimeConfig()
// Server: config.apiSecret
// Client & Server: config.public.apiBase
```

### Common Commands

```bash
# Run development server
npm run dev

# Build for production
npm run build

# Preview production build
npm run preview

# Generate static site
npm run generate
```
