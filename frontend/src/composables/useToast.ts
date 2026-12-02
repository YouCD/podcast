import { h } from "vue";
import { ElMessage } from "element-plus";

/**
 * ElMessage 封装：固定在左下角，可选带撤销动作按钮。
 * toast(msg) / toast(msg, "撤销", () => ...)
 */
export function useToast() {
  function toast(msg: string, action?: string, fn?: () => void) {
    if (!action || !fn) {
      ElMessage({ message: msg, duration: 3200, customClass: "rvtoast" });
      return;
    }
    const inst = ElMessage({
      customClass: "rvtoast",
      message: h("span", [
        h("span", msg),
        h(
          "button",
          {
            class: "toastact",
            onClick: (e: MouseEvent) => {
              e.stopPropagation();
              fn();
              inst.close();
            },
          },
          action,
        ),
      ]),
      duration: 5200,
    });
  }
  return { toast };
}
