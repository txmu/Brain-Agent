<template>
  <div>
    <h1>Settings</h1>
    <div class="card">
      <h2>Add New Server</h2>
      <form @submit.prevent="addNewServer">
        <input v-model="newServer.name" placeholder="Server Name (e.g., PVE Host)" required />
        <input v-model="newServer.url" placeholder="URL (e.g., http://1.2.3.4:9090)" required />
        <textarea v-model="newServer.token" placeholder="API Token" rows="3" required></textarea>
        <button type="submit">Add Server</button>
      </form>
    </div>

    <div class="card">
      <h2>Managed Servers</h2>
      <div v-if="serverStore.servers.length === 0">No servers configured yet.</div>
      <ul class="server-list" v-else>
        <li v-for="server in serverStore.servers" :key="server.id">
          <span>{{ server.name }} ({{ server.url }})</span>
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
const newServer = ref({ name: '', url: '', token: '' });

const addNewServer = () => {
  // Basic validation for URL format
  if (!newServer.value.url.startsWith('http')) {
      alert('URL must start with http:// or https://');
      return;
  }
  serverStore.addServer(newServer.value);
  newServer.value = { name: '', url: '', token: '' }; // Reset form
};
</script>

<style scoped>
.server-list {
  list-style: none;
  padding: 0;
}
.server-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  border-bottom: 1px solid var(--border-color);
}
.server-list li:last-child {
  border-bottom: none;
}
</style>
