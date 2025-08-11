<template>
  <div
    class="inline-block rounded border border-slate-300 bg-white p-2"
    :style="wrapperStyle"
  >
    <div
      class="grid overflow-hidden rounded"
      :style="gridStyle"
      role="img"
      :aria-label="`Panneau ${size}x${size}`"
    >
      <div
        v-for="(rgb, i) in gridColors"
        :key="i"
        class="w-full h-full"
        :style="{ backgroundColor: `rgb(${rgb[0]}, ${rgb[1]}, ${rgb[2]})` }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useFrameStore } from '@/stores/useFrameStore'
import { computed } from 'vue'

/**
 * Simple widget d'affichage pour un panneau LED N x N.
 * - N par défaut = 128
 * - Affiche les pixels dans l'ordre des IDs triés croissants
 * - Remplit en noir (#000) quand il manque des LEDs
 */

const props = withDefaults(
  defineProps<{
    size?: number // nombre de cases par côté (par défaut 128)
    pixel?: number // taille d'une case en px (par défaut 3 -> panneau de 384px)
  }>(),
  {
    size: 128,
    pixel: 3,
  }
)

const frameStore = useFrameStore()

const TOTAL = computed(() => props.size * props.size)

// Tri par id puis remplissage séquentiel : pas d'hypothèse de continuité des IDs
const gridColors = computed<[number, number, number][]>(() => {
  const sorted = (frameStore.getData() || [])
    .slice()
    .sort((a, b) => a.id - b.id)
  const out: [number, number, number][] = Array.from(
    { length: TOTAL.value },
    () => [0, 0, 0]
  )
  const n = Math.min(sorted.length, TOTAL.value)
  for (let i = 0; i < n; i++) {
    const c = sorted[i]?.color
    out[i] =
      Array.isArray(c) && c.length === 3
        ? [c[0] ?? 0, c[1] ?? 0, c[2] ?? 0]
        : [0, 0, 0]
  }
  return out
})

// Styles dynamiques
const gridStyle = computed(() => ({
  gridTemplateColumns: `repeat(${props.size}, minmax(0, 1fr))`,
  gridTemplateRows: `repeat(${props.size}, minmax(0, 1fr))`,
  width: `${props.size * props.pixel}px`,
  height: `${props.size * props.pixel}px`,
}))

const wrapperStyle = computed(() => ({
  width: `${props.size * props.pixel + 16}px`, // + padding du wrapper
}))
</script>
