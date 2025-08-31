<template>
  <div class="flex flex-col h-screen">
    <div class="flex max-h-screen overflow-hidden flex-1">
      <!-- Sidebar -->
      <Sidebar
        @toggle-debug-frame="
          showFrameStoreDebugPanel = !showFrameStoreDebugPanel
        "
      />

      <!-- <FrameStoreDebugPanel
        v-if="showFrameStoreDebugPanel"
        @close="showFrameStoreDebugPanel = false"
      /> -->

      <!-- Main content area -->
      <main class="flex-1 flex flex-col">
        <header class="p-4 bg-gray-50 dark:bg-gray-800">
          <div class="flex items-center gap-4">
            <img
              src="@/assets/images/logo-luminax.png"
              alt="Luminax Router"
              class="w-10 h-10 object-contain"
            />
            <h1
              class="font-semibold text-gray-900 dark:text-gray-100 transition-colors duration-300"
            >
              {{ pageDescription }}
            </h1>
          </div>
        </header>

        <!-- Routed views -->
        <router-view class="flex-1 overflow-auto" />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import Sidebar from '@/components/navigation/Sidebar.vue'
import { useFrameStore } from './stores/useFrameStore'
import FrameStoreDebugPanel from './components/debug/FrameStoreDebugPanel.vue'
import { InitFrameStore } from '@wailsjs/go/main/App'

const route = useRoute()
const pageDescription = computed(() => (route.meta.description as string) || '')

const showFrameStoreDebugPanel = ref(false)

const frameStore = useFrameStore()

onMounted(async () => {
  const result = await InitFrameStore()
  frameStore.setData(result)
})
</script>
