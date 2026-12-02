import type { CSSProperties } from "vue";
import type { Rss } from "@/types/types.ts";

/** 阅读页条目：在 Rss 上补充前端展示/本地状态字段 */
export interface ReadItem extends Rss {
  cat: string; // 栏目名（来自 API categories）
  src: string; // 来源（来自 API source）
  pubDate: string; // 发布时间（来自 API date）
  isRead: boolean;
  isStarred: boolean;
  isHidden: boolean;
}

/** 将 API 原始 Rss 映射为阅读页条目，并打本地状态标记 */
export function toReadItem(
  p: Rss,
  s: { read: Set<number>; star: Set<number>; hidden: Set<number> },
): ReadItem {
  return {
    ...p,
    cat: p.categories || "其他",
    src: p.source || "",
    pubDate: p.date,
    isRead: s.read.has(p.id),
    isStarred: s.star.has(p.id),
    isHidden: s.hidden.has(p.id),
  };
}

/** 时间格式化：今天 HH:mm / 昨天 HH:mm / M月D日 */
const dtf = new Intl.DateTimeFormat("zh-CN", {
  timeZone: "Asia/Shanghai",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});
const part = (ts: number, t: string) =>
  dtf.formatToParts(ts).find((x) => x.type === t)?.value ?? "";
const dayKey = (ts: number) => part(ts, "year") + "-" + part(ts, "month") + "-" + part(ts, "day");

export function fmtTime(s: string) {
  const ts = Date.parse(s);
  if (isNaN(ts)) return "";
  const hm = part(ts, "hour") + ":" + part(ts, "minute");
  if (dayKey(ts) === dayKey(Date.now())) return "今天 " + hm;
  if (dayKey(ts) === dayKey(Date.now() - 86400000)) return "昨天 " + hm;
  return parseInt(part(ts, "month"), 10) + "月" + parseInt(part(ts, "day"), 10) + "日";
}

/** 顶栏日期：YYYY年M月D日 星期X */
export function todayLabel() {
  const now = Date.now();
  const wk = ["星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"];
  const w = wk[wk.indexOf(part(now, "weekday"))] ?? "";
  return (
    parseInt(part(now, "year"), 10) +
    "年" +
    parseInt(part(now, "month"), 10) +
    "月" +
    parseInt(part(now, "day"), 10) +
    "日 " +
    w
  );
}

export function esc(s: string) {
  return String(s)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

/** 搜索高亮：转义后把命中的 q 包进 <mark> */
export function hl(t: string, q: string) {
  const query = q.trim().toLowerCase();
  if (!query) return esc(t);
  const lt = t.toLowerCase();
  let out = "";
  let i = 0;
  let idx: number;
  while ((idx = lt.indexOf(query, i)) > -1) {
    out +=
      esc(t.slice(i, idx)) +
      "<mark>" +
      esc(t.slice(idx, idx + query.length)) +
      "</mark>";
    i = idx + query.length;
  }
  return out + esc(t.slice(i));
}

export function filterLabel(k: string) {
  return (
    { all: "全部", unread: "未读", star: "收藏", read: "已读", hidden: "已隐藏" }[
      k
    ] ?? k
  );
}

/** 动态栏目 → 六色槽循环（栏目名哈希取槽，随主题换亮/暗色对） */
const PALETTE: { light: [string, string]; dark: [string, string] }[] = [
  { light: ["#2563eb", "#1d4ed8"], dark: ["#3b82f6", "#93c5fd"] },
  { light: ["#e11d48", "#be123c"], dark: ["#f43f5e", "#fda4af"] },
  { light: ["#7c3aed", "#6d28d9"], dark: ["#8b5cf6", "#c4b5fd"] },
  { light: ["#d97706", "#b45309"], dark: ["#f59e0b", "#fcd34d"] },
  { light: ["#059669", "#047857"], dark: ["#10b981", "#6ee7b7"] },
  { light: ["#c026d3", "#a21caf"], dark: ["#d946ef", "#f0abfc"] },
];
export function catVars(theme: string, c: string): CSSProperties {
  let h = 0;
  for (let i = 0; i < c.length; i++) h = (h * 31 + c.charCodeAt(i)) >>> 0;
  const slot = PALETTE[h % PALETTE.length]!;
  const [cc, cci] = theme === "dark" ? slot.dark : slot.light;
  return { "--cc": cc, "--cci": cci } as CSSProperties;
}
