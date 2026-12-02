<script setup lang="ts">
import {
  ArrowDown,
  Clock,
  Collection,
  Check,
  Operation,
  Sort,
} from "@element-plus/icons-vue";
import type { CSSProperties } from "vue";

defineProps<{
  filters: { k: string; l: string; n: number }[];
  filter: string;
  cat: string;
  sort: string;
  bulk: boolean;
  cats: { name: string; n: number; vars: CSSProperties }[];
}>();
const emit = defineEmits<{
  "set-filter": [k: string];
  "set-cat": [c: string];
  "set-sort": [k: string];
  "mark-all": [];
  "toggle-bulk": [];
}>();

const sortOptions = [
  { k: "new", l: "最新在前", icon: Clock },
  { k: "old", l: "最早在前", icon: Clock },
  { k: "unread", l: "未读优先", icon: Check },
];
const sortLabel = (k: string) => sortOptions.find((o) => o.k === k)?.l ?? "排序";
const sortIcon = (k: string) => sortOptions.find((o) => o.k === k)?.icon ?? Sort;
</script>

<template>
  <div class="trow">
    <!-- 状态筛选：「全部」固定，其余进滚动容器（两个 group 绑定同一 filter 值，选中态同步） -->
    <el-radio-group class="fgroup pin" :model-value="filter" aria-label="状态筛选（全部）" @change="(v: string) => emit('set-filter', v)">
      <el-radio-button :value="filters[0].k">{{ filters[0].l }}<span class="chipn">{{ filters[0].n }}</span></el-radio-button>
    </el-radio-group>
    <div class="tscroll">
      <div class="tactsrow">
        <el-radio-group class="fgroup rest" :model-value="filter" aria-label="状态筛选" @change="(v: string) => emit('set-filter', v)">
          <el-radio-button v-for="f in filters.slice(1)" :key="f.k" :value="f.k">{{ f.l }}<span class="chipn">{{ f.n }}</span></el-radio-button>
        </el-radio-group>
        <el-dropdown trigger="click" @command="(k: string) => emit('set-sort', k)">
        <button class="sortbtn" :aria-label="'排序：' + sortLabel(sort)">
          <el-icon :class="{ rot: sort === 'old' }"><component :is="sortIcon(sort)" /></el-icon>
          <span class="slab">{{ sortLabel(sort) }}</span>
          <el-icon class="schev"><ArrowDown /></el-icon>
        </button>
        <template #dropdown>
          <el-dropdown-menu popper-class="sortmenu">
            <el-dropdown-item v-for="o in sortOptions" :key="o.k" :command="o.k" :class="{ active: sort === o.k }">
              <el-icon><component :is="o.icon" /></el-icon>{{ o.l }}
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
      <div class="tacts">
        <el-button @click="emit('mark-all')">
          <el-icon><Operation /></el-icon>全部已读
        </el-button>
        <el-button :class="{ bulkon: bulk }" @click="emit('toggle-bulk')">
          <el-icon><Collection /></el-icon>批量管理
        </el-button>
      </div>
      </div>
    </div>
    <!-- 栏目行：trow 直接子元素，整行折行，左边缘对齐「全部」 -->
    <el-radio-group class="fgroup catgroup" :model-value="cat" aria-label="栏目筛选" @change="(v: string) => emit('set-cat', v)">
      <el-radio-button :value="'all'" class="cat allcat">栏目<span class="chipn" style="--cci: var(--brand)">{{ cats.reduce((a, c) => a + c.n, 0) }}</span></el-radio-button>
      <div class="cat-scroll">
        <el-radio-button v-for="c in cats" :key="c.name" :value="c.name" class="cat" :style="c.vars">{{ c.name }}<span class="chipn">{{ c.n }}</span></el-radio-button>
      </div>
    </el-radio-group>
  </div>
</template>

<style scoped>
.trow {
  display: flex; align-items: flex-start; gap: 8px; padding: 4px 22px 12px;
  max-width: 1080px; margin: 0 auto; flex-wrap: wrap;
}
/* 滚动容器：状态行（除「全部」） */
.tscroll { display: flex; flex-direction: column; gap: 6px; flex: 1; min-width: 0; }
/* 状态行：芯片 + 排序 + 操作 */
.tactsrow { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; flex: 1; min-width: 0; }
/* 「全部」固定组：锁定顶部对齐，不被拉伸/居中 */
:deep(.fgroup.pin) { align-self: flex-start; height: fit-content; align-items: flex-start; }
.tacts { display: flex; align-items: center; gap: 8px; margin-left: auto; flex: none; }

