<template>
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
              >Couleur</span
            >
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
              >Outils</span
            >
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
              >Taille</span
            >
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
              >Grille</span
            >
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
            @click="fillAll()"
          >
            Remplir
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-2 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm text-slate-700 shadow-sm transition hover:bg-slate-50 focus:outline-none"
            @click="clearAll()"
          >
            Effacer
          </button>
        </div>
      </div>
    </div>

    <!-- Canvas -->
    <div
      class="relative inline-block overflow-hidden rounded-lg border border-slate-200 bg-slate-50"
      :style="{ width: cssW + 'px', height: cssH + 'px' }"
    >
      <canvas
        ref="canvas"
        :width="size"
        :height="size"
        class="block"
        :style="{
          width: cssW + 'px',
          height: cssH + 'px',
          imageRendering: 'pixelated',
          cursor: 'pointer',
        }"
        @pointerdown="onPointerDown"
        @pointermove="onPointerMove"
        @pointerup="onPointerUp"
        @pointerleave="onPointerUp"
        @contextmenu.prevent
      />
      <!-- grille optionnelle (SVG overlay, peu coûteuse) -->
      <svg
        v-if="showGrid && cell >= 3"
        class="pointer-events-none absolute inset-0"
        :width="cssW"
        :height="cssH"
      >
        <defs>
          <pattern
            id="grid"
            :width="cell"
            :height="cell"
            patternUnits="userSpaceOnUse"
          >
            <path
              :d="`M ${cell} 0 L 0 0 0 ${cell}`"
              stroke="rgba(0,0,0,0.12)"
              stroke-width="1"
            />
          </pattern>
        </defs>
        <rect :width="cssW" :height="cssH" fill="url(#grid)" />
      </svg>
    </div>

    <!-- Avertissement -->
    <p v-if="frame.data.length < total" class="mt-3 text-xs text-amber-700">
      frameStore.data contient {{ frame.data.length }} éléments, le panneau en
      attend {{ total }}.
    </p>
  </div>
</template>

<script setup lang="ts">
import {
  onMounted,
  onBeforeUnmount,
  ref,
  watch,
  computed,
  shallowRef,
} from 'vue'
import { useFrameStore } from '@/stores/useFrameStore'

const props = withDefaults(
  defineProps<{
    size?: number // N par côté (128)
    pixel?: number // base CSS (1) – zoom piloté via prop
  }>(),
  {
    size: 128,
    pixel: 1,
  }
)

const frame = useFrameStore()
const size = props.size
const total = size * size

// ---------- UI ----------
const selectedHex = ref('#ff0000')
const showGrid = ref(false)
const zoom = ref(4)
const cell = computed(() => props.pixel * zoom.value)
const cssW = computed(() => size * cell.value)
const cssH = computed(() => size * cell.value)

const tool = ref<'brush' | 'eraser'>('brush')
const radius = ref(1) // en cellules LED (rayon)

// ---------- Canvas & buffers ----------
const canvas = ref<HTMLCanvasElement | null>(null)
let ctx: CanvasRenderingContext2D | null = null
let imgData: ImageData
let buf!: Uint8ClampedArray

// ---------- Layout (panelIndex -> dataIndex) ----------
const layout = shallowRef(new Int32Array(total).fill(-1))
function rebuildLayout() {
  const L = new Int32Array(total).fill(-1)
  const idxs: number[] = frame.data.map((_, i) => i)

  // Tri par universe puis id
  idxs.sort((ia, ib) => {
    const ea = frame.data[ia],
      eb = frame.data[ib]
    const ua = Number.isFinite(ea?.universe)
      ? ea.universe
      : Number.POSITIVE_INFINITY
    const ub = Number.isFinite(eb?.universe)
      ? eb.universe
      : Number.POSITIVE_INFINITY
    if (ua !== ub) return ua - ub
    return (ea?.id ?? 0) - (eb?.id ?? 0)
  })

  let x = 0,
    y = 0
  for (const i of idxs) {
    if (x >= size) break
    L[y * size + x] = i
    if (++y >= size) {
      y = 0
      x++
    }
  }
  layout.value = L
  redrawFromStore()
}
watch(
  () => frame.data.map(e => `${e.universe}|${e.id}`).join(','),
  rebuildLayout,
  { immediate: true }
)

// ---------- Mutations batchées ----------
const pendingMap = new Map<number, [number, number, number] | null>()
let rafId: number | null = null

function scheduleFlush() {
  if (rafId != null) return
  rafId = requestAnimationFrame(() => {
    rafId = null
    if (pendingMap.size > 0) {
      const batch: Array<[number, [number, number, number] | null]> = []
      for (const [id, rgb] of pendingMap) batch.push([id, rgb])
      pendingMap.clear()
      if ((frame as any).setMany) (frame as any).setMany(batch)
      else {
        for (const [id, rgb] of batch) {
          const e = frame.byId?.get(id) ?? frame.data.find(d => d.id === id)
          if (e) e.color = rgb ? [...rgb] : [0, 0, 0]
        }
      }
    }
    ctx!.putImageData(imgData, 0, 0) // rafraîchit seulement le buffer
  })
}

