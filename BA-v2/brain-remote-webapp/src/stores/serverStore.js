import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useServerStore = defineStore('servers', () => {
  // State
  const servers = ref([])
  const activeServerId = ref(null)

  // Getters
  const activeServer = computed(() => {
    return servers.value.find(s => s.id === activeServerId.value) || null
  })

  // Actions
  function _saveToLocalStorage() {
    localStorage.setItem('brain-servers', JSON.stringify(servers.value))
    localStorage.setItem('brain-active-server-id', activeServerId.value)
  }

  function loadFromLocalStorage() {
    const savedServers = localStorage.getItem('brain-servers')
    if (savedServers) {
      servers.value = JSON.parse(savedServers)
    }
    const savedActiveId = localStorage.getItem('brain-active-server-id')
    if (savedActiveId && servers.value.some(s => s.id === savedActiveId)) {
      activeServerId.value = savedActiveId
    } else if (servers.value.length > 0) {
      activeServerId.value = servers.value[0].id
    }
  }

  function addServer(serverData) {
    // Ensure websocketUrl exists on the object
    const newServer = { ...serverData, id: Date.now().toString(), websocketUrl: serverData.websocketUrl || '' }
    servers.value.push(newServer)
    if (!activeServerId.value) {
        activeServerId.value = newServer.id
    }
    _saveToLocalStorage()
  }

  function deleteServer(serverId) {
    servers.value = servers.value.filter(s => s.id !== serverId)
    if (activeServerId.value === serverId) {
      activeServerId.value = servers.value.length > 0 ? servers.value[0].id : null
    }
    _saveToLocalStorage()
  }
  
  function setActiveServer(serverId) {
    activeServerId.value = serverId
    _saveToLocalStorage()
  }

  return { servers, activeServerId, activeServer, loadFromLocalStorage, addServer, deleteServer, setActiveServer }
})
