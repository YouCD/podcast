import "./assets/base.css";

import { createApp, watch } from "vue";
import { createPinia } from "pinia";
import ElementPlus from "element-plus";
import zhCn from "element-plus/es/locale/lang/zh-cn";
import "element-plus/dist/index.css";
// 深色模式变量包：html.dark 时让 teleport 到 body 的弹层（下拉菜单、对话框等）跟随暗色主题
import "element-plus/theme-chalk/dark/css-vars.css";
import * as ElementPlusIconsVue from "@element-plus/icons-vue";

import App from "./App.vue";
import router from "./router";
import { useReadListStore } from "./stores/readList";
import "./assets/iconfont/iconfont.css";

//  语法高亮
import "highlight.js/styles/stackoverflow-light.css";
import hljs from "highlight.js/lib/core";
import markdown from "highlight.js/lib/languages/markdown";
import xml from "highlight.js/lib/languages/xml";
import hljsVuePlugin from "@highlightjs/vue-plugin";

hljs.registerLanguage("markdown", markdown);
hljs.registerLanguage("xml", xml);

const app = createApp(App);
const pinia = createPinia();

app.use(pinia);
app.use(router);
app.use(hljsVuePlugin);
app.use(ElementPlus, { locale: zhCn });

// 注册所有 Element Plus 图标组件
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component);
}

// 深色模式：跟随阅读列表主题（store.theme），同步 Element Plus 的 .dark 类
const readStore = useReadListStore(pinia);
watch(
  () => readStore.theme,
  (t) => {
    document.documentElement.classList.toggle("dark", t === "dark");
  },
  { immediate: true },
);

app.mount("#app");
