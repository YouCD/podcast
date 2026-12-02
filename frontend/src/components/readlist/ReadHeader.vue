<script setup lang="ts">
import { ref } from "vue";
import { storeToRefs } from "pinia";
import {
  ArrowDown,
  ChatDotRound,
  Collection,
  Close,
  DataAnalysis,
  EditPen,
  Files,
  Moon,
  Search,
  Sunny,
  SwitchButton,
  User,
} from "@element-plus/icons-vue";
import type { ElInput } from "element-plus";
import { userLogin } from "@/api/user.ts";
import { useUserStore } from "@/stores/user.ts";
import useReadListStore from "@/stores/readList.ts";
import { useToast } from "@/composables/useToast";
import { filterLabel } from "@/utils/readlist.ts";
import router from "@/router";
import LoginDialog from "./LoginDialog.vue";

defineProps<{
  todayLabel: string;
  unreadPct: number;
  total: number;
  unread: number;
  current: { filter: string; cat: string; sort: string; q: string };
}>();
const searchText = defineModel<string>("searchText", { required: true });
const emit = defineEmits<{
  "open-report": [];
  "apply-view": [i: number];
  "save-view": [name: string];
  "del-view": [i: number];
  "views-open": [open: boolean];
}>();

/* 视图弹层 */
const store = useReadListStore();
const vname = ref("");

/* 主题 */
function toggleTheme() {
  store.theme = store.theme === "light" ? "dark" : "light";
  store.persist();
}

/* 搜索聚焦（父组件 "/" 快捷键调用） */
const searchEl = ref<InstanceType<typeof ElInput> | null>(null);
defineExpose({ focusSearch: () => searchEl.value?.focus() });

/* 登录（自持弹窗，成功后写用户 store） */
const userStore = useUserStore();
const { isValidAuth, tokenPayload } = storeToRefs(userStore);
const { setAuthToken } = userStore;
const { toast } = useToast();
const showLoginModal = ref(false);
async function handleLoginSubmit(form: { name: string; password: string }) {
  try {
    const tokenInfo = await userLogin({ name: form.name, password: form.password });
    if (tokenInfo.success && tokenInfo.token) {
      setAuthToken(tokenInfo.token);
      showLoginModal.value = false;
      toast("登录成功，欢迎 " + (tokenPayload.value?.name || ""));
    } else {
      toast(tokenInfo.message || "登录失败");
    }
  } catch (error) {
    console.error("登录错误:", error);
    toast("登录失败，请重试");
  }
}
function userMenuAction(action: string) {
  if (action === "ai") router.push({ name: "chat" });
  else if (action === "template") router.push({ name: "template" });
  else if (action === "prompt") router.push({ name: "prompt" });
  else if (action === "logout") {
    userStore.logout();
    toast("已退出登录");
  }
}
</script>

