## Vue.js Guidelines

### Component Structure

Use the Composition API with `<script setup>`:

```vue
<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'

// Props
const props = defineProps<{
  title: string
  count?: number
}>()

// Emits
const emit = defineEmits<{
  update: [value: string]
}>()

// Reactive state
const isLoading = ref(false)

// Computed
const displayTitle = computed(() => props.title.toUpperCase())

// Methods
function handleClick() {
  emit('update', 'new value')
}

// Lifecycle
onMounted(() => {
  // initialization
})
</script>

<template>
  <!-- template -->
</template>

<style scoped>
/* styles */
</style>
```

### File Organization

- Components: `src/components/` - reusable UI components
- Views/Pages: `src/views/` or `src/pages/` - route-level components
- Composables: `src/composables/` - reusable composition functions (use `use` prefix)
- Stores: `src/stores/` - Pinia stores
- Types: `src/types/` - TypeScript type definitions

### Naming Conventions

- Components: PascalCase (`UserProfile.vue`)
- Composables: camelCase with `use` prefix (`useAuth.ts`)
- Stores: camelCase with `Store` suffix (`userStore.ts`)

### State Management (Pinia)

```typescript
// stores/userStore.ts
import { defineStore } from 'pinia'

export const useUserStore = defineStore('user', () => {
  const user = ref<User | null>(null)
  const isAuthenticated = computed(() => !!user.value)

  async function login(credentials: Credentials) {
    // login logic
  }

  return { user, isAuthenticated, login }
})
```

### Props and Events

- Always type props with TypeScript
- Use `defineEmits` with typed events
- Prefer events over mutating props directly

### Common Commands

```bash
# Run development server
npm run dev

# Build for production
npm run build

# Run tests
npm run test

# Lint and fix
npm run lint
```
