<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch, type CSSProperties } from "vue";
import { fetchDigest24h } from "@/api/rss.ts";
import router from "@/router";
import LoadingView2 from "@/components/LoadingView2.vue";
import useReadListStore from "@/stores/readList.ts";
import { useToast } from "@/composables/useToast.ts";
import {
  todayLabel as makeTodayLabel,
  catVars,
  toReadItem,
  type ReadItem,
} from "@/utils/readlist.ts";
import ReadHeader from "@/components/readlist/ReadHeader.vue";
import ReadToolbar from "@/components/readlist/ReadToolbar.vue";
import SectionCard from "@/components/readlist/SectionCard.vue";
import ReadFooter from "@/components/readlist/ReadFooter.vue";
import BulkBar from "@/components/readlist/BulkBar.vue";

const store = useReadListStore();
const { toast } = useToast();

/* ================= 数据 ================= */
const posts = ref<ReadItem[]>([]);
const loading = ref(true);
const loadError = ref(false);

async function loadList() {
  loading.value = true;
  loadError.value = false;
  try {
    const { cats, unread, read } = await fetchDigest24h();
    // 后端已读池（已打开过）并入本地已读集合
    for (const p of read) store.read.add(p.id);
    // 栏目顺序：保留用户自定义顺序，新栏目追加到末尾
    const kept = store.order.filter((c) => cats.includes(c));
    const added = cats.filter((c) => !kept.includes(c));
    if (kept.length + added.length !== store.order.length || added.length) {
      store.order = [...kept, ...added];
    }
    store.persist();
    const s = { read: store.read, star: store.star, hidden: store.hidden };
    posts.value = [...unread, ...read]
      .map((p) => toReadItem(p, s))
      .sort((a, b) => new Date(b.pubDate).getTime() - new Date(a.pubDate).getTime());
  } catch (e) {
    console.error("获取 24h 阅读列表失败:", e);
    loadError.value = true;
  } finally {
    loading.value = false;
  }
}

/* ================= 视图状态 ================= */
const state = ref({
  filter: "all" as string,
  cat: "all" as string,
  sort: "new" as string,
  q: "" as string,
  bulk: false,
});
const selected = ref<Set<number>>(new Set());
const expandedCats = ref<Record<string, boolean>>({});
const dragCat = ref("");
const dropCat = ref("");
const viewsOpen = ref(false);

/* ================= 栏目配色（六色槽循环） ================= */
const catChips = computed(() =>
  store.order
    .filter((c) => posts.value.some((p) => p.cat === c))
    .map((c) => ({
      name: c,
      n: posts.value.filter((p) => p.cat === c).length,
      vars: catVars(store.theme, c) as CSSProperties,
    })),
);

/* ================= 过滤 / 排序 ================= */
const previewOn = computed(() => state.value.filter !== "hidden");
const previewN = computed(() => (state.value.sort === "unread" ? 4 : 10));
const sections = computed(() => {
  const s = state.value;
  let list = posts.value.filter((p) =>
    s.filter === "unread"
      ? !p.isRead
      : s.filter === "read"
        ? p.isRead
        : s.filter === "star"
          ? p.isStarred
          : s.filter === "hidden"
            ? p.isHidden
            : true,
  );
  if (s.cat !== "all") list = list.filter((p) => p.cat === s.cat);
  const q = s.q.trim().toLowerCase();
  if (q)
    list = list.filter(
      (p) =>
        p.title.toLowerCase().includes(q) || (p.src || "").toLowerCase().includes(q),
    );
  if (s.sort === "old")
    list = [...list].sort(
      (a, b) => new Date(a.date).getTime() - new Date(b.date).getTime(),
    );
  else if (s.sort === "unread")
    list = [...list].sort((a, b) => Number(a.isRead) - Number(b.isRead));
  return store.order
    .filter((c) => list.some((p) => p.cat === c))
    .map((c) => {
      const itemsOf = list.filter((p) => p.cat === c);
      return {
        cat: c,
        vars: catVars(store.theme, c) as CSSProperties,
        count: itemsOf.length,
        items:
          previewOn.value && !expandedCats.value[c]
            ? itemsOf.slice(0, previewN.value)
            : itemsOf,
      };
    });
});
const totalVisible = computed(() => sections.value.reduce((a, s) => a + s.count, 0));
const readCount = computed(() =>
  posts.value.filter((p) => p.isRead).length,
);
const unreadPct = computed(() =>
  posts.value.length ? 1 - readCount.value / posts.value.length : 1,
);
const stats = computed(() => ({
  total: posts.value.length,
  read: posts.value.filter((p) => p.isRead).length,
  unread: posts.value.filter((p) => !p.isRead).length,
  star: posts.value.filter((p) => p.isStarred).length,
  hidden: posts.value.filter((p) => p.isHidden).length,
}));
const todayLabel = makeTodayLabel();