<template>
  <div class="hrow">
    <div class="brand">
      <img class="logo" src="/assets/favicon.png" alt="" aria-hidden="true" />
      <div>
        <h1>Podcast · 每日阅读</h1>
        <div class="date">{{ todayLabel }}</div>
      </div>
    </div>
    <div class="searchwrap">
      <el-input
        ref="searchEl"
        v-model="searchText!"
        placeholder="搜索标题、来源…（按 / 聚焦）"
        aria-label="搜索新闻"
        clearable
        :prefix-icon="Search"
      />
    </div>
    <div class="hctrl">
      <div class="unreadpill" title="阅读进度">
        <el-progress
          type="circle"
          :width="26"
          :stroke-width="3"
          :percentage="Math.round(unreadPct * 100)"
          :show-text="false"
        />
        <span class="lbl">未读</span><b>{{ unread }}</b>
      </div>
      <el-tooltip content="今日报告" placement="bottom">
        <el-button circle class="hicon" aria-label="今日报告" @click="emit('open-report')">
          <el-icon><DataAnalysis /></el-icon>
        </el-button>
      </el-tooltip>
      <el-popover
        placement="bottom-end"
        :width="302"
        trigger="click"
        popper-class="viewspop"
        @show="emit('views-open', true)"
        @hide="emit('views-open', false)"
      >
        <template #reference>
          <el-button circle class="hicon" aria-label="保存的视图">
            <el-icon><Files /></el-icon>
          </el-button>
        </template>
        <h4 class="vp-title"><el-icon><Files /></el-icon>保存的视图</h4>
        <div class="vlist">
          <div v-if="store.views.length === 0" class="vempty">还没有保存的视图。设置好筛选后在下方命名保存。</div>
          <div v-for="(v, i) in store.views" :key="i" class="vitem">
            <span class="vname" role="button" tabindex="0" @click="emit('apply-view', i)" @keydown.enter="emit('apply-view', i)">
              {{ v.name }}
              <span class="vdesc">{{ filterLabel(v.filter) }} · {{ v.cat === "all" ? "全部栏目" : v.cat }}{{ v.q ? " · “" + v.q + "”" : "" }}</span>
            </span>
            <el-button link size="small" aria-label="删除视图" @click="emit('del-view', i)">
              <el-icon><Close /></el-icon>
            </el-button>
          </div>
        </div>
        <div class="vsave">
          <el-input v-model="vname" placeholder="把当前筛选存为视图…" maxlength="20" size="small" aria-label="视图名称" @keydown.enter="vname && emit('save-view', vname)" />
          <el-button type="primary" size="small" @click="vname && emit('save-view', vname)">保存</el-button>
        </div>
      </el-popover>
      <el-tooltip :content="store.theme === 'light' ? '切换深色' : '切换浅色'" placement="bottom">
        <el-button circle class="hicon" aria-label="切换深浅色" @click="toggleTheme">
          <el-icon><component :is="store.theme === 'light' ? Moon : Sunny" /></el-icon>
        </el-button>
      </el-tooltip>
      <el-button v-if="!isValidAuth" type="primary" class="loginbtn" :icon="User" @click="showLoginModal = true">登录</el-button>
      <el-dropdown v-else trigger="click" @command="userMenuAction">
        <button class="userchip" :title="'当前账号：' + (tokenPayload?.name || '')">
          <span class="udot"></span>{{ tokenPayload?.name }}
          <el-icon class="uchev"><ArrowDown /></el-icon>
        </button>
        <template #dropdown>
          <el-dropdown-menu>
            <div class="umname">
              <span class="ubig">{{ (tokenPayload?.name || "?").slice(0, 1) }}</span>
              <span class="umeta"><b>{{ tokenPayload?.name }}</b><small>当前登录账号</small></span>
            </div>
            <el-dropdown-item command="ai"><el-icon><ChatDotRound /></el-icon>AI 对话</el-dropdown-item>
            <el-dropdown-item command="template"><el-icon><Collection /></el-icon>模板管理</el-dropdown-item>
            <el-dropdown-item command="prompt"><el-icon><EditPen /></el-icon>Prompt 管理</el-dropdown-item>
            <el-dropdown-item divided command="logout" class="umout"><el-icon><SwitchButton /></el-icon>退出登录</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </div>
  <LoginDialog v-model="showLoginModal" :theme="store.theme" @submit="handleLoginSubmit" />
</template>

<style scoped>
.hrow { display: flex; align-items: center; gap: 12px; width: 100%; max-width: 1080px; margin: 0 auto; padding: 10px 22px; }
.brand { display: flex; align-items: center; gap: 11px; flex: none; }
.logo { width: 38px; height: 38px; border-radius: 12px; display: grid; place-items: center; }
.brand h1 { font-size: 16.5px; font-weight: 800; margin: 0; letter-spacing: 0.2px; }
.brand .date { font-size: 11.5px; color: var(--meta); font-weight: 600; }
.searchwrap { flex: 1; min-width: 140px; max-width: 320px; }
:deep(.searchwrap .el-input__wrapper) {
  border-radius: 999px; background: var(--surface);
  box-shadow: 0 0 0 1px var(--line) inset;
}
:deep(.searchwrap .el-input__wrapper.is-focus) { box-shadow: 0 0 0 1.5px var(--brand2) inset; }
:deep(.searchwrap .el-input__inner) { font-size: 13px; }
:deep(.searchwrap .el-input__prefix .el-icon) { color: var(--meta); font-size: 15px; }
.hctrl { display: flex; align-items: center; gap: 8px; flex: none; margin-left: auto; }

