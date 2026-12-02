<script setup lang="ts">
import { computed } from "vue";
import type { ReadItem } from "@/utils/readlist.ts";
import { Star, Check, RefreshLeft } from "@element-plus/icons-vue";
import { fmtTime, hl } from "@/utils/readlist.ts";

const props = defineProps<{
  p: ReadItem;
  index: number;
  read: boolean;
  starred: boolean;
  hidden: boolean;
  selected: boolean;
  bulk: boolean;
  filter: string;
  q: string;
}>();
const emit = defineEmits<{
  click: [p: ReadItem];
  act: [kind: string, p: ReadItem, on?: boolean];
}>();

const titleHtml = computed(() => hl(props.p.title, props.q));
</script>

<template>
  <li
    class="row"
    :class="{ read, sel: selected }"
    :data-id="p.link"
    :style="{ '--j': index }"
    @click="emit('click', p)"
  >
    <div v-if="bulk" class="ind">
      <el-checkbox :model-value="selected" aria-label="选择" @change="(v: boolean | string | number) => emit('act', 'sel', p, !!v)" @click.stop />
    </div>
    <div class="body">
      <h3 v-html="titleHtml" @click="emit('click', p)"></h3>
      <div class="meta">
        <span class="src">{{ p.src }}</span>
        <span class="sep">·</span>{{ fmtTime(p.pubDate) }}
      </div>
    </div>
    <div class="acts">
      <el-button v-if="bulk" link class="abtn star" :class="{ on: starred }" aria-label="收藏" @click.stop="emit('act', 'star', p)" />
      <el-button v-else link class="abtn star" :class="{ on: starred }" aria-label="收藏" @click.stop="emit('act', 'star', p)">
        <el-icon><Star /></el-icon>
      </el-button>
      <el-button v-if="read && filter === 'all'" link class="abtn undo" aria-label="标为未读" @click.stop="emit('act', 'read', p, false)">
        <el-icon><RefreshLeft /></el-icon>
      </el-button>
      <el-button v-else link class="abtn done" :class="{ on: read }" :aria-label="read ? '标为未读' : '标为已读'" @click.stop="emit('act', 'read', p, !read)">
        <el-icon><Check /></el-icon>
      </el-button>
      <el-button v-if="hidden" link class="abtn undo" aria-label="恢复显示" @click.stop="emit('act', 'restore', p)">
        <el-icon><RefreshLeft /></el-icon>
      </el-button>
    </div>
  </li>
</template>

<style scoped>
.row {
  display: grid; grid-template-columns: 1fr auto; gap: 12px; align-items: start;
  padding: 14px 16px; border-bottom: 1px solid var(--line); cursor: pointer;
  transition: background 0.18s, transform 0.12s; position: relative;
}
.rows.bulk .row { grid-template-columns: 22px 1fr auto; }
.row:last-child { border-bottom: none; }
.row:hover { background: var(--surface2); }
.row:active { transform: scale(0.995); }
.row .ind { padding-top: 4px; display: grid; place-items: start; }
.row .body { min-width: 0; }
.row h3 {
  font-size: 15.5px; font-weight: 650; line-height: 1.45; letter-spacing: 0.1px;
  display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
  transition: opacity 0.25s;
}
.row h3 :deep(mark) { background: var(--brand-soft); color: var(--brand); border-radius: 3px; padding: 0 1px; }
.row .meta { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-top: 5px; font-size: 12px; color: var(--meta); }
.row .meta .src { font-weight: 700; color: var(--cci, var(--brand)); }
.row .meta .sep { opacity: 0.5; }
.row.read h3, .row.read .meta { opacity: 0.55; }
.row .acts { display: flex; gap: 4px; padding-top: 2px; }

/* 批量模式复选框 */
:deep(.ind .el-checkbox) { height: auto; }
:deep(.ind .el-checkbox__label) { display: none; }
:deep(.ind .el-checkbox__inner) {
  width: 18px; height: 18px; border-radius: 6px;
  border-color: var(--line2); background: var(--surface);
}
:deep(.ind .el-checkbox.is-checked .el-checkbox__inner) {
  background: var(--brand); border-color: var(--brand);
}

/* 行内微按钮 */
:deep(.abtn .el-icon) { font-size: 15px; }
.abtn.star.on :deep(svg) { fill: var(--amber); color: var(--amber); }
.row.sel { background: var(--brand-soft); }

@media (max-width: 760px) {
  .row { grid-template-columns: 1fr auto; gap: 9px; padding: 13px 12px; }
  .rows.bulk .row { grid-template-columns: 18px 1fr auto; }
  .row h3 { font-size: 14.5px; }
}
</style>