/* ================= 变更操作（本地持久化） ================= */
function rowClick(p: ReadItem) {
  if (!p.isRead) {
    store.read.add(p.id);
    p.isRead = true;
    store.persist();
  }
  window.open(p.link, "_blank");
}
function snapshot() {
  return { read: new Set(store.read), star: new Set(store.star), hidden: new Set(store.hidden) };
}
function restore(s: { read: Set<number>; star: Set<number>; hidden: Set<number> }) {
  store.read = s.read;
  store.star = s.star;
  store.hidden = s.hidden;
  posts.value.forEach((p) => {
    p.isRead = store.read.has(p.id);
    p.isStarred = store.star.has(p.id);
    p.isHidden = store.hidden.has(p.id);
  });
  store.persist();
}
function setRead(p: ReadItem, val: boolean, silent = false) {
  if (val) {
    store.read.add(p.id);
    p.isRead = true;
  } else {
    store.read.delete(p.id);
    p.isRead = false;
  }
  store.persist();
  if (!silent) toast(val ? "已标记为已读" : "已标记为未读", "撤销", () => setRead(p, !val, true));
}
function toggleStar(p: ReadItem) {
  const prev = p.isStarred;
  if (prev) {
    store.star.delete(p.id);
    p.isStarred = false;
  } else {
    store.star.add(p.id);
    p.isStarred = true;
    const btn = document.querySelector<HTMLElement>(
      ".row[data-id='" + p.id + "'] .abtn.star",
    );
    if (btn) {
      btn.classList.remove("bump");
      void btn.offsetWidth;
      btn.classList.add("bump");
    }
  }
  store.persist();
  toast(prev ? "已取消收藏" : "已收藏", "撤销", () => toggleStar(p));
}
function hideItems(p: ReadItem | ReadItem[]) {
  const snap = snapshot();
  const arr = Array.isArray(p) ? p : [p];
  for (const x of arr) {
    store.hidden.add(x.id);
    x.isHidden = true;
  }
  store.persist();
  if (state.value.filter === "hidden")
    for (const x of arr) {
      store.hidden.delete(x.id);
      x.isHidden = false;
    }
  else if (selected.value.size) {
    selected.value = new Set(
      [...selected.value].filter((id) => !arr.some((x) => x.id === id)),
    );
  }
  const n = arr.length;
  toast("已隐藏 " + n + " 条", "撤销", () => restore(snap));
}
function markAllRead() {
  const snap = snapshot();
  const n = posts.value.filter((p) => !p.isRead).length;
  if (!n) {
    toast("没有未读文章");
    return;
  }
  posts.value.forEach((p) => {
    store.read.add(p.id);
    p.isRead = true;
  });
  store.persist();
  toast("已将 " + n + " 条全部标为已读", "撤销", () => restore(snap));
}
function bulkAll() {
  selected.value = new Set(
    sections.value.flatMap((s) => s.items.map((p) => p.id)),
  );
}
function bulkAction(kind: string) {
  const sel = posts.value.filter((p) => selected.value.has(p.id));
  if (!sel.length) return;
  const snap = snapshot();
  if (kind === "read") {
    sel.forEach((p) => {
      store.read.add(p.id);
      p.isRead = true;
    });
    toast("已将 " + sel.length + " 条标为已读", "撤销", () => restore(snap));
  } else if (kind === "star") {
    sel.forEach((p) => {
      store.star.add(p.id);
      p.isStarred = true;
    });
    toast("已收藏 " + sel.length + " 条", "撤销", () => restore(snap));
  } else if (kind === "hide") {
    hideItems(sel);
    return;
  }
  store.persist();
  selected.value = new Set();
}
function toggleBulk() {
  state.value.bulk = !state.value.bulk;
  if (!state.value.bulk) selected.value = new Set();
}
const resetArmed = ref(false);
let resetTimer: ReturnType<typeof setTimeout> | null = null;
function onReset() {
  if (!resetArmed.value) {
    resetArmed.value = true;
    resetTimer = setTimeout(() => (resetArmed.value = false), 3000);
    return;
  }
  if (resetTimer) clearTimeout(resetTimer);
  resetArmed.value = false;
  const snap = snapshot();
  store.read.clear();
  store.star.clear();
  store.hidden.clear();
  posts.value.forEach((p) => {
    p.isRead = false;
    p.isStarred = false;
    p.isHidden = false;
  });
  store.persist();
  toast("已重置全部阅读状态", "撤销", () => restore(snap));
}

