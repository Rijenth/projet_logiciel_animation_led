<template>
  <nav
    class="flex items-center justify-between px-6 py-3 bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700 shadow-sm"
  >
    <!-- Logo -->
    <div class="flex items-center gap-4">
      <img
        src="@/assets/images/logo-luminax.png"
        alt="App Logo"
        class="h-10 w-auto"
      />
      <h2
        class="text-2xl font-bold text-transparent bg-clip-text bg-gradient-to-r from-indigo-500 to-purple-600 uppercase"
      >
        Luminax
      </h2>
    </div>

    <!-- Message -->
    <div class="mr-4 max-w-xs text-sm truncate">
      <p
        v-if="configurationStore.message"
        :class="[
          messageType === 'success' ? 'text-green-600 dark:text-green-400' : '',
          messageType === 'error' ? 'text-red-600 dark:text-red-400' : '',
        ]"
      >
        Configuration : {{ configurationStore.message }}
      </p>
    </div>

    <!-- Menu -->
    <div class="relative">
      <button
        @click="toggleMenu"
        class="flex items-center gap-2 px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white font-medium rounded-lg shadow transition-all duration-200"
      >
        <svg
          class="h-5 w-5"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          viewBox="0 0 24 24"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            d="M4 6h16M4 12h16M4 18h16"
          />
        </svg>
        Menu
      </button>

      <!-- Dropdown -->
      <transition name="fade">
        <div
          v-if="showMenu"
          class="absolute right-0 mt-2 w-56 bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-600 rounded-lg shadow-lg z-50 overflow-hidden"
        >
          <button
            @click="openFile"
            class="w-full px-5 py-3 text-left text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
          >
            Importer
          </button>
          <button
            @click="saveFile"
            class="w-full px-5 py-3 text-left text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
          >
            Sauvegarder
          </button>
          <button
            @click="clearCache"
            class="w-full px-5 py-3 text-left text-red-600 dark:text-red-400 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
          >
            Réinitialiser
          </button>
        </div>
      </transition>

      <!-- Hidden file input -->
      <input
        ref="fileInput"
        type="file"
        accept=".json"
        class="hidden"
        @change="handleFileChange"
      />
    </div>
  </nav>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useConfigurationStore } from '@/stores/useConfigurationStore'
import { SaveJSONWithDialog } from '@wailsjs/go/main/App'

const configurationStore = useConfigurationStore()

const showMenu = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)
const messageType = ref<'success' | 'error' | null>(null)

const toggleMenu = () => {
  showMenu.value = !showMenu.value
}

const openFile = () => {
  fileInput.value?.click()
}

const saveFile = async () => {
  const data = configurationStore.getData()

  try {
    await SaveJSONWithDialog({ data })
    configurationStore.setMessage('Fichier sauvegardé avec succès')
    messageType.value = 'success'
  } catch (err) {
    configurationStore.setMessage('Echec de la sauvegarde')
    messageType.value = 'error'
  }

  showMenu.value = false
}

const handleFileChange = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  configurationStore.setMessage('')
  messageType.value = null

  if (file && file.type === 'application/json') {
    try {
      const text = await file.text()
      const json = JSON.parse(text)
      configurationStore.setData(json)
      configurationStore.setMessage(file.name)
      messageType.value = 'success'
    } catch {
      configurationStore.clear()
      configurationStore.setMessage('Fichier JSON invalide.')
      messageType.value = 'error'
    }
  } else {
    configurationStore.clear()
    configurationStore.setMessage('Veuillez sélectionner un fichier .json')
    messageType.value = 'error'
  }

  showMenu.value = false
  input.value = ''
}

const clearCache = () => {
  configurationStore.clear()
  messageType.value = null
}
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
