<template>
  <div class="flex flex-wrap p-2 items-center justify-between gap-3">
    <!-- Nom du fichier -->
    <div class="text-xs text-slate-600 truncate max-w-[60%]">
      <div>
        <span class="font-medium">Fichier d'animation :</span>
        <p
          class="ml-2"
          :class="
            internalFilename !== 'non renseigné'
              ? 'text-green-600'
              : 'text-red-600'
          "
        >
          {{ internalFilename }}
        </p>
      </div>
      <div v-if="play_mode" class="mt-1">
        <span class="font-medium">Fichier sonore :</span>
        <p
          class="ml-2"
          :class="
            audioFilename !== 'non renseigné'
              ? 'text-green-600'
              : 'text-red-600'
          "
        >
          {{ audioFilename }}
        </p>
      </div>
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

      <!-- Groupe empilé: Charger animation + Charger fond sonore -->
      <div class="flex flex-col gap-2 items-stretch">
        <button
          type="button"
          class="px-4 py-1.5 text-sm rounded-md bg-slate-100 text-slate-700 hover:bg-slate-200 transition"
          @click="triggerOpen"
        >
          Charger une animation
        </button>
        <button
          v-if="play_mode"
          type="button"
          class="px-4 py-1.5 text-sm rounded-md bg-slate-100 text-slate-700 hover:bg-slate-200 transition"
          @click="triggerOpenAudio"
        >
          Charger un fond sonore
        </button>
      </div>

      <button
        v-if="!play_mode && internalFilename !== 'non renseigné'"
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
    <input
      ref="audioInput"
      type="file"
      accept="audio/*"
      class="hidden"
      @change="handleAudioFileChange"
    />
    <!-- Boutons bas: effacer audio / animation -->
    <div v-if="play_mode" class="w-full flex justify-end gap-2 mt-3">
      <button
        type="button"
        class="px-4 py-1.5 text-sm rounded-md bg-slate-50 text-slate-700 hover:bg-slate-100 disabled:opacity-50 transition"
        :disabled="audioFilename === 'non renseigné'"
        @click="clearAudio"
      >
        Réinitialiser le fond sonore
      </button>
      <button
        type="button"
        class="px-4 py-1.5 text-sm rounded-md bg-slate-50 text-slate-700 hover:bg-slate-100 disabled:opacity-50 transition"
        :disabled="internalFilename === 'non renseigné'"
        @click="clearAnimation"
      >
        Réinitialiser l'animation
      </button>
    </div>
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
const audioInput = ref<HTMLInputElement | null>(null)
const saving = ref(false)

// Gestion du nom de fichier local si aucun v-model:filename fourni par le parent
const internalFilename = ref('non renseigné')

function setFilename(v: string) {
  internalFilename.value = v
}

function resetCanvasLayout() {
  frameStore.setAllBlack()
  emit('rebuild-layout')
}

/** Nouvelle animation : reset blanc + MAJ mode + nom */
function handleNew() {
  timeline.value = {}
  saveIndex.value = 0
  // Pas de fichier présent tant que rien n’a été chargé
  setFilename('animation.json')
  emit('update:mode', 'new')
  resetCanvasLayout()
}

/** Ouvre le sélecteur de fichier */
function triggerOpen() {
  fileInput.value?.click()
}

/** Ouvre le sélecteur de fichier audio */
function triggerOpenAudio() {
  audioInput.value?.click()
}

/** Sauvegarde via Wails */
async function handleSave() {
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
  } catch (e) {
    console.error(e)
    internalFilename.value = 'Échec sauvegarde'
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
      internalFilename.value = 'Format JSON inattendu'
      return
    }

    setFilename(file.name || 'animation.json')
    emit('update:mode', 'load')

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
    internalFilename.value = 'JSON invalide'
  }
}

// Gestion audio
const audioUrl = ref<string | null>(null)
const audio = ref<HTMLAudioElement | null>(null)
const isPlaying = ref(false)
const audioFilename = ref('non renseigné')

async function handleAudioFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return

  try {
    // Arrête et réinitialise l'audio précédent
    if (audio.value) {
      audio.value.pause()
      isPlaying.value = false
    }
    if (audioUrl.value) {
      URL.revokeObjectURL(audioUrl.value)
    }

    const url = URL.createObjectURL(file)
    audioUrl.value = url
    audio.value = new Audio(url)
    audio.value.onended = () => {
      isPlaying.value = false
    }
    audioFilename.value = file.name
  } catch (e) {
    console.error(e)
    audioFilename.value = 'Échec chargement audio'
  }
}

function startMusic() {
  if (!audio.value) return
  audio.value
    .play()
    .then(() => {
      isPlaying.value = true
    })
    .catch(err => {
      console.error(err)
      audioFilename.value = 'Lecture audio impossible'
    })
}

function stopMusic() {
  if (!audio.value) return
  audio.value.pause()
  audio.value.currentTime = 0
  isPlaying.value = false
}

function clearAudio() {
  try {
    if (audio.value) {
      audio.value.pause()
    }
    if (audioUrl.value) {
      URL.revokeObjectURL(audioUrl.value)
    }
  } catch (e) {
    console.error(e)
  }
  audio.value = null
  audioUrl.value = null
  audioFilename.value = 'non renseigné'
  isPlaying.value = false
}

function clearAnimation() {
  timeline.value = {}
  saveIndex.value = 0
  setFilename('non renseigné')
  emit('update:mode', 'select')
  resetCanvasLayout()
  emit('timeline-loaded', timeline.value)
}

defineExpose({ startMusic, stopMusic })
</script>
