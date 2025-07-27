import { defineStore } from 'pinia'

export const useConfigurationStore = defineStore('configuration', {
  state: () => ({
    data: {} as Record<string, any>,
    message: '',
  }),
  actions: {
    getData() {
      return this.data
    },
    setData(json: Record<string, any>) {
      this.data = json
    },
    setMessage(msg: string) {
      this.message = msg
    },
    clear() {
      this.data = {}
      this.message = ''
    },
  },
})
