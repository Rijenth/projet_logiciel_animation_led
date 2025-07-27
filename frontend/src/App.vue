<template>
  <div class="flex flex-col h-screen">
    <!-- Top navigation bar -->
    <Navbar />

    <div class="flex max-h-screen overflow-hidden flex-1">
      <!-- Sidebar -->
      <Sidebar
        @toggle-debug-animation="
          showAnimationStoreDebugPanel = !showAnimationStoreDebugPanel
        "
        @toggle-debug-configuration="
          showConfigurationStoreDebugPanel = !showConfigurationStoreDebugPanel
        "
      />

      <AnimationStoreDebugPanel
        v-if="showAnimationStoreDebugPanel"
        @close="showAnimationStoreDebugPanel = false"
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
import { useAnimationStore } from './stores/useAnimationStore'
import { InitAnimationStore } from '@wailsjs/go/main/App'
import AnimationStoreDebugPanel from './components/debug/AnimationStoreDebugPanel.vue'
import ConfigurationStoreDebugPanel from './components/debug/ConfigurationStoreDebugPanel.vue'

const route = useRoute()
const pageDescription = computed(() => (route.meta.description as string) || '')

const showAnimationStoreDebugPanel = ref(false)
const showConfigurationStoreDebugPanel = ref(false)

const animationStore = useAnimationStore()

onMounted(async () => {
  const result = await InitAnimationStore()
  animationStore.setEntities(result)
})
</script>