/* ================= 栏目排序 / 折叠 ================= */
function moveCat(c: string, dir: -1 | 1) {
  const arr = [...store.order];
  const i = arr.indexOf(c);
  const j = i + dir;
  if (i < 0 || j < 0 || j >= arr.length) return;
  [arr[i], arr[j]] = [arr[j]!, arr[i]!];
  store.order = arr;
  store.persist();
}
function toggleCollapse(c: string) {
  if (store.collapsed.has(c)) store.collapsed.delete(c);
  else store.collapsed.add(c);
  store.persist();
}
function toggleExpand(c: string) {
  expandedCats.value[c] = !expandedCats.value[c];
}

/* ================= 拖拽排序 ================= */
function onDragStart(e: DragEvent, c: string) {
  dragCat.value = c;
  e.dataTransfer?.setData("text/plain", c);
  if (e.dataTransfer) e.dataTransfer.effectAllowed = "move";
}
function onDragOver(e: DragEvent, c: string) {
  e.preventDefault();
  if (dragCat.value && dragCat.value !== c) dropCat.value = c;
}
function onDragLeave(c: string) {
  if (dropCat.value === c) dropCat.value = "";
}
function onDrop(c: string) {
  if (!dragCat.value || dragCat.value === c) {
    dropCat.value = "";
    return;
  }
  const arr = store.order.filter((x) => x !== dragCat.value);
  const i = arr.indexOf(c);
  arr.splice(i < 0 ? arr.length : i, 0, dragCat.value);
  store.order = arr;
  store.persist();
  dragCat.value = "";
  dropCat.value = "";
}
function onDragEnd() {
  dragCat.value = "";
  dropCat.value = "";
}

/* ================= 视图（保存的筛选组合） ================= */
function applyView(i: number) {
  const v = store.views[i];
  if (!v) return;
  state.value.filter = v.filter;
  state.value.cat = v.cat;
  state.value.sort = v.sort;
  searchText.value = v.q;
  state.value.q = v.q;
}
function saveView(name: string) {
  const n = name.trim();
  if (!n) return;
  store.views = [
    ...store.views.filter((v) => v.name !== n),
    { name: n, ...state.value, q: searchText.value },
  ];
  store.persist();
  toast("视图「" + n + "」已保存");
}
function delView(i: number) {
  const v = store.views[i];
  store.views = store.views.filter((_, k) => k !== i);
  store.persist();
  toast("已删除视图「" + (v?.name ?? "") + "」");
}

