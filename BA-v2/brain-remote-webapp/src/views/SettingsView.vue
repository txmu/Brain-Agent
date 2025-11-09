<template>
  <div>
    <h1>Settings</h1>
    <div class="card">
      <h2>Add New Server</h2>
      <form @submit.prevent="addNewServer">
        <input v-model="newServer.name" placeholder="Server Name (e.g., PVE Host)" required />
        <input v-model="newServer.url" placeholder="REST API URL (e.g., http://10.147.17.10:9090)" required />
        <!-- 新增 WebSocket URL 输入框 -->
        <input v-model="newServer.websocketUrl" placeholder="NATS WebSocket URL (e.g., ws://10.147.17.10:8222)" />
        <textarea v-model="newServer.token" placeholder="API Token" rows="3" required></textarea>
        <button type="submit">Add Server</button>
      </form>
    </div>

    <div class="card">
      <h2>Managed Servers</h2>
      <div v-if="serverStore.servers.length === 0">No servers configured yet.</div>
      <ul class="server-list" velse>
        <li v-for="server in serverStore.servers" :key="server.id">
          <div>
            <strong>{{ server.name }}</strong>
            <small>{{ server.url }}</small>
            <small v-if="server.websocketUrl">{{ server.websocketUrl }}</small>
          </div>
          <button @click="serverStore.deleteServer(server.id)">Delete</button>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue';
import { useServerStore } from '../stores/serverStore';

const serverStore = useServerStore();
const newServer = ref({ name: '', url: '', websocketUrl: '', token: '' });

const addNewServer = () => {
  if (!newServer.value.url.startsWith('http')) {
      alert('REST API URL must start with http:// or https://');
      return;
  }
  if (newServer.value.websocketUrl && !newServer.value.websocketUrl.startsWith('ws')) {
    alert('NATS WebSocket URL must start with ws:// or wss://');
    return;
  }

  serverStore.addServer(newServer.value);
  newServer.value = { name: '', url: '', websocketUrl: '', token: '' };
};
</script>

<style scoped>
.server-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  border-bottom: 1px solid var(--border-color);
}
.server-list li div {
  display: flex;
  flex-direction: column;
}
small {
  color: #888;
  font-size: 0.8em;
}
</style>
