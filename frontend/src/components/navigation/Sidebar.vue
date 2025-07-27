<!-- Sidebar.vue -->
<template>
  <aside
    class="h-full w-64 bg-slate-100 dark:bg-slate-800 p-4 flex flex-col justify-between"
  >
    <ul>
      <li
        v-for="p in pages"
        :key="p.name"
        @click="navigate(p.path)"
        class="flex items-center gap-2 px-4 py-2 rounded cursor-pointer transition-colors duration-200"
        :class="{
          'bg-blue-800 text-white': route.path === p.path,
          'text-gray-700 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-700':
            route.path !== p.path,
        }"
      >
        <component :is="p.icon" class="w-5 h-5" />
        {{ p.label }}
      </li>
    </ul>

    <!-- Zone de boutons -->
    <div class="flex flex-col gap-2 items-center">
      <!-- toggle dark/light -->
      <Button variant="secondary" @click="toggleDark">
        <SunIcon v-if="isDark" class="w-5 h-5" />
        <MoonIcon v-else class="w-5 h-5" />
      </Button>

      <!-- toggle debug -->
      <Button
        class="w-full text-left"
        variant="primary"
        @click="$emit('toggle-debug-animation')"
      >
        Animation store
      </Button>

      <Button
        class="w-full text-left"
        variant="primary"
        @click="$emit('toggle-debug-configuration')"
      >
        Configuration store
      </Button>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { pages } from '@/config/pages'
import Button from '@/components/ui/Button.vue'
import { SunIcon, MoonIcon } from 'lucide-vue-next'

defineOptions({
  name: 'Sidebar',
})

defineEmits(['toggle-debug-animation', 'toggle-debug-configuration'])

const router = useRouter()
const route = useRoute()

const navigate = (path: string) => {
  if (router.currentRoute.value.path !== path) {
    router.push(path)
  }
}

const isDark = ref(true)

onMounted(() => {
  const saved = localStorage.getItem('theme')
  isDark.value = saved !== 'light'
  document.documentElement.classList.toggle('dark', isDark.value)
})

watch(isDark, v => {
  document.documentElement.classList.toggle('dark', v)
  localStorage.setItem('theme', v ? 'dark' : 'light')
})

const toggleDark = () => {
  isDark.value = !isDark.value
}
</script>
