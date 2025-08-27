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
    setData(entities: types.EHubEntity[]) {
      this.data = entities
      this.byId.clear()
      for (const e of entities) {
        this.byId.set(e.id, e)
      }
    },
    setLedColor(ledID: number, color: { r: number; g: number; b: number }) {
      const led = this.byId.get(ledID)
      if (!led) return
      led.color = [color.r, color.g, color.b]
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
