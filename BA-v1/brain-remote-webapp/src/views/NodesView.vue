<template>
  <div>
    <h1>Nodes (VMs & Containers)</h1>
    <div v-if="!activeServer">
      <div class="card">Please select a server or <router-link to="/settings">add one</router-link>.</div>
    </div>
    <div v-else>
      <div v-if="loading" class="loading">Loading VM list...</div>
      <div v-if="error" class="error">{{ error }}</div>
      <div v-if="vms" class="card">
        <ul class="vm-list">
          <li v-for="vm in vms" :key="vm.vmid">
            <span class="status-indicator" :class="vm.status"></span>
            <span class="vm-name">{{ vm.vmid }} - {{ vm.name }}</span>
            <div class="vm-actions">
              <button @click="handleVmAction(vm.vmid, 'start')" :disabled="vm.status === 'running'">Start</button>
              <button @click="handleVmAction(vm.vmid, 'stop')" :disabled="vm.status !== 'running'">Stop</button>
            </div>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue';
import { useServerStore } from '../stores/serverStore';
import { getPveVms, controlPveVm } from '../services/api';
import { storeToRefs } from 'pinia';

const serverStore = useServerStore();
const { activeServer } = storeToRefs(serverStore);

const loading = ref(false);
const error = ref(null);
const vms = ref(null);

const fetchData = async () => {
  if (!activeServer.value) return;

  loading.value = true;
  error.value = null;
  try {
    vms.value = await getPveVms(activeServer.value);
  } catch (e) {
    error.value = e.message;
  } finally {
    loading.value = false;
  }
};

const handleVmAction = async (vmid, action) => {
    try {
        const response = await controlPveVm(activeServer.value, vmid, action);
        alert(response.message);
        // Refresh the list after action
        fetchData();
    } catch(e) {
        alert(`Action failed: ${e.message}`);
    }
}

onMounted(fetchData);
watch(activeServer, fetchData);
</script>

<style scoped>
.vm-list {
  list-style: none;
  padding: 0;
}
.vm-list li {
  display: flex;
  align-items: center;
  padding: 15px;
  border-bottom: 1px solid var(--border-color);
}
.status-indicator {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  margin-right: 15px;
  background-color: #555; /* Default to stopped */
}
.status-indicator.running {
  background-color: var(--primary-color);
}
.vm-name {
  flex-grow: 1;
}
.vm-actions button {
  margin-left: 10px;
}
</style>
