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
      class="bg-white border border-blue-200 shadow p-6 rounded-md space-y-6"
    >
      <div
        class="inline-flex items-center gap-2 px-4 py-2 rounded-full text-sm font-medium"
        :class="{
          'bg-green-100 text-green-700': status === 'lecture',
          'bg-yellow-100 text-yellow-700': status === 'pause',
          'bg-gray-200 text-gray-800': status === 'arrêt',
        }"
      >
        <span
          class="inline-block w-2.5 h-2.5 rounded-full"
          :class="{
            'bg-green-500': status === 'lecture',
            'bg-yellow-500': status === 'pause',
            'bg-gray-500': status === 'arrêt',
          }"
        ></span>
        <span>Statut :</span>
        <span class="capitalize font-semibold">{{ status }}</span>
      </div>

      <div class="flex flex-wrap justify-center gap-3">
        <button
          @click="play"
          class="inline-flex items-center gap-2 px-5 py-2 rounded-full border text-sm font-medium transition shadow-sm focus:outline-none focus:ring-2"
          :class="
            status === 'lecture'
              ? 'bg-emerald-50 border-emerald-200 text-emerald-700 focus:ring-emerald-200'
              : 'bg-white border-slate-300 text-slate-700 hover:bg-slate-50 focus:ring-slate-200'
          "
        >
          <PlayCircle
            class="w-5 h-5"
            :class="
              status === 'lecture' ? 'text-emerald-600' : 'text-slate-500'
            "
          />
          Lecture
        </button>

        <button
          @click="pause"
          class="inline-flex items-center gap-2 px-5 py-2 rounded-full border text-sm font-medium transition shadow-sm focus:outline-none focus:ring-2"
          :class="
            status === 'pause'
              ? 'bg-amber-50 border-amber-200 text-amber-700 focus:ring-amber-200'
              : 'bg-white border-slate-300 text-slate-700 hover:bg-slate-50 focus:ring-slate-200'
          "
        >
          <PauseCircle
            class="w-5 h-5"
            :class="status === 'pause' ? 'text-amber-600' : 'text-slate-500'"
          />
          Pause
        </button>

        <button
          @click="stop"
          class="inline-flex items-center gap-2 px-5 py-2 rounded-full border text-sm font-medium transition shadow-sm focus:outline-none focus:ring-2"
          :class="
            status === 'arrêt'
              ? 'bg-rose-50 border-rose-200 text-rose-700 focus:ring-rose-200'
              : 'bg-white border-slate-300 text-slate-700 hover:bg-slate-50 focus:ring-slate-200'
          "
        >
          <Square
            class="w-5 h-5"
            :class="status === 'arrêt' ? 'text-rose-600' : 'text-slate-500'"
          />
          Arrêt
        </button>

        <button
          @click="onStartTest"
          class="inline-flex items-center gap-2 px-5 py-2 rounded-full border text-sm font-medium transition shadow-sm bg-white border-slate-300 text-slate-700 hover:bg-slate-50 focus:outline-none focus:ring-2 focus:ring-slate-200"
        >
          <PlayCircle class="w-5 h-5 text-slate-500" />
          Test
        </button>
      </div>
    </div>

    <div class="flex justify-center">
      <FrameStorePanel :size="128" :pixel="3" />
      <!-- <LedCanvas /> -->
    </div>
  </div>
</template>

<script setup lang="ts">
import { useFrameStore } from '@/stores/useFrameStore'
import { SendToLuminaxRouter } from '@wailsjs/go/main/App'
import { basicAnimationCycle } from '@/utils/basicAnimationCycle'
import { useLuminaxPlayer } from '@/composables/useLuminaxPlayer'
import { PlayCircle, PauseCircle, Square } from 'lucide-vue-next'
import LedCanvas from '@/widgets/LedCanvas.vue'
import FrameStorePanel from '@/widgets/FrameStorePanel.vue'

const frameStore = useFrameStore()

const { status, play, pause, stop, startTest } = useLuminaxPlayer({
  frameStore,
  send: payload => SendToLuminaxRouter(payload),
  intervalMs: 1000,
  testCycleFn: basicAnimationCycle,
})

const onStartTest = () => startTest()
</script>
