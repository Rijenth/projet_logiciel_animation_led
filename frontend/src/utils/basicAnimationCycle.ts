import { types } from '@wailsjs/go/models'

export function basicAnimationCycle(
  store: {
    setAllBlue: () => void
    setAllWhite: () => void
    setAllRed: () => void
    getData: () => types.EHubEntity[]
  },
  callBack?: () => void | Promise<void>,
  intervalMs = 1000
): () => void {
  const steps = [
    () => store.setAllBlue(),
    () => store.setAllWhite(),
    () => store.setAllRed(),
  ]
  let index = 0

  const run = async () => {
    steps[index]()
    index = (index + 1) % steps.length
    if (callBack) await callBack()
  }

  void run()
  const id = setInterval(() => void run(), intervalMs)

  return () => clearInterval(id)
}
