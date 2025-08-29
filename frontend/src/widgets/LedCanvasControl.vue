<template>
  <div
    class="flex flex-col p-2 gap-3 md:flex-row md:items-center md:justify-between"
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
            v-model="localSelectedHex"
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
              localTool === 'brush'
                ? 'bg-slate-900 text-white'
                : 'text-slate-700 hover:bg-slate-50'
            "
            @click="localTool = 'brush'"
            title="Brosse"
          >
            Brosse
          </button>
          <button
            type="button"
            class="border-l border-slate-300 px-3 py-1.5 text-sm transition-colors focus:outline-none"
            :class="
              localTool === 'eraser'
                ? 'bg-slate-900 text-white'
                : 'text-slate-700 hover:bg-slate-50'
            "
            @click="localTool = 'eraser'"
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
            v-model.number="localRadius"
            class="accent-slate-700"
            aria-label="Taille du pinceau"
          />
          <span
            class="rounded-md bg-slate-100 px-2 py-0.5 text-xs font-semibold tabular-nums text-slate-700"
          >
            {{ localRadius }}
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
            v-model="localShowGrid"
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
        @click="onFill?.()"
      >
        Remplir
      </button>
      <button
        type="button"
        class="inline-flex items-center gap-2 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-700 shadow-sm transition hover:bg-slate-50 focus:outline-none"
        @click="onClear?.()"
      >
        Effacer
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

/**
 * Props avec v-model nommés + callbacks d'action
 */
const props = defineProps<{
  selectedHex: string
  tool: 'brush' | 'eraser'
  radius: number
  showGrid: boolean
  onFill?: () => void
  onClear?: () => void
}>()

const emit = defineEmits<{
  'update:selectedHex': [value: string]
  'update:tool': ['brush' | 'eraser']
  'update:radius': [value: number]
  'update:showGrid': [value: boolean]
}>()

// Ponts v-model <-> props
const localSelectedHex = computed({
  get: () => props.selectedHex,
  set: v => emit('update:selectedHex', v),
})
const localTool = computed({
  get: () => props.tool,
  set: v => emit('update:tool', v),
})
const localRadius = computed({
  get: () => props.radius,
  set: v => emit('update:radius', v),
})
const localShowGrid = computed({
  get: () => props.showGrid,
  set: v => emit('update:showGrid', v),
})
</script>
