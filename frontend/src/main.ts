import { createApp } from "vue";
import { createRouter, createWebHashHistory } from "vue-router";
import App from "./App.vue";
import Workspace from "./Workspace.vue";
import "./style.css";
const router = createRouter({
  history: createWebHashHistory(),
  routes: [{ path: "/:section?", component: Workspace }],
});
createApp(App).use(router).mount("#app");
