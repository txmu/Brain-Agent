<template>
  <div>
    <h1>Nodes (VMs & Containers)</h1>
    <div v-if="!serverStore.activeServer">
      <div class="card">Please select a server or <router-link to="/settings">add one</router-link>.</div>
    </div>
    <div v-else>
      <div v-if="nodesStore.loading" class="loading">Loading VM list...</div>
      <div v-if="nodesStore.error" class="error">{{ nodesStore.error }}</div>
      <div v-if="nodesStore.vms" class="card">
        <ul class="vm-list">
          <li v-for="vm in nodesStore.vms" :key="vm.vmid">
            <span class="status-indicator" :class="vm.status"></span>
            <span class="vm-name">{{ vm.vmid }} - {{ vm.name }}</span>
            <div class="vm-actions">
              <button @click="handleVmAction(vm.vmid, 'start')" :disabled="vm.status === 'running' || pendingActions.has(vm.vmid)">
                {{ pendingActions.has(vm.vmid) ? '...' : 'Start' }}
              </button>
              <button @click="handleVmAction(vm.vmid, 'stop')" :disabled="vm.status !== 'running' || pendingActions.has(vm.vmid)">
                 {{ pendingActions.has(vm.vmid) ? '...' : 'Stop' }}
              </button>
            </div>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue';
import { useServerStore } from '../stores/serverStore';
import { useNodesStore } from '../stores/nodesStore';
import { controlPveVm } from '../services/api';
import { storeToRefs } from 'pinia';

const serverStore = useServerStore();
const nodesStore = useNodesStore();
const { activeServer } = storeToRefs(serverStore);

// This set will hold the VMIDs of actions that are in progress
const pendingActions = ref(new Set());

const handleVmAction = async (vmid, action) => {
    if (!serverStore.activeServer) return;
    
    pendingActions.value.add(vmid); // Disable button immediately
    try {
        // We still send the command via REST API
        await controlPveVm(serverStore.activeServer, vmid, action);
        // NO NEED to refetch. We now wait for the event to update the state.
    } catch(e) {
        alert(`Action failed: ${e.message}`);
        pendingActions.value.delete(vmid); // Re-enable button on failure
    }
}

// Watch for changes in the VM list (driven by events) to clear pending state
watch(() => nodesStore.vms, (newVms, oldVms) => {
    if (!oldVms || oldVms.length === 0) return;
    
    // Create a map for quick lookup of old statuses
    const oldStatusMap = new Map(oldVms.map(vm => [vm.vmid, vm.status]));

    for (const newVm of newVms) {
        if (pendingActions.value.has(newVm.vmid)) {
            const oldStatus = oldStatusMap.get(newVm.vmid);
            // If the status has changed, the action is complete
            if (oldStatus !== newVm.status) {
                pendingActions.value.delete(newVm.vmid);
            }
        }
    }
}, { deep: true });

onMounted(() => {
    nodesStore.fetchNodes();
});

// Watch for active server changes to re-fetch the initial list
watch(activeServer, () => {
    nodesStore.fetchNodes();
    pendingActions.value.clear(); // Clear pending actions when switching servers
});
</script>

<style scoped>
/* Styles remain the same, but you might want to style the disabled button */
button:disabled {
  background-color: #555;
  cursor: not-allowed;
}
.vm-list { list-style: none; padding: 0; }
.vm-list li { display: flex; align-items: center; padding: 15px; border-bottom: 1px solid var(--border-color); }
.status-indicator { width: 10px; height: 10px; border-radius: 50%; margin-right: 15px; background-color: #555; }
.status-indicator.running { background-color: var(--primary-color); }
.vm-name { flex-grow: 1; }
.vm-actions button { margin-left: 10px; }
</style>
