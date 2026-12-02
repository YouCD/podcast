<template>
  <main class="rvp" :data-theme="store.theme" :class="{ boot, 'player-open': showPlayer }">
    <!-- ============ 顶部栏（与阅读列表同款） ============ -->
    <header class="topstack">
      <div class="hrow">
        <div class="brand">
          <img class="logo" src="/assets/favicon.png" alt="" aria-hidden="true" />
          <div>
            <h1>Podcast · 智能报告</h1>
            <div class="date">{{ todayLabel }}</div>
          </div>
        </div>
        <div class="hctrl">
          <el-tooltip content="返回阅读列表" placement="bottom">
            <el-button circle class="hicon" aria-label="返回阅读列表" @click="router.push({ name: 'read_list' })">
              <el-icon><Back /></el-icon>
            </el-button>
          </el-tooltip>
        </div>
      </div>
    </header>

    <div class="rwrap">
      <!-- 日报 / 周报 -->
      <el-radio-group
        class="fgroup"
        role="tablist"
        aria-label="报告类型"
        :model-value="currentTab"
        @change="(v: string | number | boolean) => switchTab(Number(v))"
      >
        <el-radio-button :value="1">日报</el-radio-button>
        <el-radio-button :value="2">周报</el-radio-button>
      </el-radio-group>

      <el-button
        v-if="showButton"
        type="primary"
        round
        class="genbtn"
        :icon="DataAnalysis"
        @click="genDailyReport(0)"
      >{{ genDailyReportStr }}</el-button>

      <div class="reports" v-if="reports.length > 0">
        <article
          class="rpt"
          v-for="(report, i) in reports"
          :key="report.id"
          :style="{ '--i': i }"
        >
          <div class="rpt-head">
            <h2 class="rpt-title" @click="viewReportDetail(report.id)">
              {{ report.question }}
            </h2>
            <el-tooltip
              :content="report.podcast_mp3_url != '' ? '播放播客' : '生成播客'"
              placement="top"
            >
              <el-button
                v-if="currentTab == 1"
                circle
                class="podbtn"
                :class="{ ready: report.podcast_mp3_url != '' }"
                :aria-label="report.podcast_mp3_url != '' ? '播放播客' : '生成播客'"
                @click.stop="playerPodcast(report)"
              ><span class="iconfont">{{ iconHandel(report) }}</span></el-button>
            </el-tooltip>
          </div>
          <div class="rpt-meta">
            <span v-if="currentTab === 2" class="m">日期范围: {{ report.time_array }}</span>
            <span class="m">生成时间: {{ moment(report.created_at).format("MM-DD HH:mm:ss") }}</span>
          </div>
        </article>
      </div>

      <div class="empty" v-else>
        <LoadingView2 v-if="loading" />
        <el-empty v-else description="暂无报告数据" />
      </div>
    </div>

    <!-- 底部播客播放器 -->
    <div class="audio-player-container" v-show="showPlayer && audioList.length > 0">
      <AudioPlayer
        ref="audioPlayerRef"
        :audio-data="audioList[0]"
        :auto-play="true"
        @ended="endedHandler"
        @close="togglePlayer"
        @time-update="onTimeUpdate"
        :icon-style="{ color: 'var(--ink)', fontSize: '20px' }"
      />
    </div>
  </main>
</template>

<script setup lang="ts">
import {
  computed,
  nextTick,
  onActivated,
  onBeforeUnmount,
  onDeactivated,
  onMounted,
  ref,
  watch,
} from "vue";
import { Back, DataAnalysis } from "@element-plus/icons-vue";
import { fetchReports, genDailyReport } from "@/api/reports";
import type { Report } from "@/types/types";
import moment from "moment";
import LoadingView2 from "@/components/LoadingView2.vue";
import { iconHandel } from "@/util/tools.ts";
import AudioPlayer from "@/components/AudioPlayer.vue";
import useReadListStore from "@/stores/readList.ts";
import router from "@/router";

