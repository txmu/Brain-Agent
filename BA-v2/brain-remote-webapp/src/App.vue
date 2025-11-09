<template>
  <div id="main-layout">
    <NavBar />
    <main>
      <router-view />
    </main>
    <!-- We can add a notification component here later -->
  </div>
</template>

<script setup>
import { onMounted, watch } from 'vue';
import NavBar from './components/NavBar.vue';
import { useServerStore } from './stores/serverStore';
import { useNodesStore } from './stores/nodesStore';
import { eventBus } from './services/eventBus';
import { storeToRefs } from 'pinia';

console.log("App.vue: Component setup is running.");

const serverStore = useServerStore();
const nodesStore = useNodesStore();
const { activeServer } = storeToRefs(serverStore);

// Function to handle connection logic
const manageEventBusConnection = () => {
  console.log("App.vue: Managing event bus connection...");
  if (activeServer.value && activeServer.value.websocketUrl) {
    eventBus.connect(activeServer.value.websocketUrl);
  } else {
    eventBus.disconnect();
  }
};

onMounted(() => {
  console.log("App.vue: Component has been mounted.");
  serverStore.loadFromLocalStorage();
  // Initialize the connection when the app loads
  manageEventBusConnection();
  // Initialize subscriptions for all stores that need them
  nodesStore.initializeSubscription();
});

// Watch for changes in the active server and reconnect the event bus
watch(activeServer, () => {
  manageEventBusConnection();
  // When server changes, we must re-fetch the data via REST API
  nodesStore.fetchNodes();
});
</script>

<style scoped>
#main-layout {
  display: flex;
  flex-direction: column;
}
main {
  padding-top: 80px;
}
</style>