/* ================= 筛选 / 搜索 ================= */
function setFilter(k: string) {
  state.value.filter = k;
}
function setCat(c: string) {
  state.value.cat = c;
}
function setSort(k: string) {
  state.value.sort = k;
}
const filters = computed(() => {
  const c = (f: (p: ReadItem) => boolean) => posts.value.filter(f).length;
  return [
    { k: "all", l: "全部", n: posts.value.length },
    { k: "unread", l: "未读", n: c((p) => !p.isRead) },
    { k: "star", l: "收藏", n: c((p) => p.isStarred) },
    { k: "read", l: "已读", n: c((p) => p.isRead) },
    { k: "hidden", l: "已隐藏", n: c((p) => p.isHidden) },
  ];
});
const searchText = ref("");
const headerRef = ref<InstanceType<typeof ReadHeader> | null>(null);
let qTimer: ReturnType<typeof setTimeout> | null = null;
function onSearchInput() {
  if (qTimer) clearTimeout(qTimer);
  qTimer = setTimeout(() => (state.value.q = searchText.value), 120);
}
watch(searchText, onSearchInput);

/* ================= 重置 ================= */
function openReport() {
  router.push({ name: "llm_report" });
}

/* ================= 键盘 & 滚动进度 ================= */
const progress = ref(0);
function onScroll() {
  const h = document.documentElement;
  const max = h.scrollHeight - h.clientHeight;
  progress.value = max > 0 ? (h.scrollTop / max) * 100 : 0;
}
function onKeydown(e: KeyboardEvent) {
  if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement)
    return;
  if (e.key === "/" ) {
    e.preventDefault();
    headerRef.value?.focusSearch();
  } else if (e.key === "Escape") {
    if (viewsOpen.value) viewsOpen.value = false;
    else if (state.value.bulk) toggleBulk();
  } else if (e.key.toLowerCase() === "s") {
    const p = sections.value[0]?.items[0];
    if (p) toggleStar(p);
  } else if (e.key.toLowerCase() === "r") {
    const p = sections.value[0]?.items[0];
    if (p) setRead(p, !p.isRead);
  } else if (e.key.toLowerCase() === "h") {
    const p = sections.value[0]?.items[0];
    if (p) hideItems(p);
  }
}
const boot = ref(true);
let bootTimer: ReturnType<typeof setTimeout> | null = null;
onMounted(async () => {
  window.scrollTo(0, 0);
  window.addEventListener("scroll", onScroll, { passive: true });
  document.addEventListener("keydown", onKeydown);
  await loadList();
  bootTimer = setTimeout(() => (boot.value = false), 1200);
});
onBeforeUnmount(() => {
  window.removeEventListener("scroll", onScroll);
  document.removeEventListener("keydown", onKeydown);
  if (bootTimer) clearTimeout(bootTimer);
  if (qTimer) clearTimeout(qTimer);
});
</script>