// ---------- Utils ----------
function hexToRgb(hex: string): [number, number, number] {
  const s = hex.replace('#', '')
  return [
    parseInt(s.slice(0, 2), 16) || 0,
    parseInt(s.slice(2, 4), 16) || 0,
    parseInt(s.slice(4, 6), 16) || 0,
  ]
}

// ---------- Rendu ----------
function redrawFromStore() {
  if (!ctx) return
  const L = layout.value
  for (let pi = 0, p = 0; pi < total; pi++) {
    const di = L[pi]
    const c = di >= 0 ? (frame.data[di]?.color ?? [0, 0, 0]) : [0, 0, 0]
    buf[p++] = c[0]
    buf[p++] = c[1]
    buf[p++] = c[2]
    buf[p++] = 255
  }
  ctx.putImageData(imgData, 0, 0)
}

// ---------- Peinture ----------
let painting = false
let eraseMode = false
let lastPanelIndex = -1

function setPanelPixel(
  panelIndex: number,
  rgb: [number, number, number] | null
) {
  if (panelIndex < 0 || panelIndex >= total) return
  const base = panelIndex * 4
  const r = rgb ? rgb[0] : 0,
    g = rgb ? rgb[1] : 0,
    b = rgb ? rgb[2] : 0
  buf[base] = r
  buf[base + 1] = g
  buf[base + 2] = b
  buf[base + 3] = 255
  const di = layout.value[panelIndex]
  if (di >= 0) {
    const ent = frame.data[di]
    if (ent) pendingMap.set(ent.id, rgb)
  }
}

function stampDiskAt(
  x: number,
  y: number,
  rgb: [number, number, number] | null
) {
  const r = radius.value
  const r2 = r * r
  const x0 = Math.max(0, x - r),
    x1 = Math.min(size - 1, x + r)
  const y0 = Math.max(0, y - r),
    y1 = Math.min(size - 1, y + r)
  for (let yy = y0; yy <= y1; yy++) {
    const dy = yy - y
    const dy2 = dy * dy
    // restreindre la bande horizontale pour ce yy (équation du disque)
    const dxMax = Math.floor(Math.sqrt(Math.max(0, r2 - dy2)))
    const minX = Math.max(x - dxMax, 0)
    const maxX = Math.min(x + dxMax, size - 1)
    for (let xx = minX; xx <= maxX; xx++) {
      const pi = yy * size + xx
      setPanelPixel(pi, rgb)
    }
  }
}

function drawLineArea(
  fromPi: number,
  toPi: number,
  rgb: [number, number, number] | null
) {
  const fx = fromPi % size,
    fy = Math.floor(fromPi / size)
  const tx = toPi % size,
    ty = Math.floor(toPi / size)
  let x = fx,
    y = fy
  const dx = Math.abs(tx - fx),
    dy = Math.abs(ty - fy)
  const sx = fx < tx ? 1 : -1,
    sy = fy < ty ? 1 : -1
  let err = dx - dy
  while (true) {
    stampDiskAt(x, y, rgb)
    if (x === tx && y === ty) break
    const e2 = 2 * err
    if (e2 > -dy) {
      err -= dy
      x += sx
    }
    if (e2 < dx) {
      err += dx
      y += sy
    }
  }
}

function handlePointer(ev: PointerEvent) {
  const events = (ev.getCoalescedEvents?.() as PointerEvent[]) || [ev]
  const useEraser = eraseMode || tool.value === 'eraser'
  const rgb = useEraser
    ? ([255, 255, 255] as [number, number, number])
    : hexToRgb(selectedHex.value)

  for (const e of events) {
    const x = Math.floor(e.offsetX / cell.value)
    const y = Math.floor(e.offsetY / cell.value)
    if (x < 0 || y < 0 || x >= size || y >= size) continue
    const pi = y * size + x
    if (lastPanelIndex >= 0 && painting) {
      drawLineArea(lastPanelIndex, pi, rgb)
    } else {
      stampDiskAt(x, y, rgb)
    }
    lastPanelIndex = pi
  }
  scheduleFlush()
}

function onPointerDown(ev: PointerEvent) {
  ;(ev.target as HTMLElement).setPointerCapture?.(ev.pointerId)
  painting = true
  eraseMode = ev.button === 2 // clic droit = gomme forcée
  lastPanelIndex = -1
  handlePointer(ev)
}
function onPointerMove(ev: PointerEvent) {
  if (painting) handlePointer(ev)
}
function onPointerUp() {
  painting = false
  eraseMode = false
  lastPanelIndex = -1
  scheduleFlush()
}

// ---------- Commandes globales ----------
function clearAll() {
  if ((frame as any).setAll) (frame as any).setAllWhite()
  else frame.data.forEach(e => (e.color = [255, 255, 255]))
  redrawFromStore()
}
function fillAll() {
  const rgb = hexToRgb(selectedHex.value)
  if ((frame as any).setAll) (frame as any).setAll(rgb)
  else frame.data.forEach(e => (e.color = [...rgb]))
  redrawFromStore()
}

// ---------- Lifecycle ----------
onMounted(() => {
  ctx = canvas.value!.getContext('2d')!
  imgData = new ImageData(size, size)
  buf = imgData.data
  redrawFromStore()
})
onBeforeUnmount(() => {
  if (rafId != null) cancelAnimationFrame(rafId)
})
</script>
