<template>
  <div>
    <h1>Playbooks</h1>
    <div v-if="!activeServer">
      <div class="card">Please select a server or <router-link to="/settings">add one</router-link>.</div>
    </div>
    <div v-else>
      <div v-if="loading" class="loading">Loading playbooks...</div>
      <div v-if="error" class="error">{{ error }}</div>
      <div v-if="playbooks" class="card">
        <ul class="playbook-list">
          <li v-for="playbook in playbooks" :key="playbook.id">
            <span>{{ playbook.name }}</span>
            <button @click="runPlaybook(playbook.id)">Execute</button>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue';
import { useServerStore } from '../stores/serverStore';
import { getPlaybooks, executePlaybook } from '../services/api';
import { storeToRefs } from 'pinia';

const serverStore = useServerStore();
const { activeServer } = storeToRefs(serverStore);

const loading = ref(false);
const error = ref(null);
const playbooks = ref(null);

const fetchData = async () => {
  if (!activeServer.value) return;

  loading.value = true;
  error.value = null;
  try {
    playbooks.value = await getPlaybooks(activeServer.value);
  } catch (e) {
    error.value = e.message;
  } finally {
    loading.value = false;
  }
};

const runPlaybook = async (playbookId) => {
    try {
        alert(`Executing playbook: ${playbookId}...`);
        const response = await executePlaybook(activeServer.value, playbookId);
        alert(`Success: ${response.message}`);
    } catch(e) {
        alert(`Execution failed: ${e.message}`);
    }
};

onMounted(fetchData);
watch(activeServer, fetchData);
</script>

<style scoped>
.playbook-list {
    list-style: none;
    padding: 0;
}
.playbook-list li {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 15px;
    border-bottom: 1px solid var(--border-color);
}
</style>
