import { defineStore } from 'pinia'
import type { types } from '@wailsjs/go/models'

export const useFrameStore = defineStore('frame', {
  state: () => ({
    data: [] as types.EHubEntity[],
    byId: new Map<number, types.EHubEntity>(),
  }),

  actions: {
    getData() {
      return this.data
    },
    getActiveLeds() {
      return this.data.filter(
        (led: types.EHubEntity) =>
          !(
            led.color?.[0] === 0 &&
            led.color?.[1] === 0 &&
            led.color?.[2] === 0
          )
      )
    },
    setData(entities: types.EHubEntity[]) {
      this.data = entities
      this.byId.clear()
      for (const e of entities) {
        this.byId.set(e.id, e)
      }
    },
    setActiveLeds(entities: types.EHubEntity[]) {
      // Capture des couleurs AVANT d'effacer, pour éviter les effets de référence partagée
      const patches: Array<[number, [number, number, number]]> = []
      for (const e of entities) {
        const id = (e as types.EHubEntity).id
        const c = (e as types.EHubEntity).color
        const rgb: [number, number, number] =
          Array.isArray(c) && c.length === 3 ? [c[0], c[1], c[2]] : [0, 0, 0]
        patches.push([id, rgb])
      }

      this.setAllBlack()
      for (const [id, rgb] of patches) {
        const target = this.byId.get(id)
        if (target) target.color = [...rgb]
      }
    },
    setMany(patches: Array<[number, [number, number, number] | null]>) {
      this.$patch(() => {
        for (const [id, rgb] of patches) {
          const e = this.byId.get(id)
          if (!e) continue
          e.color = rgb ? [...rgb] : [0, 0, 0]
        }
      })
    },
    setAll(color: [number, number, number]) {
      this.$patch(() => {
        this.data.forEach(led => {
          led.color = [...color]
        })
      })
    },
    setAllBlack() {
      this.setAll([0, 0, 0])
    },
    setAllBlue() {
      this.setAll([0, 0, 255])
    },
    setAllWhite() {
      this.setAll([255, 255, 255])
    },
    setAllRed() {
      this.setAll([255, 0, 0])
    },
    clear() {
      this.data = []
    },
  },
})
