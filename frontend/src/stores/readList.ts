import { defineStore } from "pinia";
import { ref } from "vue";

const LS_KEY = "readlist.v1";

export interface SavedView {
  name: string;
  filter: string;
  cat: string;
  sort: string;
  q: string;
}

/**
 * ReadListView 的本地偏好状态（只存本机，不上报后端）：
 * read/star/hidden 按条目 id，collapsed/order 按栏目名，
 * views 为保存的筛选组合，theme 明暗主题。
 */
export const useReadListStore = defineStore("readList", () => {
  const read = ref<Set<number>>(new Set());
  const star = ref<Set<number>>(new Set());
  const hidden = ref<Set<number>>(new Set());
  const collapsed = ref<Set<string>>(new Set());
  const order = ref<string[]>([]);
  const theme = ref<"light" | "dark">("light");
  const views = ref<SavedView[]>([]);

  try {
    const p = JSON.parse(localStorage.getItem(LS_KEY) || "null");
    if (p) {
      read.value = new Set(p.read || []);
      star.value = new Set(p.star || []);
      hidden.value = new Set(p.hidden || []);
      collapsed.value = new Set(p.collapsed || []);
      if (Array.isArray(p.order)) order.value = p.order;
      if (Array.isArray(p.views)) views.value = p.views;
      if (p.theme === "light" || p.theme === "dark") theme.value = p.theme;
    }
  } catch {
    /* 忽略损坏的本地数据 */
  }

  function persist() {
    try {
      localStorage.setItem(
        LS_KEY,
        JSON.stringify({
          read: [...read.value],
          star: [...star.value],
          hidden: [...hidden.value],
          collapsed: [...collapsed.value],
          order: order.value,
          views: views.value,
          theme: theme.value,
        }),
      );
    } catch {
      /* 存储满/隐私模式时静默失败 */
    }
  }

  function reset() {
    read.value = new Set();
    star.value = new Set();
    hidden.value = new Set();
    collapsed.value = new Set();
    order.value = [];
    views.value = [];
    persist();
  }

  return { read, star, hidden, collapsed, order, theme, views, persist, reset };
});

export default useReadListStore;
