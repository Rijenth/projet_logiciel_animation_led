<template>
  <div class="p-4 bg-red-100 rounded text-blue-900 font-bold">
    <p>Resultat : {{ message }}</p>

    <button
      @click="sendMessage"
      class="mt-4 px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
    >
      Envoyer data vers Luminax router
    </button>
  </div>
</template>

<script setup lang="ts">
import { useAnimationStore } from '@/stores/useAnimationStore'
import { SendToLuminaxRouter } from '@wailsjs/go/main/App'
import { ref } from 'vue'

const animationStore = useAnimationStore()
const message = ref<string>('None')

const sendMessage = async () => {
  try {
    await SendToLuminaxRouter(animationStore.getData())
    message.value = 'Message envoyé !'
  } catch (err) {
    message.value = "Erreur lors de l'envoi du message"
  }
}
</script>
