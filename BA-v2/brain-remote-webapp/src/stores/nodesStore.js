// src/stores/nodesStore.js

import { defineStore } from 'pinia';
import { ref } from 'vue';
import { getPveVms } from '../services/api';
import { eventBus } from '../services/eventBus';
import { useServerStore } from './serverStore';

export const useNodesStore = defineStore('nodes', () => {
  const vms = ref([]);
  const loading = ref(false);
  const error = ref(null);

  // 不在这里调用 useServerStore()

  async function fetchNodes() {
    // [FIXED] 在 action 内部调用另一个 store
    const serverStore = useServerStore(); 
    if (!serverStore.activeServer) {
      vms.value = [];
      console.log("NodesStore: No active server, clearing nodes.");
      return;
    }
    
    console.log("NodesStore: Fetching nodes for server:", serverStore.activeServer.name);
    loading.value = true;
    error.value = null;
    try {
      vms.value = await getPveVms(serverStore.activeServer);
      console.log("NodesStore: Successfully fetched nodes.", vms.value.length);
    } catch (e) {
      error.value = e.message;
      console.error("NodesStore: Error fetching nodes:", e);
    } finally {
      loading.value = false;
    }
  }

  function handleVmStateChangeEvent(data) {
    console.log("NodesStore: Received VM state change event:", data);
    const vmToUpdate = vms.value.find(vm => vm.vmid === data.vmid);
    if (vmToUpdate) {
      vmToUpdate.status = data.status;
      console.log(`NodesStore: Updated VM ${data.vmid} status to ${data.status}`);
    } else {
      console.warn(`NodesStore: Received event for unknown VM ID ${data.vmid}`);
    }
  }

  function initializeSubscription() {
    console.log("NodesStore: Initializing event subscription for 'pve.vm.state.changed'");
    eventBus.subscribe('pve.vm.state.changed', handleVmStateChangeEvent);
  }

  return { vms, loading, error, fetchNodes, initializeSubscription };
});