/* ================= 主题（与阅读列表共享） ================= */
const store = useReadListStore();
const boot = ref(true);
let bootTimer: ReturnType<typeof setTimeout> | undefined;
const todayLabel = computed(() => {
  const d = new Date();
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`;
});

const reports = ref<Report[]>([]);
const loading = ref<boolean>(true);
const currentTab = ref<number>(1); // 默认显示日报
const genDailyReportStr = ref<string>("生成报告"); // 默认显示周报

// 获取报告列表
const loadReports = async () => {
  try {
    loading.value = true;
    reports.value = await fetchReports(currentTab.value);
  } catch (error) {
    console.error("获取报告列表失败:", error);
  } finally {
    loading.value = false;
  }
};

const switchTab = (tab: number) => {
  currentTab.value = tab;
};

const viewReportDetail = (id: number) => {
  const apiUrl = import.meta.env.VITE_APP_API_URL || "http://localhost:8080";
  window.open(`${apiUrl}/api/reports/${id}/llm_result`, "_blank");
};

// 监听标签页变化
watch(currentTab, () => {
  loadReports();
});

const showButton = computed(() => {
  // 只有在日报(tab=1)且不处于加载状态时才考虑显示按钮
  if (currentTab.value == 1 && !loading.value) {
    if (reports.value.length > 0) {
      let first_report = reports.value[0];
      let d = moment().subtract(1, "days").format("YYYY-MM-DD");
      if (first_report!.question.indexOf(d) == -1) {
        genDailyReportStr.value = "立即生成";
        return true;
      } else {
        return false;
      }
    }
  }
  return false;
});

onMounted(() => {
  loadReports();
  window.scrollTo(0, 0);
  bootTimer = setTimeout(() => (boot.value = false), 900);
});

onDeactivated(() => {
  // 当组件被 keep-alive 缓存时，暂停音频播放
  pauseAudioOnDeactivated();
});

onActivated(() => {
  // 当从缓存恢复时不需要特殊处理，AudioPlayer会保持自己的状态
});

// 定义音频项的类型，符合 vue-audio-player 组件的要求
interface AudioItem {
  src: string; // 音频文件的 URL
  title: string; // 音频标题
  album?: string; // 专辑名称（可选）
  artist?: string; // 艺术家（可选）
  cover?: string; // 封面图片 URL（可选）
}

const currentPodcast = ref<Report>();
const audioPlayerRef = ref();
const showPlayer = ref<boolean>(false);
const audioList = ref<AudioItem[]>([]);

// 添加用于存储播放位置的引用
const currentPosition = ref<number>(0);

// 计算属性，安全地解析 llm_result
const playedPodcasts = computed(() => {
  return new Set();
});

const playerPodcast = async (p: Report) => {
  if (p.podcast_mp3_url == "") {
    const result = await genDailyReport(p.id);
    // 如果返回了 HTML 内容，在新窗口中打开
    if (result) {
      // 使用 Blob URL 方式打开 HTML 内容（现代方法，避免使用 document.write）
      const blob = new Blob([result], { type: "text/html" });
      const url = URL.createObjectURL(blob);
      window.open(url, "_blank");
      // 可选：在页面卸载时清理 URL
      setTimeout(() => URL.revokeObjectURL(url), 60000);
    }

    return;
  }
  // 先确保播放器是关闭状态，避免状态冲突
  showPlayer.value = false;

  // 在下一个tick中初始化新的音频
  nextTick(() => {
    // 先清空音频列表
    const apiUrl = import.meta.env.VITE_APP_API_URL;
    audioList.value = [];
    audioList.value.push({
      src: `${apiUrl}/api/reports/${p.id}/play`,
      title: p.question,
      album: p.question,
    });
    currentPodcast.value = p;

    // 检查是否有保存的播放位置
    const savedPosition = localStorage.getItem(`podcast-position-${p.id}`);
    if (savedPosition) {
      // 设置播放位置为保存的时间减去10秒
      currentPosition.value = Math.max(0, parseFloat(savedPosition) - 10);
    } else {
      currentPosition.value = 0;
    }

    // 缓存已播放的播客
    cacheToLocalStorage(p.id);

    showPlayer.value = true;

    // 在下一个tick中设置播放位置
    nextTick(() => {
      if (audioPlayerRef.value && currentPosition.value > 0) {
        // 使用audioPlayer的暴露方法设置播放位置
        audioPlayerRef.value.setCurrentTime(currentPosition.value);
      }
    });
  });
};

//  缓存已播放的播客
const cacheToLocalStorage = (id: number) => {
  // 缓存已播放的播客 MD5
  playedPodcasts.value.add(id);
};
const togglePlayer = () => {
  // 保存当前播放位置
  if (audioPlayerRef.value && currentPodcast.value) {
    const currentTime = audioPlayerRef.value.getCurrentTime();
    localStorage.setItem(
      `podcast-position-${currentPodcast.value.id}`,
      currentTime.toString(),
    );
  }

  // 先隐藏播放器再清空列表
  showPlayer.value = false;
  setTimeout(() => {
    audioList.value = [];
    currentPosition.value = 0; // 重置当前位置
  }, 50);
};

const endedHandler = () => {
  if (currentPodcast.value) {
    // 播放完成后清除保存的位置
    localStorage.removeItem(`podcast-position-${currentPodcast.value.id}`);

    if (currentPodcast.value.question) {
      // 可以在这里添加播放结束后的处理逻辑
      console.log("Audio playback ended for:", currentPodcast.value.question);
    }
  }
};

// 在组件停用前暂停音频播放
const pauseAudioOnDeactivated = () => {
  // AudioPlayer组件内部会处理自己的状态
};

// 在组件卸载前正确清理音频播放器
const cleanupAudioPlayer = () => {
  // AudioPlayer组件内部会处理自己的状态
  showPlayer.value = false;
  audioList.value = [];
};

onBeforeUnmount(() => {
  cleanupAudioPlayer();
  if (bootTimer) clearTimeout(bootTimer);
});

// 实现处理音频播放时间更新的方法
const onTimeUpdate = (time: number) => {
  // 更新当前播放位置
  currentPosition.value = time;
  // 可以在这里处理音频播放时间更新的逻辑
  // 例如：记录播放位置、更新进度条等
  // console.log("当前播放时间:", time);
};
</script>

<style scoped>
@import "../assets/icon.css";

/* ============ 主题令牌（与阅读列表一致） ============ */
.rvp {
  --bg: #f3f2fa; --surface: #ffffff; --surface2: #f7f6fd; --overlay: #fbfaff;
  --ink: #201f33; --meta: #5b5972; --line: #e4e2f2; --line2: #d6d3ec;
  --brand: #6d28d9; --brand2: #8b5cf6; --brand-soft: #ede9fe;
  --amber: #d97706; --amberink: #b45309;
  --greenink: #047857; --redink: #be123c;
  --scrim: rgba(24, 20, 50, 0.45);
  --shadow: 0 12px 32px rgba(60, 40, 140, 0.12);
  --shadow-sm: 0 2px 10px rgba(60, 40, 140, 0.08);
  /* Element Plus 基础色令牌 → 页面调色板（浅色用亮紫，避免深紫浑浊感） */
  --el-color-primary: #7c3aed;
  --el-color-primary-light-3: #8b5cf6;
  --el-color-primary-light-5: #a78bfa;
  --el-color-primary-light-7: #c4b5fd;
  --el-color-primary-light-8: #ddd6fe;
  --el-color-primary-light-9: #ede9fe;
  --el-color-primary-dark-2: #5b21b6;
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
  --el-fill-color-blank: var(--surface);
  --el-box-shadow: var(--shadow);
  --el-box-shadow-light: var(--shadow-sm);
  --el-overlay-color: var(--scrim);
  min-height: 100vh;
  background:
    radial-gradient(1100px 500px at 85% -10%, color-mix(in srgb, var(--brand) 7%, transparent), transparent 60%),
    var(--bg);
  color: var(--ink);
  font-size: 15px;
  line-height: 1.6;
  transition: background 0.35s, color 0.35s;
}
/* 播放器展开时预留底部栏空间，避免遮挡最后一条报告 */
.rvp.player-open { padding-bottom: 130px; }
.rvp[data-theme="dark"] {
  --bg: #131226; --surface: #1d1c33; --surface2: #242342; --overlay: #201f3a;
  --ink: #edeaf8; --meta: #a6a2c4; --line: #32305a; --line2: #3d3b6e;
  --brand: #8b5cf6; --brand2: #a78bfa; --brand-soft: #2b2650;
  --amberink: #fcd34d; --greenink: #6ee7b7; --redink: #fda4af;
  --scrim: rgba(5, 4, 18, 0.62);
  --shadow: 0 12px 32px rgba(0, 0, 0, 0.45);
  --shadow-sm: 0 2px 10px rgba(0, 0, 0, 0.35);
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
  --el-fill-color-blank: var(--surface);
  --el-overlay-color: var(--scrim);
}

/* ============ Element Plus 组件外观 ============ */
/* 圆形图标按钮（顶部栏） */
.rvp :deep(.hicon.el-button) {
  width: 34px; height: 34px; border-radius: 11px;
  border: 1px solid var(--line); background: var(--surface); color: var(--ink);
  --el-button-hover-bg-color: var(--surface2);
  --el-button-hover-border-color: var(--brand2);
  --el-button-hover-text-color: var(--brand);
}
.rvp :deep(.hicon.el-button:hover) { border-color: var(--brand2); color: var(--brand); }
.rvp :deep(.hicon .el-icon) { font-size: 17px; }

/* 日报/周报：ElRadioGroup 药丸样式 */
.rvp :deep(.fgroup.el-radio-group) { display: inline-flex; gap: 8px; margin-bottom: 16px; }
.rvp :deep(.fgroup .el-radio-button) { margin: 0; height: auto; }
.rvp :deep(.fgroup .el-radio-button__inner) {
  padding: 7px 18px; border-radius: 999px; min-height: unset; height: auto;
  border: 1px solid var(--line2); background: var(--surface); color: var(--meta);
  font-size: 13px; font-weight: 700; box-shadow: none; line-height: 1.4;
  transition: all 0.18s;
}
.rvp :deep(.fgroup .el-radio-button__inner:hover) { border-color: var(--brand2); color: var(--brand); }
.rvp :deep(.fgroup .el-radio-button.is-active .el-radio-button__inner) {
  background: var(--brand-soft); border-color: var(--brand2); color: var(--brand); box-shadow: none;
}
.rvp[data-theme="dark"] :deep(.fgroup .el-radio-button.is-active .el-radio-button__inner) { color: var(--brand2); }

/* 立即生成按钮：品牌渐变 */
.rvp :deep(.genbtn.el-button) {
  margin: 0 auto 16px; width: fit-content; border-radius: 999px;
  background: linear-gradient(135deg, var(--brand), var(--brand2));
  border: none; box-shadow: var(--shadow-sm);
  font-size: 13.5px; font-weight: 700;
  --el-button-hover-bg-color: transparent;
  --el-button-hover-border-color: transparent;
  --el-button-hover-text-color: #fff;
}
.rvp :deep(.genbtn.el-button:hover) { filter: brightness(1.08); transform: translateY(-1px); }

/* 播客按钮 */
.rvp :deep(.podbtn.el-button) {
  width: 38px; height: 38px; border-radius: 12px;
  border: 1px solid var(--line2); background: var(--surface2); color: var(--meta);
  --el-button-hover-bg-color: var(--surface2);
  --el-button-hover-border-color: var(--brand2);
  --el-button-hover-text-color: var(--brand);
}
.rvp :deep(.podbtn .iconfont) { font-size: 20px; line-height: 1; }
.rvp :deep(.podbtn:hover) { border-color: var(--brand2); color: var(--brand); }
.rvp :deep(.podbtn.ready) { color: var(--brand2); border-color: var(--brand2); }

/* ============ 顶部栏 ============ */
.topstack {
  position: sticky; top: 0; z-index: 50;
  background: color-mix(in srgb, var(--bg) 82%, transparent);
  backdrop-filter: blur(14px) saturate(1.4);
  -webkit-backdrop-filter: blur(14px) saturate(1.4);
  border-bottom: 1px solid var(--line);
}
.hrow {
  max-width: 860px; margin: 0 auto; padding: 12px 20px 10px;
  display: flex; align-items: center; gap: 14px;
}
.brand { display: flex; align-items: center; gap: 11px; flex: none; }
.logo {
  width: 38px; height: 38px; border-radius: 13px; display: block;
  box-shadow: var(--shadow-sm);
}
.brand h1 { font-size: 16.5px; font-weight: 800; margin: 0; letter-spacing: 0.2px; }
.brand .date { font-size: 11.5px; color: var(--meta); font-weight: 600; }
.hctrl { margin-left: auto; display: flex; align-items: center; gap: 8px; flex: none; }

/* ============ 内容区 ============ */
.rwrap { max-width: 860px; margin: 0 auto; padding: 20px 20px 40px; }

.reports { display: flex; flex-direction: column; gap: 12px; }
.rpt {
  background: var(--surface); border: 1px solid var(--line); border-radius: 16px;
  padding: 16px 18px; box-shadow: var(--shadow-sm);
  transition: border-color 0.18s, transform 0.18s, box-shadow 0.18s;
}
.rpt:hover {
  border-color: var(--brand2); transform: translateY(-2px); box-shadow: var(--shadow);
}
.rpt-head { display: flex; align-items: center; gap: 12px; }
.rpt-title {
  flex: 1; min-width: 0; margin: 0; font-size: 15.5px; font-weight: 750;
  line-height: 1.45; cursor: pointer; color: var(--ink);
  overflow-wrap: anywhere;
}
.rpt-title:hover { color: var(--brand); }
.rpt-meta { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; margin-top: 8px; }
.rpt-meta .m { font-size: 12px; color: var(--meta); font-weight: 600; }

/* ============ 空状态 ============ */
.empty { padding: 30px 0; }

/* ============ 底部播客播放器 ============ */
.audio-player-container {
  position: fixed; bottom: 0; left: 0; width: 100%; z-index: 1000;
  background: var(--overlay); border-top: 1px solid var(--line2);
  backdrop-filter: blur(14px) saturate(1.4);
  -webkit-backdrop-filter: blur(14px) saturate(1.4);
  box-shadow: 0 -6px 24px rgba(0, 0, 0, 0.12);
  box-sizing: border-box;
}

/* ============ 入场编排 ============ */
@keyframes rvrise { from { opacity: 0; transform: translateY(16px); } }
.rvp.boot .topstack { animation: rvrise 0.5s 0.05s both; }
.rvp.boot .rwrap { animation: rvrise 0.5s 0.12s both; }
.rvp.boot .rpt { animation: rvrise 0.5s calc(0.18s + var(--i) * 0.06s) both; }

/* ============ 响应式 ============ */
@media (max-width: 640px) {
  .hrow { padding: 10px 14px 8px; }
  .brand h1 { font-size: 15px; }
  .rwrap { padding: 16px 14px 30px; }
  .rpt { padding: 14px; }
}
@media (prefers-reduced-motion: reduce) {
  .rvp.boot .topstack, .rvp.boot .rwrap, .rvp.boot .rpt { animation: none; }
}
</style>