/* 圆形图标按钮 */
:deep(.hicon.el-button) {
  width: 34px; height: 34px; border-radius: 11px;
  border: 1px solid var(--line); background: var(--surface); color: var(--ink);
  --el-button-hover-bg-color: var(--surface2);
  --el-button-hover-border-color: var(--brand2);
  --el-button-hover-text-color: var(--brand);
}
:deep(.hicon.el-button:hover) { border-color: var(--brand2); color: var(--brand); }
:deep(.hicon .el-icon) { font-size: 17px; }

/* 未读进度环 */
.unreadpill {
  display: flex; align-items: center; gap: 6px; flex: none;
  padding: 4px 12px 4px 6px; border-radius: 999px;
  background: var(--surface2); border: 1px solid var(--line);
  font-size: 12.5px; color: var(--meta); font-weight: 700;
}
.unreadpill b { color: var(--ink); font-size: 13px; }
:deep(.unreadpill .el-progress) { line-height: 1; }

/* 登录按钮（文字型） */
:deep(.loginbtn) { border-radius: 12px; font-weight: 700; }

/* 用户菜单触发器 */
.userchip {
  display: inline-flex; align-items: center; gap: 7px; max-width: 168px;
  padding: 6px 11px; border-radius: 12px; border: 1px solid var(--line2);
  background: var(--surface); color: var(--ink); font-size: 13px; font-weight: 700;
  cursor: pointer; transition: all 0.18s;
}
.userchip:hover { border-color: var(--brand2); background: var(--brand-soft); }
.userchip .udot { width: 8px; height: 8px; border-radius: 50%; background: var(--brand2); flex: none; }
.userchip .uchev { opacity: 0.6; }

@media (max-width: 760px) {
  .hrow { flex-wrap: wrap; padding: 8px 14px; gap: 8px; }
  .brand > div { display: none; }
  .brand { gap: 0; }
  /* 缩小尺寸，让 logo + 控件行在 375px 宽下仍为单行 */
  .logo { width: 32px; height: 32px; border-radius: 10px; }
  .hctrl { gap: 6px; }
  :deep(.hicon.el-button) { width: 28px; height: 28px; border-radius: 9px; }
  :deep(.hicon .el-icon) { font-size: 15px; }
  .unreadpill { padding: 3px 10px 3px 5px; }
  .searchwrap { order: 3; flex-basis: 100%; max-width: none; }
  .unreadpill .lbl { display: none; }
}
</style>

<style>
/* 视图弹层（teleport 到 body，scoped 不生效） */
.viewspop.el-popover {
  padding: 14px !important; border-radius: 16px !important;
}
.viewspop .vp-title {
  font-size: 13px; font-weight: 800; margin: 0 0 10px;
  display: flex; align-items: center; gap: 7px;
}
.viewspop .vlist { display: flex; flex-direction: column; gap: 6px; margin-bottom: 12px; max-height: 220px; overflow-y: auto; }
.viewspop .vitem {
  display: flex; align-items: center; gap: 6px; padding: 8px 10px; border-radius: 10px;
  border: 1px solid var(--el-border-color); background: var(--el-fill-color-light);
  transition: all 0.18s;
}
.viewspop .vitem:hover { border-color: var(--el-color-primary-light-5); }
.viewspop .vname { flex: 1; min-width: 0; font-size: 13px; font-weight: 700; cursor: pointer; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--el-text-color-primary); }
.viewspop .vdesc { font-size: 10.5px; color: var(--el-text-color-secondary); display: block; font-weight: 500; white-space: normal; }
.viewspop .vempty { font-size: 12px; color: var(--el-text-color-secondary); padding: 6px 2px 12px; }
.viewspop .vsave { display: flex; gap: 6px; }
.viewspop .vsave .el-input { flex: 1; }

/* 用户下拉菜单头部 */
.umname { display: flex; align-items: center; gap: 10px; padding: 6px 10px 10px; border-bottom: 1px solid var(--el-border-color-light); margin-bottom: 6px; }
.umname .ubig {
  width: 34px; height: 34px; border-radius: 11px; flex: none; display: grid; place-items: center;
  background: linear-gradient(135deg, var(--el-color-primary), var(--el-color-primary-light-3)); color: #fff; font-size: 15px; font-weight: 800;
}
.umname .umeta { display: flex; flex-direction: column; min-width: 0; }
.umname b { font-size: 13.5px; color: var(--el-text-color-primary); }
.umname small { font-size: 10.5px; color: var(--el-text-color-secondary); }
.umout { color: var(--el-color-danger) !important; }
</style>
