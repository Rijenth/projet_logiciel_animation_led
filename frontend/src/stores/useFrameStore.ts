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
    clear() {
      this.data = []
    },
  },
})
