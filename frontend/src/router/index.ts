import { createRouter, createWebHashHistory } from "vue-router";
import LLMHtmlView from "@/views/LLMHtmlView.vue";
import ReadListView from "@/views/ReadListView.vue";
import LLMReportView from "@/views/LLMReportView.vue";
import ChatView from "@/views/ChatView.vue";
import PromptView from "@/views/PromptView.vue";
import TemplateView from "@/views/TemplateView.vue";

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: "/",
      name: "read_list",
      component: ReadListView,
    },
    {
      path: "/read_list",
      redirect: "/",
    },
    {
      path: "/llm_html/:id?",
      name: "llm_html",
      component: LLMHtmlView,
    },
    {
      path: "/llm_report",
      name: "llm_report",
      component: LLMReportView,
    },
    {
      path: "/chat",
      name: "chat",
      component: ChatView,
    },
    {
      path: "/prompt",
      name: "prompt",
      component: PromptView,
    },
    {
      path: "/template",
      name: "template",
      component: TemplateView,
    },
  ],
});

export default router;
