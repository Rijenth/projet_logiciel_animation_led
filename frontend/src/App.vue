<template>
  <div class="flex flex-col h-screen">
    <!-- Top navigation bar -->
    <Navbar />

    <div class="flex max-h-screen overflow-hidden flex-1">
      <!-- Sidebar -->
      <Sidebar
        @toggle-debug-frame="
          showFrameStoreDebugPanel = !showFrameStoreDebugPanel
        "
        @toggle-debug-configuration="
          showConfigurationStoreDebugPanel = !showConfigurationStoreDebugPanel
        "
      />

      <FrameStoreDebugPanel
        v-if="showFrameStoreDebugPanel"
        @close="showFrameStoreDebugPanel = false"
      />

      <ConfigurationStoreDebugPanel
        v-if="showConfigurationStoreDebugPanel"
        @close="showConfigurationStoreDebugPanel = false"
      />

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
import Navbar from '@/components/navigation/Navbar.vue'
import Sidebar from '@/components/navigation/Sidebar.vue'
import { useFrameStore } from './stores/useFrameStore'
import ConfigurationStoreDebugPanel from './components/debug/ConfigurationStoreDebugPanel.vue'
import FrameStoreDebugPanel from './components/debug/FrameStoreDebugPanel.vue'
import { InitFrameStore } from '@wailsjs/go/main/App'

const route = useRoute()
const pageDescription = computed(() => (route.meta.description as string) || '')

const showFrameStoreDebugPanel = ref(false)
const showConfigurationStoreDebugPanel = ref(false)

const frameStore = useFrameStore()

onMounted(async () => {
  const result = await InitFrameStore()
  frameStore.setData(result)
})
</script>
