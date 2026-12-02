<script setup lang="ts">
import { Star, Check, Hide, Close } from "@element-plus/icons-vue";

defineProps<{
  count: number;
  bulk: boolean;
}>();
const emit = defineEmits<{
  all: [];
  act: [kind: string];
  exit: [];
}>();
</script>

<template>
  <div class="bulkbar" :class="{ on: bulk }">
    <span class="selcnt">已选 <b>{{ count }}</b> 条</span>
    <el-button size="small" @click="emit('all')">全选</el-button>
    <el-button size="small" @click="emit('act', 'read')">
      <el-icon><Check /></el-icon>标为已读
    </el-button>
    <el-button size="small" @click="emit('act', 'star')">
      <el-icon><Star /></el-icon>收藏
    </el-button>
    <el-button size="small" type="danger" plain @click="emit('act', 'hide')">
      <el-icon><Hide /></el-icon>隐藏
    </el-button>
    <el-button size="small" circle aria-label="退出批量模式" @click="emit('exit')">
      <el-icon><Close /></el-icon>
    </el-button>
  </div>
</template>

<style scoped>
.bulkbar {
  position: fixed; left: 50%; bottom: 18px; transform: translate(-50%, 140%);
  display: flex; align-items: center; gap: 8px; padding: 9px 14px;
  background: var(--overlay); border: 1px solid var(--line2); border-radius: 999px;
  box-shadow: var(--shadow); z-index: 60;
  transition: transform 0.35s cubic-bezier(0.2, 0.9, 0.25, 1.1);
  max-width: calc(100vw - 24px); flex-wrap: wrap; justify-content: center;
}
.bulkbar.on { transform: translate(-50%, 0); }
.bulkbar .selcnt { font-size: 13px; font-weight: 800; padding: 0 6px; white-space: nowrap; }
.bulkbar .selcnt b { color: var(--brand); }
:deep(.el-button) { font-weight: 700; border-radius: 999px; }
:deep(.el-button--danger) {
  --el-button-bg-color: transparent;
  --el-button-border-color: color-mix(in srgb, var(--redink) 40%, var(--line));
  --el-button-text-color: var(--redink);
  --el-button-hover-bg-color: color-mix(in srgb, var(--redink) 10%, transparent);
  --el-button-hover-border-color: var(--redink);
  --el-button-hover-text-color: var(--redink);
}
</style>
