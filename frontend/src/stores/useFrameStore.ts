import { defineStore } from 'pinia'
import type { types } from '@wailsjs/go/models'

export const useFrameStore = defineStore('frame', {
  state: () => ({
    data: [] as types.EHubEntity[],
  }),

  actions: {
    getData() {
      return this.data
    },
    setData(entities: types.EHubEntity[]) {
      this.data = entities
    },
    setAllBlack() {
      this.data.forEach(led => {
        led.color = [0, 0, 0]
      })
    },
    setAllBlue() {
      this.data.forEach(led => {
        led.color = [0, 0, 255]
      })
    },
    setAllWhite() {
      this.data.forEach(led => {
        led.color = [255, 255, 255]
      })
    },
    setAllRed() {
      this.data.forEach(led => {
        led.color = [255, 0, 0]
      })
    },
    clear() {
      this.data = []
    },
  },
})