<template>
  <div v-if="loading" class="rv loading-wrap" :data-theme="store.theme">
    <LoadingView2 :loading="true" title="正在获取 24 小时阅读列表..." />
  </div>
  <div v-else-if="loadError" class="rv err" :data-theme="store.theme">
    <p>加载失败，请检查网络或刷新重试。</p>
    <el-button type="primary" @click="loadList()">重新加载</el-button>
  </div>
  <div v-else class="rv" :class="{ bulk: state.bulk, boot }" :data-theme="store.theme">
    <header class="topstack">
      <ReadHeader
        ref="headerRef"
        v-model:search-text="searchText"
        :today-label="todayLabel"
        :unread-pct="unreadPct"
        :total="totalVisible"
        :unread="totalVisible - readCount"
        :current="state"
        @open-report="openReport"
        @apply-view="applyView"
        @save-view="saveView"
        @del-view="delView"
        @views-open="viewsOpen = $event"
      />
      <ReadToolbar
        :filters="filters"
        :filter="state.filter"
        :cat="state.cat"
        :sort="state.sort"
        :bulk="state.bulk"
        :cats="catChips"
        @set-filter="setFilter"
        @set-cat="setCat"
        @set-sort="setSort"
        @mark-all="markAllRead"
        @toggle-bulk="toggleBulk"
      />
      <div class="progress-track"><div class="progress" :style="{ width: progress + '%' }"></div></div>
    </header>
    <main>
      <div class="edition">
        <h2><em>每日阅读</em> 简报</h2>
        <p>最近 24 小时 · 共 {{ stats.total }} 篇文章 · 点击标题阅读全文</p>
      </div>
      <el-empty v-if="!sections.length" description="没有符合条件的文章" :image-size="80" />
      <SectionCard
        v-for="(s, i) in sections"
        :key="s.cat"
        :cat="s.cat"
        :items="s.items"
        :count="s.count"
        :collapsed="store.collapsed.has(s.cat)"
        :expanded="!!expandedCats[s.cat]"
        :bulk="state.bulk"
        :filter="state.filter"
        :q="searchText"
        :selected="selected"
        :vars="s.vars"
        :index="i"
        :is-dragging="dragCat === s.cat"
        :is-drop="dropCat === s.cat"
        @row-click="rowClick"
        @row-act="(k, p, on) => { if (k === 'star') toggleStar(p); else if (k === 'read') setRead(p, !!on); else if (k === 'restore') hideItems(p); else if (k === 'sel') { if (on) selected.add(p.id); else selected.delete(p.id); } }"
        @move="(d) => moveCat(s.cat, d)"
        @toggle-collapse="toggleCollapse(s.cat)"
        @toggle-expand="toggleExpand(s.cat)"
        @drag-start="(e) => onDragStart(e, s.cat)"
        @drag-over="(e) => onDragOver(e, s.cat)"
        @drag-leave="onDragLeave(s.cat)"
        @drag-end="onDragEnd"
        @drop="onDrop(s.cat)"
      />
    </main>
    <ReadFooter :stats="stats" :reset-armed="resetArmed" @reset="onReset" />
    <BulkBar :count="selected.size" :bulk="state.bulk" @all="bulkAll" @act="bulkAction" @exit="toggleBulk" />
  </div>
</template>

