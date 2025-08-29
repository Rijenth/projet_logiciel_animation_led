<template>
  <div class="flex flex-wrap items-center justify-between gap-3">
    <!-- Groupe de boutons -->
    <div class="inline-flex rounded-md overflow-hidden border border-slate-300">
      <button
        type="button"
        :class="buttonClass('new')"
        @click="emit('update:modelValue', 'new')"
      >
        Nouvelle animation
      </button>
      <button
        type="button"
        :class="buttonClass('load')"
        @click="emit('update:modelValue', 'load')"
      >
        Charger une animation
      </button>
    </div>

    <!-- Indication du mode actuel -->
    <div class="text-xs text-slate-600">
      <span class="font-medium">Mode :</span>
      <span>
        {{
          modelValue === 'new'
            ? 'Nouvelle animation'
            : modelValue === 'load'
              ? 'Chargement'
              : 'Sélection'
        }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  modelValue: 'select' | 'new' | 'load'
}>()

const emit = defineEmits<{
  'update:modelValue': ['select' | 'new' | 'load']
}>()

function buttonClass(mode: 'new' | 'load') {
  const base = 'px-4 py-1.5 text-sm'
  const isActive = props.modelValue === mode
  return [
    base,
    isActive
      ? 'bg-slate-900 text-white'
      : 'bg-white text-slate-700 hover:bg-slate-50',
  ].join(' ')
}
</script>
