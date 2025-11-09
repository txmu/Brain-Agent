<template>
  <nav class="navbar">
    <div class="nav-links">
      <router-link to="/">Dashboard</router-link>
      <router-link to="/nodes">Nodes</router-link>
      <router-link to="/playbooks">Playbooks</router-link>
      <router-link to="/settings">Settings</router-link>
    </div>
    <div class="server-selector">
      <select v-if="serverStore.servers.length > 0" :value="serverStore.activeServerId" @change="onServerChange">
        <option v-for="server in serverStore.servers" :key="server.id" :value="server.id">
          {{ server.name }}
        </option>
      </select>
      <span v-else>No Servers Configured</span>
    </div>
  </nav>
</template>

<script setup>
import { useServerStore } from '../stores/serverStore';

const serverStore = useServerStore();

const onServerChange = (event) => {
  serverStore.setActiveServer(event.target.value);
};
</script>

<style scoped>
.navbar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 60px;
  background-color: var(--card-bg);
  border-bottom: 1px solid var(--border-color);
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 2rem;
  z-index: 1000;
}
.nav-links a {
  color: var(--text-color);
  text-decoration: none;
  margin-right: 20px;
  font-weight: bold;
}
.nav-links a.router-link-exact-active {
  color: var(--primary-color);
}
.server-selector select {
  width: 200px;
}
</style>