<style scoped>
/* ============ 色彩系统：紫罗兰主族 + 六栏目色槽（--cc/--cci 由行内样式注入） ============ */
.rv {
  --bg: #f3f2fa; --surface: #ffffff; --surface2: #f7f6fd; --overlay: #fbfaff;
  --ink: #201f33; --meta: #5b5972; --line: #e4e2f2; --line2: #d6d3ec;
  --brand: #6d28d9; --brand2: #8b5cf6; --brand-soft: #ede9fe;
  --amber: #d97706; --amberink: #b45309;
  --greenink: #047857; --redink: #be123c;
  --scrim: rgba(24, 20, 50, 0.45);
  --shadow: 0 12px 32px rgba(60, 40, 140, 0.12);
  --shadow-sm: 0 2px 10px rgba(60, 40, 140, 0.08);
  /* 筛选 chip 激活态（状态组墨色底 / 栏目组随色槽，按主题给不同值） */
  --chip-act-ink: var(--bg);
  --cat-act-bg: linear-gradient(135deg, var(--cci, var(--brand)), color-mix(in srgb, var(--cci, var(--brand)) 55%, #fff));
  --cat-act-border: transparent;
  --cat-act-ink: #fff;
  --cat-act-shadow: 0 2px 8px color-mix(in srgb, var(--cci, var(--brand)) 35%, transparent);
  --cat-act-chip: rgba(255, 255, 255, 0.25);
  /* Element Plus 基础色令牌 → 页面薰衣草紫调色板（浅色用亮紫，避免深紫浑浊感） */
  --el-color-primary: #7c3aed;
  --el-color-primary-light-3: #8b5cf6;
  --el-color-primary-light-5: #a78bfa;
  --el-color-primary-light-7: #c4b5fd;
  --el-color-primary-light-8: #ddd6fe;
  --el-color-primary-light-9: #ede9fe;
  --el-color-primary-dark-2: #6d28d9;
  --el-bg-color: var(--surface);
  --el-bg-color-page: var(--bg);
  --el-bg-color-overlay: var(--surface);
  --el-text-color-primary: var(--ink);
  --el-text-color-regular: var(--ink);
  --el-text-color-secondary: var(--meta);
  --el-text-color-placeholder: #a3a0b8;
  --el-border-color: var(--line);
  --el-border-color-light: var(--line);
  --el-border-color-lighter: var(--line);
  --el-border-color-extra-light: var(--line);
  --el-border-color-dark: var(--line2);
  --el-border-color-darker: var(--line2);
  --el-fill-color: var(--surface2);
  --el-fill-color-light: var(--surface2);
  --el-fill-color-lighter: var(--surface2);
  --el-fill-color-extra-light: color-mix(in srgb, var(--surface2) 55%, var(--surface));
  --el-fill-color-blank: var(--surface);
  --el-box-shadow: var(--shadow);
  --el-box-shadow-light: var(--shadow-sm);
  --el-overlay-color: var(--scrim);
  --el-overlay-color-lighter: var(--scrim);
  min-height: 100vh;
  background:
    radial-gradient(1100px 500px at 85% -10%, color-mix(in srgb, var(--brand) 7%, transparent), transparent 60%),
    var(--bg);
  color: var(--ink);
  font-size: 15px;
  line-height: 1.6;
  transition: background 0.35s, color 0.35s;
}
.rv[data-theme="dark"] {
  --bg: #131226; --surface: #1d1c33; --surface2: #242342; --overlay: #201f3a;
  --ink: #edeaf8; --meta: #a6a2c4; --line: #32305a; --line2: #3d3b6e;
  --brand: #8b5cf6; --brand2: #a78bfa; --brand-soft: #2b2650;
  --amberink: #fcd34d; --greenink: #6ee7b7; --redink: #fda4af;
  --scrim: rgba(5, 4, 18, 0.62);
  --shadow: 0 12px 32px rgba(0, 0, 0, 0.45);
  --shadow-sm: 0 2px 10px rgba(0, 0, 0, 0.35);
  --chip-act-ink: #17152e;
  --cat-act-bg: var(--cci, var(--brand));
  --cat-act-border: var(--cci, var(--brand));
  --cat-act-ink: #17152e;
  --cat-act-shadow: none;
  --el-color-primary: #8b5cf6;
  --el-color-primary-light-3: #a78bfa;
  --el-color-primary-light-5: #c4b5fd;
  --el-color-primary-light-7: #ddd6fe;
  --el-color-primary-light-8: #ede9fe;
  --el-color-primary-light-9: #f5f3ff;
  --el-color-primary-dark-2: #6d28d9;
  --el-bg-color: var(--surface);
  --el-bg-color-page: var(--bg);
  --el-bg-color-overlay: var(--surface2);
  --el-text-color-primary: var(--ink);
  --el-text-color-regular: var(--ink);
  --el-text-color-secondary: var(--meta);
  --el-text-color-placeholder: #6f6c8f;
  --el-border-color: var(--line);
  --el-border-color-light: var(--line);
  --el-border-color-lighter: var(--line);
  --el-border-color-extra-light: var(--line);
  --el-border-color-dark: var(--line2);
  --el-border-color-darker: var(--line2);
  --el-fill-color: var(--surface2);
  --el-fill-color-light: var(--surface2);
  --el-fill-color-lighter: var(--surface2);
  --el-fill-color-extra-light: var(--surface2);
  --el-fill-color-blank: var(--surface);
  --el-overlay-color: var(--scrim);
  --el-overlay-color-lighter: var(--scrim);
}
.rv.loading-wrap, .rv.err { display: grid; place-items: center; min-height: 100vh; text-align: center; }
.rv.err p { color: var(--meta); margin-bottom: 14px; }

/* ============ 顶部栏 ============ */
.topstack {
  position: sticky; top: 0; z-index: 50;
  background: color-mix(in srgb, var(--bg) 82%, transparent);
  backdrop-filter: blur(14px) saturate(1.4);
  -webkit-backdrop-filter: blur(14px) saturate(1.4);
  border-bottom: 1px solid var(--line);
}
/* 进度条：对齐 1080px 内容列（头部内容区 max-width 1080 + margin auto 居中） */
.progress-track { position: absolute; left: 50%; bottom: -1px; transform: translateX(-50%); width: 100%; max-width: 1080px; }
.progress {
  height: 2px; width: 0;
  background: linear-gradient(90deg, var(--brand), #2563eb, #c026d3);
  transition: width 0.1s linear;
}

/* ============ 主体 ============ */
.rv main { max-width: 1080px; margin: 0 auto; padding: 20px 22px 40px; }
.rv.bulk main { padding-bottom: 120px; }
.edition { display: flex; align-items: baseline; gap: 12px; flex-wrap: wrap; padding: 6px 2px 16px; }
.edition h2 { font-size: 24px; font-weight: 800; letter-spacing: 0.5px; }
.edition h2 em {
  font-style: normal;
  background: linear-gradient(100deg, var(--brand), #c026d3);
  -webkit-background-clip: text; background-clip: text; color: transparent;
}
.edition p { font-size: 12.5px; color: var(--meta); }

/* 页脚容器尺寸（内容样式在 ReadFooter 内） */
.rv :deep(footer) { max-width: 1080px; margin: 0 auto; padding: 0 22px 24px; color: var(--meta); font-size: 12px; }

/* ============ 响应式 ============ */
@media (max-width: 760px) {
  .rv main { padding: 14px 14px 28px; }
  .rv.bulk main { padding-bottom: 130px; }
  .edition h2 { font-size: 20px; }
  .rv :deep(footer) { padding: 0 14px 24px; }
}
@media (prefers-reduced-motion: reduce) {
  .rv *, .rv *::before, .rv *::after { animation: none !important; transition: none !important; }
}
</style>

<style>
/* ============ 入场编排（跨组件，非 scoped） ============ */
@keyframes rvrise { from { opacity: 0; transform: translateY(16px); } }
.rv.boot .topstack { animation: rvrise 0.5s 0.05s both; }
.rv.boot .edition { animation: rvrise 0.5s 0.12s both; }
.rv.boot .section { animation: rvrise 0.55s calc(0.18s + var(--i) * 0.08s) both; }
.rv.boot .row { animation: rvrise 0.45s calc(0.26s + var(--i) * 0.08s + var(--j) * 0.04s) both; }

/* ============ Element Plus 弹出层（teleport 到 body，scoped 不生效） ============ */
/* Toast 固定左下角 */
.el-message.rvtoast {
  left: 18px !important; top: auto !important; bottom: 18px;
  transform: none !important;
  border-radius: 14px; font-weight: 600;
}
.el-message.rvtoast .toastact {
  margin-left: 12px; padding: 3px 9px; border-radius: 8px; border: none;
  background: rgba(139, 92, 246, 0.18); color: #a78bfa;
  font-size: 13px; font-weight: 800; cursor: pointer;
}
.el-message.rvtoast .toastact:hover { background: rgba(139, 92, 246, 0.3); }
html.dark .el-message.rvtoast .toastact { color: #c4b5fd; background: rgba(139, 92, 246, 0.22); }
</style>
