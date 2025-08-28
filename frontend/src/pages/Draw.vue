<template>
  <div class="p-4 space-y-4">
    <div
      class="inline-block rounded-xl border border-slate-200 bg-white/70 backdrop-blur-sm p-4 shadow-sm"
    >
      <!-- Toolbar (card) -->
      <div
        class="mb-6 rounded-lg border border-slate-200 bg-white/80 px-3 py-2 shadow-sm backdrop-blur-sm"
      >
        <div
          class="flex flex-col gap-3 md:flex-row md:items-center md:justify-between"
        >
          <!-- Left group: color, tools, size, grid -->
          <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
            <!-- Color picker -->
            <div class="flex items-center gap-2">
              <span
                class="text-xs font-medium text-slate-600 uppercase tracking-wide"
              >
                Couleur
              </span>
              <label class="relative inline-flex items-center">
                <input
                  type="color"
                  v-model="selectedHex"
                  class="h-9 w-12 cursor-pointer appearance-none rounded-md border border-slate-300 p-0 shadow-sm"
                  aria-label="Couleur"
                />
                <span class="sr-only">Choisir une couleur</span>
              </label>
            </div>

            <!-- Tools segmented -->
            <div class="flex items-center gap-2">
              <span
                class="text-xs font-medium text-slate-600 uppercase tracking-wide"
              >
                Outils
              </span>
              <div
                class="inline-flex overflow-hidden rounded-md border border-slate-300 bg-white"
              >
                <button
                  type="button"
                  class="px-3 py-1.5 text-sm transition-colors focus:outline-none"
                  :class="
                    tool === 'brush'
                      ? 'bg-slate-900 text-white'
                      : 'text-slate-700 hover:bg-slate-50'
                  "
                  @click="tool = 'brush'"
                  title="Brosse"
                >
                  Brosse
                </button>
                <button
                  type="button"
                  class="border-l border-slate-300 px-3 py-1.5 text-sm transition-colors focus:outline-none"
                  :class="
                    tool === 'eraser'
                      ? 'bg-slate-900 text-white'
                      : 'text-slate-700 hover:bg-slate-50'
                  "
                  @click="tool = 'eraser'"
                  title="Gomme"
                >
                  Gomme
                </button>
              </div>
            </div>

            <!-- Brush size -->
            <div class="flex items-center gap-2">
              <span
                class="text-xs font-medium text-slate-600 uppercase tracking-wide"
              >
                Taille
              </span>
              <div class="flex items-center gap-2">
                <input
                  type="range"
                  min="1"
                  max="16"
                  step="1"
                  v-model.number="radius"
                  class="accent-slate-700"
                  aria-label="Taille du pinceau"
                />
                <span
                  class="rounded-md bg-slate-100 px-2 py-0.5 text-xs font-semibold tabular-nums text-slate-700"
                >
                  {{ radius }}
                </span>
              </div>
            </div>

            <!-- Grid toggle -->
            <label class="flex items-center gap-2 text-sm text-slate-700">
              <span
                class="text-xs font-medium text-slate-600 uppercase tracking-wide"
              >
                Grille
              </span>
              <span class="relative inline-flex items-center">
                <input
                  type="checkbox"
                  v-model="showGrid"
                  class="peer sr-only"
                  aria-label="Afficher la grille"
                />
                <span
                  class="block h-6 w-11 cursor-pointer rounded-full bg-slate-200 transition peer-checked:bg-slate-800"
                ></span>
                <span
                  class="pointer-events-none absolute left-0.5 top-0.5 h-5 w-5 rounded-full bg-white shadow transition-transform peer-checked:translate-x-5"
                ></span>
              </span>
            </label>
          </div>

          <!-- Right group: actions -->
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="inline-flex items-center gap-2 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-700 shadow-sm transition hover:bg-slate-50 focus:outline-none"
              @click="canvasRef?.fillAll()"
            >
              Remplir
            </button>
            <button
              type="button"
              class="inline-flex items-center gap-2 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-700 shadow-sm transition hover:bg-slate-50 focus:outline-none"
              @click="canvasRef?.clearAll()"
            >
              Effacer
            </button>
          </div>
        </div>
      </div>

      <div class="flex justify-center">
        <LedCanvas
          ref="canvasRef"
          :size="size"
          :pixel="pixel"
          :showGrid="showGrid"
          :selectedHex="selectedHex"
          :tool="tool"
          :radius="radius"
          class="inline-block"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import LedCanvas from '@/widgets/LedCanvas.vue'
import { useFrameStore } from '@/stores/useFrameStore'
import { useLuminaxPlayer } from '@/composables/useLuminaxPlayer'
import { SendToLuminaxRouter } from '@wailsjs/go/main/App'

const frameStore = useFrameStore()

const { play, stop } = useLuminaxPlayer({
  frameStore,
  send: payload => SendToLuminaxRouter(payload),
  intervalMs: 1000,
})

// État Canvas
const size = ref(128)
const pixel = ref(1)

// État UI (identique à avant)
const selectedHex = ref('#ff0000')
const showGrid = ref(false)
const tool = ref<'brush' | 'eraser'>('brush')
const radius = ref(1)

// Accès aux méthodes exposées par le canvas
const canvasRef = ref<InstanceType<typeof LedCanvas> | null>(null)

onMounted(() => {
  play()
})

onBeforeUnmount(() => {
  stop()
})
</script>
