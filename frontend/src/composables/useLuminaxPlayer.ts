import { ref, onBeforeUnmount, computed } from 'vue'

export type PlayerStatus = 'lecture' | 'pause' | 'arrêt'

export interface UseLuminaxPlayerOptions<TFrameStore> {
  /** Store frame avec au moins getData(), setAllBlack(), éventuellement setAll() */
  frameStore: TFrameStore
  /** Fonction d’envoi des données (ex: SendToLuminaxRouter) */
  send: (payload: any) => Promise<any> | any
  /** Période d’envoi en ms (par défaut 1000) */
  intervalMs?: number
  /**
   * Optionnel : fonction de cycle de test (ex: basicAnimationCycle)
   * Doit retourner une fonction clear() pour arrêter le test.
   * Signature: (frameStore, onTick, intervalMs) => () => void
   */
  testCycleFn?: (
    frameStore: TFrameStore,
    onTick: () => Promise<void> | void,
    intervalMs: number
  ) => () => void
}

export function useLuminaxPlayer<TFrameStore>({
  frameStore,
  send,
  intervalMs = 1000,
  testCycleFn,
}: UseLuminaxPlayerOptions<TFrameStore>) {
  const status = ref<PlayerStatus>('arrêt')
  const currentInterval = ref<null | number>(null)
  const clearTest = ref<null | (() => void)>(null)
  const inFlight = ref(false)

  const isPlaying = computed(() => status.value === 'lecture')

  function stopAllIntervals() {
    if (currentInterval.value != null) {
      clearInterval(currentInterval.value)
      currentInterval.value = null
    }
    if (clearTest.value) {
      clearTest.value()
      clearTest.value = null
    }
  }

  async function safeSend() {
    // Anti chevauchement : si un tick est en cours, on saute ce tick
    if (inFlight.value) return
    try {
      inFlight.value = true
      await Promise.resolve(send((frameStore as any).getData()))
    } catch (e) {
      // on log seulement, on ne casse pas la boucle
      console.error('Erreur lors de l’envoi de la frame :', e)
    } finally {
      inFlight.value = false
    }
  }

  function play() {
    if (status.value === 'lecture') return
    stopAllIntervals()
    status.value = 'lecture'
    currentInterval.value = window.setInterval(() => {
      void safeSend()
    }, intervalMs)
  }

  function pause() {
    status.value = 'pause'
    stopAllIntervals()
  }

  async function stop() {
    status.value = 'arrêt'
    stopAllIntervals()
    try {
      ;(frameStore as any).setAllBlack?.()
      await Promise.resolve(send((frameStore as any).getData()))
    } catch (e) {
      console.error('Erreur lors de l’envoi de la frame (stop) :', e)
    }
  }

  function startTest(customIntervalMs?: number) {
    if (!testCycleFn) {
      console.warn('Aucun testCycleFn fourni à useLuminaxPlayer')
      return
    }
    if (status.value === 'lecture') return
    stopAllIntervals()
    status.value = 'lecture'
    clearTest.value = testCycleFn(
      frameStore,
      () => Promise.resolve(send((frameStore as any).getData())),
      customIntervalMs ?? intervalMs
    )
  }

  function setIntervalMs(ms: number) {
    intervalMs = ms
    // si on est en lecture, on redémarre pour prendre en compte la nouvelle période
    if (status.value === 'lecture' && currentInterval.value != null) {
      play()
    }
  }

  onBeforeUnmount(() => {
    stopAllIntervals()
  })

  return {
    // état
    status,
    isPlaying,
    inFlight,
    // commandes
    play,
    pause,
    stop,
    startTest,
    setIntervalMs,
    // interne si besoin
    stopAllIntervals,
  }
}
