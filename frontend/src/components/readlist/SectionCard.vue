<script setup lang="ts">
import type { CSSProperties } from "vue";
import type { ReadItem } from "@/utils/readlist.ts";
import {
  ArrowDown,
  ArrowUp,
  Sort,
} from "@element-plus/icons-vue";
import ArticleRow from "./ArticleRow.vue";

defineProps<{
  cat: string;
  items: ReadItem[];
  count: number;
  collapsed: boolean;
  expanded: boolean;
  bulk: boolean;
  filter: string;
  q: string;
  selected: Set<number>;
  vars: CSSProperties;
  index: number;
  isDragging: boolean;
  isDrop: boolean;
}>();
const emit = defineEmits<{
  "row-click": [p: ReadItem];
  "row-act": [kind: string, p: ReadItem, on?: boolean];
  move: [dir: -1 | 1];
  "toggle-collapse": [];
  "toggle-expand": [];
  "drag-start": [e: DragEvent];
  "drag-over": [e: DragEvent];
  "drag-leave": [e: DragEvent];
  "drag-end": [];
  drop: [];
}>();
</script>

<template>
  <section
    class="section"
    :class="{ collapsed, dragging: isDragging, drop: isDrop }"
    :style="{ ...vars, '--i': index }"
    @dragover.prevent="emit('drag-over', $event)"
    @dragleave="emit('drag-leave', $event)"
    @drop.prevent="emit('drop')"
  >
    <header class="sechead">
      <span class="drag" title="拖拽排序" aria-hidden="true" @dragstart="emit('drag-start', $event)" @dragend="emit('drag-end')">
        <el-icon><Sort /></el-icon>
      </span>
      <span class="pill">{{ cat }}</span>
      <span class="cnt">{{ items.length }}/{{ count }} 条</span>
      <span class="spacer"></span>
      <el-button v-if="!collapsed && count > items.length" link size="small" class="hbtn" aria-label="上移栏目" :disabled="index <= 0" @click="emit('move', -1)">
        <el-icon><ArrowUp /></el-icon>
      </el-button>
      <el-button v-if="!collapsed && count > items.length" link size="small" class="hbtn" aria-label="下移栏目" :disabled="index >= 4" @click="emit('move', 1)">
        <el-icon><ArrowDown /></el-icon>
      </el-button>
      <el-button link size="small" class="hbtn chev" :aria-label="collapsed ? '展开栏目' : '折叠栏目'" :title="collapsed ? '展开' : '折叠'" @click="emit('toggle-collapse')">
        <el-icon :class="{ rot: collapsed }"><ArrowDown /></el-icon>
      </el-button>
    </header>
    <div v-if="collapsed" class="foldnote">已折叠 · {{ count }} 条</div>
    <ul v-else class="rows" :class="{ bulk }">
      <ArticleRow
        v-for="(p, i) in items"
        :key="p.link"
        :p="p"
        :index="i"
        :read="p.isRead"
        :starred="p.isStarred"
        :hidden="p.isHidden"
        :selected="selected.has(p.id)"
        :bulk="bulk"
        :filter="filter"
        :q="q"
        @click="(pp: ReadItem) => emit('row-click', pp)"
        @act="(k: string, pp: ReadItem, on?: boolean) => emit('row-act', k, pp, on)"
      />
    </ul>
    <div v-if="!collapsed && count > items.length" class="morebar">
      <el-button size="small" @click="emit('toggle-expand')">
        {{ expanded ? "收起" : "展开全部 " + count + " 条" }}
        <el-icon class="mbchev" :class="{ rot: expanded }"><ArrowDown /></el-icon>
      </el-button>
    </div>
  </section>
</template>

<style scoped>
.section {
  background: var(--surface); border: 1px solid var(--line); border-radius: 18px;
  box-shadow: var(--shadow-sm); margin-bottom: 18px; overflow: hidden;
  transition: box-shadow 0.25s, border-color 0.25s, opacity 0.2s;
}
.section.drop { border-color: var(--cc); box-shadow: 0 0 0 3px color-mix(in srgb, var(--cc) 25%, transparent); }
.section.dragging { opacity: 0.45; }
.sechead {
  display: flex; align-items: center; gap: 10px; padding: 12px 16px;
  background: color-mix(in srgb, var(--cc, var(--brand)) 6%, var(--surface));
  border-bottom: 1px solid var(--line);
}
.section.collapsed .sechead { border-bottom-color: transparent; }
.pill {
  display: flex; align-items: center; gap: 7px;
  padding: 5px 14px; border-radius: 999px; font-size: 13px; font-weight: 800; letter-spacing: 0.5px;
  color: var(--cci, var(--brand)); background: color-mix(in srgb, var(--cc, var(--brand)) 13%, var(--surface));
  border: 1px solid color-mix(in srgb, var(--cc, var(--brand)) 32%, var(--line));
}
.sechead .cnt { font-size: 12px; color: var(--meta); font-weight: 600; }
.sechead .spacer { flex: 1; }
.foldnote { display: none; padding: 10px 18px; font-size: 12.5px; color: var(--meta); }
.section.collapsed .foldnote { display: block; }

/* 栏目头小圆钮 */
:deep(.hbtn.el-button) {
  width: 28px; height: 28px;
  --el-button-bg-color: transparent;
  --el-button-border-color: transparent;
  --el-button-text-color: var(--meta);
  --el-button-hover-bg-color: color-mix(in srgb, var(--cc, var(--brand)) 14%, var(--surface));
  --el-button-hover-border-color: transparent;
  --el-button-hover-text-color: var(--cci, var(--brand));
}
:deep(.hbtn .el-icon) { font-size: 14px; }
:deep(.hbtn .el-icon.rot) { transform: rotate(-90deg); }
:deep(.hbtn .el-icon) { transition: transform 0.3s; }

/* 拖拽手柄 */
.drag {
  width: 28px; height: 28px; border-radius: 8px; display: grid; place-items: center;
  color: var(--meta); cursor: grab; touch-action: none; transition: all 0.18s;
}
.drag:hover { background: color-mix(in srgb, var(--cc, var(--brand)) 14%, var(--surface)); color: var(--cci, var(--brand)); }
.drag:active { cursor: grabbing; }

.rows { list-style: none; padding: 0; margin: 0; }
.section.collapsed .rows { display: none; }

/* 栏目内预览/展开 */
.morebar { padding: 2px 22px 14px; display: flex; justify-content: center; }
:deep(.morebar .el-button) {
  border-radius: 999px; font-weight: 700;
  border: 1px dashed var(--line2); background: none; color: var(--meta);
  --el-button-hover-bg-color: var(--surface);
  --el-button-hover-border-color: var(--brand2);
  --el-button-hover-text-color: var(--brand);
}
:deep(.morebar .el-button:hover) { border-style: solid; border-color: var(--brand2); color: var(--brand); }
:deep(.morebar .mbchev) { transition: transform 0.25s; }
:deep(.morebar .mbchev.rot) { transform: rotate(180deg); }

@media (max-width: 760px) {
  .sechead .hbtn:not(.chev) { display: none; }
  .sechead .drag { display: none; }
  .morebar { padding: 2px 12px 12px; }
}
</style>
