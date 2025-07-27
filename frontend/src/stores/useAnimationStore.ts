import { defineStore } from 'pinia'
import type { AnimationData } from '@/types/animation'
import type { types } from '@wailsjs/go/models'

export const useAnimationStore = defineStore('animation', {
  state: () => ({
    data: {
      header: 'eHuB',
      type: 2,
      entities: [],
    } as AnimationData,
  }),

  actions: {
    getEntities() {
      return this.data.entities
    },
    setEntities(entities: types.EHubEntity[]) {
      this.data.entities = entities
    },
    clearEntities() {
      this.data.entities = []
    },
  },
})
