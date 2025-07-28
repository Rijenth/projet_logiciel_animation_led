<template>
  <div class="p-4 space-y-4">
    <div class="bg-white border-l-4 border-blue-500 shadow p-4 rounded-md">
      <h2 class="text-lg font-semibold text-gray-800 mb-1">
        Lecteur d’animation
      </h2>
      <p class="text-gray-700">
        Gérez le flux de votre <strong>animation LED</strong> : lecture, pause,
        ou arrêt.
      </p>
    </div>

    <div
      class="bg-white border border-blue-200 shadow p-6 rounded-md space-y-4"
    >
      <div
        class="px-4 py-2 rounded text-sm font-medium w-fit"
        :class="{
          'bg-green-100 text-green-700': status === 'lecture',
          'bg-yellow-100 text-yellow-700': status === 'pause',
          'bg-gray-200 text-gray-800': status === 'arrêt',
        }"
      >
        Status : <span class="capitalize">{{ status }}</span>
      </div>

      <div class="flex justify-center gap-4 mt-2">
        <button
          @click="play"
          class="px-7 py-2 rounded-full bg-green-600 hover:bg-green-700 text-white transition"
        >
          ▶ Lecture
        </button>

        <button
          @click="pause"
          class="px-6 py-2 rounded-full bg-yellow-500 hover:bg-yellow-600 text-white transition"
        >
          ⏸ Pause
        </button>

        <button
          @click="stop"
          class="px-6 py-2 rounded-full bg-red-600 hover:bg-red-700 text-white transition"
        >
          ⏹ Arrêt
        </button>
      </div>
    </div>

    <div
      class="mt-6 h-32 bg-gradient-to-r from-slate-200 to-slate-300 rounded flex items-center justify-center text-gray-500 text-sm"
    >
      [Aperçu de la frame en cours...]
    </div>
  </div>
</template>

<script setup lang="ts">
import { useFrameStore } from '@/stores/useFrameStore'
import { SendToLuminaxRouter } from '@wailsjs/go/main/App'
import { ref } from 'vue'

const frameStore = useFrameStore()

type Status = 'lecture' | 'pause' | 'arrêt'
const status = ref<Status>('arrêt')

let intervalId: ReturnType<typeof setInterval> | null = null

const play = () => {
  if (status.value === 'lecture') return

  status.value = 'lecture'

  intervalId = setInterval(async () => {
    try {
      await SendToLuminaxRouter(frameStore.getData())
    } catch (error) {
      console.error('Erreur lors de l’envoi de la frame :', error)
    }
  }, 1000) // Envoi toutes les secondes
}

const pause = () => {
  status.value = 'pause'
  if (intervalId) resetInterval(intervalId)
}

const stop = () => {
  status.value = 'arrêt'
  if (intervalId) resetInterval(intervalId)
}

const resetInterval = (_timeout: ReturnType<typeof setInterval>) => {
  clearInterval(_timeout)
  intervalId = null
}
</script>
