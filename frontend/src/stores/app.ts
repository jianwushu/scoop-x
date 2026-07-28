import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  const loading = ref(false)
  const error = ref<string | null>(null)
  const scoopInstalled = ref(false)
  const scoopVersion = ref('')
  const currentRoute = ref('/')

  function setLoading(val: boolean) {
    loading.value = val
  }

  function setError(msg: string | null) {
    error.value = msg
  }

  function setCurrentRoute(route: string) {
    currentRoute.value = route
  }

  return {
    loading,
    error,
    scoopInstalled,
    scoopVersion,
    currentRoute,
    setLoading,
    setError,
    setCurrentRoute,
  }
})