/* 筛选 chips：ElRadioGroup 药丸样式 */
:deep(.fgroup.el-radio-group) { display: inline-flex; gap: 6px; flex: none; }
:deep(.fgroup .el-radio-button) { margin: 0; height: auto; }
:deep(.fgroup.el-radio-group .el-radio-button .el-radio-button__inner) {
  display: flex; align-items: center; gap: 6px;
  padding: 6px 13px; border-radius: 999px; min-height: unset; height: auto;
  border: 1px solid var(--line); background: var(--surface); color: var(--meta);
  font-size: 12.5px; font-weight: 600; box-shadow: none; line-height: 1.4;
  transition: all 0.2s;
}
:deep(.fgroup .el-radio-button__inner:hover) { border-color: var(--line2); color: var(--ink); transform: translateY(-1px); }
:deep(.fgroup .el-radio-button.is-active .el-radio-button__inner) {
  background: var(--ink); border-color: var(--ink); color: var(--chip-act-ink, var(--bg)); box-shadow: none;
}
:deep(.fgroup .el-radio-button.is-active .chipn) { background: color-mix(in srgb, var(--chip-act-ink, var(--bg)) 25%, transparent); color: inherit; }
/* 栏目组：激活色随栏目色槽（--cat-act-* 由页面按主题注入）；「栏目」(allcat) 回退到通用墨色激活态，与「全部」一致 */
:deep(.catgroup .el-radio-button:not(.allcat).is-active .el-radio-button__inner) {
  background: var(--cat-act-bg, var(--cci, var(--brand)));
  border-color: var(--cat-act-border, transparent);
  color: var(--cat-act-ink, #fff);
  box-shadow: var(--cat-act-shadow, 0 2px 8px color-mix(in srgb, var(--cci, var(--brand)) 35%, transparent));
}
:deep(.catgroup .el-radio-button:not(.allcat).is-active .chipn) { background: var(--cat-act-chip, rgba(255, 255, 255, 0.25)); color: inherit; }
.chipn { font-size: 11px; font-weight: 700; padding: 1px 7px; border-radius: 999px; background: var(--surface2); color: var(--meta); }

/* 工具条按钮（ElButton） */
:deep(.tacts .el-button) {
  border-radius: 10px; font-weight: 700; font-size: 12.5px;
  --el-button-bg-color: var(--surface2);
  --el-button-border-color: var(--line);
  --el-button-text-color: var(--meta);
  --el-button-hover-bg-color: var(--surface);
  --el-button-hover-border-color: var(--line2);
  --el-button-hover-text-color: var(--ink);
}
:deep(.tacts .el-button--primary) {
  --el-button-bg-color: var(--brand);
  --el-button-border-color: var(--brand);
  --el-button-hover-bg-color: var(--brand2);
  --el-button-hover-border-color: var(--brand2);
  --el-button-active-bg-color: var(--brand);
  --el-button-active-border-color: var(--brand);
}
:deep(.tacts .el-button .el-icon) { font-size: 14px; }
/* 批量管理激活态：墨色实底 */
.tacts .el-button.bulkon {
  background: var(--ink); border-color: var(--ink); color: var(--bg);
  --el-button-hover-bg-color: var(--ink);
  --el-button-hover-border-color: var(--ink);
  --el-button-hover-text-color: var(--bg);
}

/* 排序下拉触发器 */
.sortbtn {
  display: inline-flex; align-items: center; gap: 6px; padding: 7px 13px;
  border-radius: 10px; border: 1px solid var(--line); background: var(--surface2);
  font-size: 12.5px; font-weight: 700; color: var(--meta); cursor: pointer;
  transition: all 0.18s; white-space: nowrap;
}
.sortbtn:hover { color: var(--ink); border-color: var(--line2); }
.sortbtn .schev { opacity: 0.65; }

/* 栏目行：basis 100% 触发整行折行，左边缘对齐「全部」 */
:deep(.fgroup.catgroup) { display: flex; align-items: center; flex: 1 1 100%; min-width: 0; }
/* 全部栏目固定，其余栏目横向滚动（细滚动条提示可滚） */
:deep(.catgroup .cat-scroll) {
  display: flex; align-items: center; gap: 6px;
  flex: 1; min-width: 0; overflow-x: auto;
  padding: 3px 2px 5px; margin: 0 -2px;
  scrollbar-width: thin; scrollbar-color: var(--line2) transparent;
}
:deep(.catgroup .cat-scroll::-webkit-scrollbar) { height: 5px; }
:deep(.catgroup .cat-scroll::-webkit-scrollbar-track) { background: transparent; }
:deep(.catgroup .cat-scroll::-webkit-scrollbar-thumb) { background: var(--line2); border-radius: 3px; }
:deep(.catgroup .cat-scroll::-webkit-scrollbar-thumb:hover) { background: var(--meta); }

@media (max-width: 760px) {
  .trow {
    flex-wrap: wrap; overflow: visible; -webkit-overflow-scrolling: touch;
    scrollbar-width: none; padding: 2px 14px 10px; align-items: flex-start;
  }
  .trow::-webkit-scrollbar { display: none; }
  /* 「全部」固定；状态行与栏目行各自单行横滚，栏目行折行顶到行首 */
  .tactsrow {
    flex-wrap: nowrap; flex: none;
    overflow-x: auto; scrollbar-width: none; -webkit-overflow-scrolling: touch;
  }
  .tactsrow::-webkit-scrollbar { display: none; }
  .tacts { margin-left: 0; }
  :deep(.catgroup .cat-scroll) {
    flex: 1; min-width: 0;
    overflow-x: auto; scrollbar-width: none; -webkit-overflow-scrolling: touch;
  }
  :deep(.catgroup .cat-scroll::-webkit-scrollbar) { display: none; }
}
</style>

<style>
/* 排序下拉菜单（teleport，跟随 html.dark 双主题） */
.sortmenu.el-popper {
  background: #fff;
  border: 1px solid #e4e2f2;
}
.sortmenu .el-dropdown-menu__item {
  color: #201f33;
  font-weight: 600;
}
.sortmenu .el-dropdown-menu__item.is-active,
.sortmenu .el-dropdown-menu__item:hover {
  background: #ede9fe;
  color: #6d28d9;
}
html.dark .sortmenu.el-popper {
  background: #1d1c33;
  border-color: #32305a;
}
html.dark .sortmenu .el-dropdown-menu__item {
  color: #edeaf8;
}
html.dark .sortmenu .el-dropdown-menu__item.is-active,
html.dark .sortmenu .el-dropdown-menu__item:hover {
  background: #2b2650;
  color: #a78bfa;
}
</style>
