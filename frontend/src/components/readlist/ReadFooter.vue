<script setup lang="ts">
import { RefreshLeft } from "@element-plus/icons-vue";

defineProps<{
  stats: { total: number; read: number; unread: number; star: number; hidden: number };
  resetArmed: boolean;
}>();
const emit = defineEmits<{ reset: [] }>();
</script>

<template>
  <footer>
    <div class="fstats">
      <span>共 {{ stats.total }} 条</span>
      <span>已读 {{ stats.read }}</span>
      <span>未读 {{ stats.unread }}</span>
      <span>收藏 {{ stats.star }}</span>
      <span>已隐藏 {{ stats.hidden }}</span>
    </div>
    <div class="frow">
      <span class="kbs">
        <kbd>/</kbd>搜索
        <kbd>S</kbd>收藏
        <kbd>R</kbd>已读
        <kbd>H</kbd>隐藏
        <kbd>↑↓</kbd>切换
        <kbd>Esc</kbd>退出
      </span>
      <span class="flex1"></span>
      <el-button v-if="!resetArmed" link size="small" @click="emit('reset')">
        <el-icon><RefreshLeft /></el-icon>重置阅读状态
      </el-button>
      <el-button v-else type="danger" size="small" @click="emit('reset')">确认重置？将清除全部阅读、收藏、隐藏标记</el-button>
    </div>
  </footer>
</template>

<style scoped>
.fstats { display: flex; gap: 10px; flex-wrap: wrap; padding: 12px 2px; border-top: 1px solid var(--line); font-weight: 600; }
.fstats b { color: var(--ink); }
.frow { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; padding-top: 6px; }
.kbs { display: inline-flex; align-items: center; gap: 10px; }
.frow .flex1 { flex: 1; }
kbd {
  font-family: inherit; font-size: 10.5px; font-weight: 700; padding: 1px 6px; border-radius: 5px;
  border: 1px solid var(--line2); background: var(--surface2); color: var(--ink);
}
:deep(.el-button) { font-size: 12px; }
@media (max-width: 760px) {
  .fstats { gap: 10px; font-size: 11.5px; justify-content: center; }
  .kbs, .frow .flex1 { display: none; }
  .frow { gap: 8px 12px; padding-top: 8px; justify-content: center; }
}
</style>
