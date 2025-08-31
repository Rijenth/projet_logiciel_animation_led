<template>
  <div class="inline-block">
    <!-- Canvas dans un cadre -->
    <div
      class="relative inline-block overflow-hidden rounded-lg border border-slate-200 bg-slate-50"
      :style="{ width: cssW + 'px', height: cssH + 'px' }"
    >
      <canvas
        ref="canvas"
        :width="size"
        :height="size"
        class="block"
        :class="!props.drawable ? 'pointer-events-none' : ''"
        :style="{
          width: cssW + 'px',
          height: cssH + 'px',
          imageRendering: 'pixelated',
          cursor: props.drawable ? 'pointer' : 'not-allowed',
        }"
        @pointerdown="onPointerDown"
        @pointermove="onPointerMove"
        @pointerup="onPointerUp"
        @pointerleave="onPointerUp"
        @contextmenu.prevent
      />
      <!-- Grille SVG optionnelle -->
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

    <!-- Avertissement de capacité -->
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

/**
 * API publique du canvas (réutilisable partout)
 * - Toujours lié au store (useFrameStore ici)
 * - Pilote par props (taille, pixel, grille, outil, couleur, rayon)
 * - Méthodes exposées: fillAll(), clearAll(), redraw()
 */
const props = withDefaults(
  defineProps<{
    size?: number // N par côté (ex: 128)
    pixel?: number // base CSS
    showGrid?: boolean
    selectedHex?: string
    tool?: 'brush' | 'eraser'
    radius?: number // rayon en cellules
    drawable?: boolean
  }>(),
  {
    size: 128,
    pixel: 1,
    showGrid: false,
    selectedHex: '#ff0000',
    tool: 'brush',
    radius: 1,
    drawable: true,
  }
)

const frame = useFrameStore()
const size = props.size
const total = size * size

// ---------- Dimensions CSS ----------
const zoom = ref(4)
const cell = computed(() => props.pixel * zoom.value)
const cssW = computed(() => size * cell.value)
const cssH = computed(() => size * cell.value)

// ---------- Canvas & buffers ----------
const canvas = ref<HTMLCanvasElement | null>(null)
let ctx: CanvasRenderingContext2D | null = null
let imgData: ImageData
let buf!: Uint8ClampedArray

// ---------- Layout (panelIndex -> dataIndex) ----------
const layout = shallowRef(new Int32Array(total).fill(-1))
function rebuildLayout() {
  const W = size,
    H = size
  const L = new Int32Array(W * H).fill(-1)

  // 1) Indices groupés par univers, triés par id croissant
  const byUniverse = new Map<number, number[]>()
  for (let i = 0; i < frame.data.length; i++) {
    const u = (frame.data[i] as any)?.universe
    if (!Number.isFinite(u)) continue
    if (!byUniverse.has(u)) byUniverse.set(u, [])
    byUniverse.get(u)!.push(i)
  }
  for (const arr of byUniverse.values()) {
    arr.sort((ia, ib) => (frame.data[ia]?.id ?? 0) - (frame.data[ib]?.id ?? 0))
  }

  // 2) Paires d’univers (0,1), (2,3), …
  const universes = [...byUniverse.keys()].sort((a, b) => a - b)
  const pairs: Array<[number, number | null]> = []
  for (let i = 0; i < universes.length; i += 2) {
    const u0 = universes[i]
    const u1 = universes[i + 1] ?? null
    pairs.push([u0, u1])
  }

  // 3) Chaque paire occupe 2 colonnes (capacité max 256)
  for (let k = 0; k < pairs.length; k++) {
    const xLeft = 2 * k // colonne paire
    const xRight = xLeft + 1 // colonne impaire
    if (xRight >= W) break

    const [u0, u1] = pairs[k]
    const a = byUniverse.get(u0) ?? []
    const b = u1 != null ? (byUniverse.get(u1) ?? []) : []

    // Concaténation puis coupe à 256
    const seq = a.concat(b).slice(0, 2 * H)
    const leftCount = Math.min(seq.length, H)
    const rightCount = Math.min(Math.max(seq.length - H, 0), H)

    // ---- Colonne paire (xLeft) : décroissant (haut -> bas)
    for (let y = 0; y < leftCount; y++) {
      const di = seq[leftCount - 1 - y] // renversé
      L[y * W + xLeft] = di
    }

    // ---- Colonne impaire (xRight) : croissant (haut -> bas)
    for (let y = 0; y < rightCount; y++) {
      const di = seq[H + y] // déjà croissant
      L[y * W + xRight] = di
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
  const r = props.radius
  const r2 = r * r
  const x0 = Math.max(0, x - r),
    x1 = Math.min(size - 1, x + r)
  const y0 = Math.max(0, y - r),
    y1 = Math.min(size - 1, y + r)
  for (let yy = y0; yy <= y1; yy++) {
    const dy = yy - y
    const dy2 = dy * dy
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
  if (!props.drawable) return
  const events = (ev.getCoalescedEvents?.() as PointerEvent[]) || [ev]
  const useEraser = eraseMode || props.tool === 'eraser'
  const rgb = useEraser
    ? ([0, 0, 0] as [number, number, number])
    : hexToRgb(props.selectedHex)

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
  if (!props.drawable) return
  ;(ev.target as HTMLElement).setPointerCapture?.(ev.pointerId)
  painting = true
  eraseMode = ev.button === 2 // clic droit = gomme forcée
  lastPanelIndex = -1
  handlePointer(ev)
}
function onPointerMove(ev: PointerEvent) {
  if (!props.drawable) return
  if (painting) handlePointer(ev)
}
function onPointerUp() {
  if (!props.drawable) return
  painting = false
  eraseMode = false
  lastPanelIndex = -1
  scheduleFlush()
}

// ---------- Commandes exposées ----------
function clearAll() {
  if ((frame as any).setAll) (frame as any).setAllBlack()
  else frame.data.forEach(e => (e.color = [0, 0, 0]))
  redrawFromStore()
}
function fillAll() {
  const rgb = hexToRgb(props.selectedHex)
  if ((frame as any).setAll) (frame as any).setAll(rgb)
  else frame.data.forEach(e => (e.color = [...rgb]))
  redrawFromStore()
}
function redraw() {
  redrawFromStore()
}

// Expose rebuildLayout for parent-triggered rebuilds as well
let autoTimer: number | null = null
function startAutoRebuild(intervalMs = 1000) {
  if (autoTimer != null) clearInterval(autoTimer)
  autoTimer = window.setInterval(() => {
    rebuildLayout()
  }, intervalMs)
}
function stopAutoRebuild() {
  if (autoTimer != null) {
    clearInterval(autoTimer)
    autoTimer = null
  }
}

defineExpose({
  clearAll,
  fillAll,
  redraw,
  rebuildLayout,
  startAutoRebuild,
  stopAutoRebuild,
})

// ---------- Lifecycle ----------
onMounted(() => {
  ctx = canvas.value!.getContext('2d')!
  imgData = new ImageData(size, size)
  buf = imgData.data
  redrawFromStore()
})
onBeforeUnmount(() => {
  if (rafId != null) cancelAnimationFrame(rafId)
  stopAutoRebuild()
})
</script>
