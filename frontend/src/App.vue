<template>
  <div class="flex flex-col h-screen">
    <!-- Top navigation bar -->
    <Navbar />

    <div class="flex max-h-screen overflow-hidden flex-1">
      <!-- Sidebar -->
      <Sidebar />

      <!-- Main content area -->
      <main class="flex-1 flex flex-col">
        <!-- Dynamic page title with logo -->
        <header class="p-4 bg-gray-50 dark:bg-gray-800">
          <div class="flex items-center gap-4">
            <img
              src="@/assets/images/logo-luminax.png"
              alt="Luminax Router"
              class="w-10 h-10 object-contain"
            />
            <h1 class="font-semibold text-gray-900 dark:text-gray-100 transition-colors duration-300">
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

<script lang="ts">
import { defineComponent, computed } from 'vue';
import Navbar from '@/components/navigation/Navbar.vue';
import Sidebar from '@/components/navigation/Sidebar.vue';
import { useRoute } from 'vue-router';

export default defineComponent({
    name: 'App',
    components: { Navbar, Sidebar },
    setup() {
        const route = useRoute();

        const pageDescription = computed(() => {
            return (route.meta.description as string) || '';
        })


        return { pageDescription };
    },
});
</script>
