<template>
  <div>
    <h1>Dashboard</h1>
    <div v-if="!activeServer">
      <div class="card">Please select a server or <router-link to="/settings">add one</router-link>.</div>
    </div>
    <div v-else>
      <div v-if="loading" class="loading">Loading dashboard data...</div>
      <div v-if="error" class="error">{{ error }}</div>
      <div v-if="info && metrics" class="grid-container">
        <div class="card">
          <h2>System Info</h2>
          <p><strong>Hostname:</strong> {{ info.hostname }}</p>
          <p><strong>OS:</strong> {{ info.os }}</p>
        </div>
        <div class="card">
          <h2>Live Metrics</h2>
          <p><strong>CPU Usage:</strong> {{ (metrics.cpuUsage * 100).toFixed(1) }}%</p>
          <p><strong>Memory Usage:</strong> {{ (metrics.memUsage * 100).toFixed(1) }}%</p>
          <p><strong>Disk Usage:</strong> {{ (metrics.diskUsage * 100).toFixed(1) }}%</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue';
import { useServerStore } from '../stores/serverStore';
import { getSystemInfo, getSystemMetrics } from '../services/api';
import { storeToRefs } from 'pinia';

const serverStore = useServerStore();
const { activeServer } = storeToRefs(serverStore);

const loading = ref(false);
const error = ref(null);
const info = ref(null);
const metrics = ref(null);
let intervalId = null;

const fetchData = async () => {
  if (!activeServer.value) return;

  loading.value = true;
  error.value = null;
  
  try {
    const [infoData, metricsData] = await Promise.all([
      getSystemInfo(activeServer.value),
      getSystemMetrics(activeServer.value)
    ]);
    info.value = infoData;
    metrics.value = metricsData;
  } catch (e) {
    error.value = e.message;
  } finally {
    loading.value = false;
  }
};

const startPolling = () => {
    stopPolling();
    if (activeServer.value) {
        // Poll metrics every 3 seconds
        intervalId = setInterval(async () => {
            try {
                metrics.value = await getSystemMetrics(activeServer.value);
            } catch (e) {
                error.value = `Failed to update metrics: ${e.message}`;
                stopPolling();
            }
        }, 3000);
    }
}

const stopPolling = () => {
    if (intervalId) {
        clearInterval(intervalId);
        intervalId = null;
    }
}

// Fetch data when component mounts and when the active server changes
onMounted(() => {
    fetchData();
    startPolling();
});

watch(activeServer, () => {
    fetchData();
    startPolling();
});

</script>

<style scoped>
.grid-container {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 1rem;
}
</style>
