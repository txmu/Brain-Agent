<template>
  <div id="main-layout">
    <NavBar />
    <main>
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { onMounted } from 'vue';
import NavBar from './components/NavBar.vue';
import { useServerStore } from './stores/serverStore';

const serverStore = useServerStore();

// App启动时从localStorage加载服务器配置
onMounted(() => {
  serverStore.loadFromLocalStorage();
});
</script>

<style scoped>
#main-layout {
  display: flex;
  flex-direction: column;
}
main {
  padding-top: 80px; /* Navbar height */
}
</style>
