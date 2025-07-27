import { defineStore } from 'pinia'
import type { AnimationData } from '@/types/animation'
import type { types } from '@wailsjs/go/models'

export const useAnimationStore = defineStore('animation', {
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
