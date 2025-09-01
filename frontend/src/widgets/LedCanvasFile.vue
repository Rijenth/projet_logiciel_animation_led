<template>
  <div class="flex flex-wrap p-2 items-center justify-between gap-3">
    <!-- Nom du fichier -->
    <div class="text-xs text-slate-600 truncate max-w-[60%]">
      <span class="font-medium">Fichier d'animation :</span>
      <span
        v-if="message"
        class="ml-2"
        :class="messageType === 'success' ? 'text-green-600' : 'text-red-600'"
      >
        {{ message }}
      </span>
    </div>

    <!-- Actions -->
    <div class="flex gap-2">
      <button
        v-if="!play_mode"
        type="button"
        class="px-4 py-1.5 text-sm rounded-md bg-slate-100 text-slate-700 hover:bg-slate-200 transition"
        @click="handleNew"
      >
        Nouvelle animation
      </button>

      <button
        type="button"
        class="px-4 py-1.5 text-sm rounded-md bg-slate-100 text-slate-700 hover:bg-slate-200 transition"
        @click="triggerOpen"
      >
        Charger une animation
      </button>

      <button
        v-if="internalFilename !== '' && !play_mode"
        type="button"
        class="px-4 py-1.5 text-sm rounded-md bg-slate-100 text-slate-700 hover:bg-slate-200 disabled:opacity-50 transition"
        :disabled="saving"
        @click="handleSave"
      >
        {{ saving ? 'Sauvegarde…' : 'Sauvegarder' }}
      </button>
    </div>

    <!-- input fichier masqué -->
    <input
      ref="fileInput"
      type="file"
      accept=".json"
      class="hidden"
      @change="handleFileChange"
    />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { SaveJSONWithDialog } from '@wailsjs/go/main/App'
import { useFrameStore } from '@/stores/useFrameStore'

type BuilderMode = 'select' | 'new' | 'load'

const props = withDefaults(
  defineProps<{
    /** v-model:mode — synchronise le mode builder avec le parent */
    mode: BuilderMode
    play_mode?: boolean
  }>(),
  {
    play_mode: false,
  }
)

const emit = defineEmits<{
  /** v-model updater */
  (e: 'update:mode', v: BuilderMode): void
  /** Demande au parent de relancer un rebuild du layout du canvas */
  (e: 'rebuild-layout'): void
  /** Informe le parent que la timeline a été chargée */
  (e: 'timeline-loaded', v: Record<string, any[]>): void
}>()

// Timeline locale: chaque sauvegarde ajoute un index -> tableau d'entités actives
// Exemple de structure: { "0": [...], "1": [...], ... }
const timeline = ref<Record<string, any[]>>({})
const saveIndex = ref(0)
const frameStore = useFrameStore()

const fileInput = ref<HTMLInputElement | null>(null)
const saving = ref(false)
const message = ref('')
const messageType = ref<'success' | 'error' | ''>('')

// Gestion du nom de fichier local si aucun v-model:filename fourni par le parent
const internalFilename = ref('')

function setFilename(v: string) {
  internalFilename.value = v
}

function clearMessage() {
  message.value = ''
  messageType.value = ''
}

function setSuccess(msg: string) {
  message.value = msg
  messageType.value = 'success'
}

function setError(msg: string) {
  message.value = msg
  messageType.value = 'error'
}

function resetCanvasLayout() {
  frameStore.setAllBlack()
  emit('rebuild-layout')
}

/** Nouvelle animation : reset blanc + MAJ mode + nom */
function handleNew() {
  clearMessage()
  timeline.value = {}
  saveIndex.value = 0
  // Pas de fichier présent tant que rien n’a été chargé
  setFilename('animation.json')
  setSuccess('animation.json')
  emit('update:mode', 'new')
  resetCanvasLayout()
}

/** Ouvre le sélecteur de fichier */
function triggerOpen() {
  clearMessage()
  fileInput.value?.click()
}

/** Sauvegarde via Wails */
async function handleSave() {
  clearMessage()
  try {
    saving.value = true
    // Snapshot profond pour éviter les références vers les objets du store
    const current = frameStore.getActiveLeds().map(e => ({
      id: e.id,
      color:
        Array.isArray(e.color) && e.color.length === 3
          ? [...e.color]
          : [0, 0, 0],
    }))
    timeline.value[String(saveIndex.value)] = current as any
    saveIndex.value += 1

    const filename = internalFilename.value || undefined
    // Sauvegarde un objet clé numérique -> tableau (pas de clé "data")
    await SaveJSONWithDialog({ data: timeline.value as any, filename })
    setSuccess('Sauvegardé')
  } catch (e) {
    console.error(e)
    setError('Échec sauvegarde')
  } finally {
    saving.value = false
  }
}

/** Lecture du .json et injection dans le store */
async function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = '' // reset pour pouvoir re-sélectionner le même fichier plus tard
  if (!file) return

  clearMessage()
  try {
    const text = await file.text()
    const json = JSON.parse(text)
    // Supporte deux formats:
    // - objet { "0": [...], "1": [...] }
    // - tableau simple (converti en { "0": [...] })
    if (Array.isArray(json)) {
      timeline.value = { '0': json }
      saveIndex.value = 1
    } else if (json && typeof json === 'object') {
      timeline.value = json as Record<string, any[]>
      // Calcule le prochain index numérique disponible
      const keys = Object.keys(timeline.value)
      const maxIdx = keys
        .map(k => parseInt(k, 10))
        .filter(n => Number.isFinite(n))
        .reduce((a, b) => Math.max(a, b), -1)
      saveIndex.value = Math.max(0, maxIdx + 1)
    } else {
      setError('Format JSON inattendu')
      return
    }

    setFilename(file.name || 'animation.json')
    emit('update:mode', 'load')
    setSuccess(file.name)

    // Applique le premier index disponible si non vide
    const keys = Object.keys(timeline.value)
    const numericKeys = keys
      .map(k => parseInt(k, 10))
      .filter(n => Number.isFinite(n))
      .sort((a, b) => a - b)
    if (numericKeys.length > 0) {
      const firstIdx = numericKeys[0]
      const frame = timeline.value[String(firstIdx)]
      if (Array.isArray(frame) && frame.length > 0) {
        frameStore.setActiveLeds(frame)
        emit('rebuild-layout')
      }
    }
    // Notifie le parent de la timeline complète chargée
    emit('timeline-loaded', timeline.value)
  } catch (e) {
    console.error(e)
    setError('JSON invalide')
  }
}
</script>
