<script setup lang="ts">
import { ref, watch } from "vue";
const props = defineProps<{
  modelValue: boolean;
  theme: "light" | "dark";
}>();
const emit = defineEmits<{
  "update:modelValue": [v: boolean];
  submit: [form: { name: string; password: string }];
}>();
const loginForm = ref({ name: "", password: "" });
watch(
  () => props.modelValue,
  (open) => {
    if (open) loginForm.value = { name: "", password: "" };
  },
);
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    class="logindlg"
    :class="{ darklg: theme === 'dark' }"
    title="用户登录"
    width="360px"
    align-center
    :close-on-click-modal="false"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <p class="loginSub">登录后同步你的账号数据</p>
    <el-form label-position="top" @submit.prevent="emit('submit', loginForm)">
      <el-form-item label="用户名">
        <el-input v-model="loginForm.name" placeholder="请输入用户名" autocomplete="username" />
      </el-form-item>
      <el-form-item label="密码">
        <el-input
          v-model="loginForm.password"
          type="password"
          show-password
          placeholder="请输入密码"
          autocomplete="current-password"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" native-type="submit" class="loginbtn-full">登录</el-button>
      </el-form-item>
    </el-form>
  </el-dialog>
</template>

<style>
/* 登录对话框（teleport 到 body，页面变量不可继承，硬编码双主题令牌） */
.logindlg.el-dialog {
  border-radius: 20px;
  background: #fff;
  border-color: #e4e2f2;
  color: #201f33;
  --el-color-primary: #7c3aed;
  --el-color-primary-light-3: #8b5cf6;
  --el-color-primary-light-5: #a78bfa;
  --el-color-primary-light-7: #c4b5fd;
  --el-color-primary-light-8: #ddd6fe;
  --el-color-primary-light-9: #ede9fe;
  --el-color-primary-dark-2: #6d28d9;
  --el-bg-color: #fff;
  --el-bg-color-overlay: #f7f6fd;
  --el-text-color-primary: #201f33;
  --el-text-color-regular: #201f33;
  --el-text-color-secondary: #5b5972;
  --el-text-color-placeholder: #a3a0b8;
  --el-border-color: #e4e2f2;
  --el-border-color-light: #e4e2f2;
  --el-border-color-lighter: #e4e2f2;
  --el-border-color-extra-light: #e4e2f2;
  --el-border-color-dark: #d6d3ec;
  --el-border-color-darker: #d6d3ec;
  --el-fill-color: #f7f6fd;
  --el-fill-color-light: #f7f6fd;
  --el-fill-color-lighter: #f7f6fd;
  --el-fill-color-blank: #fff;
  --el-overlay-color: rgba(24, 20, 50, 0.45);
}
.logindlg.darklg.el-dialog {
  background: #1d1c33;
  border-color: #32305a;
  color: #edeaf8;
  --el-color-primary: #8b5cf6;
  --el-color-primary-light-3: #a78bfa;
  --el-color-primary-light-5: #c4b5fd;
  --el-color-primary-light-7: #ddd6fe;
  --el-color-primary-light-8: #ede9fe;
  --el-color-primary-light-9: #f5f3ff;
  --el-color-primary-dark-2: #6d28d9;
  --el-bg-color: #1d1c33;
  --el-bg-color-overlay: #242342;
  --el-text-color-primary: #edeaf8;
  --el-text-color-regular: #edeaf8;
  --el-text-color-secondary: #a6a2c4;
  --el-text-color-placeholder: #6f6c8f;
  --el-border-color: #32305a;
  --el-border-color-light: #32305a;
  --el-border-color-lighter: #32305a;
  --el-border-color-extra-light: #32305a;
  --el-border-color-dark: #3d3b6e;
  --el-border-color-darker: #3d3b6e;
  --el-fill-color: #242342;
  --el-fill-color-light: #242342;
  --el-fill-color-lighter: #242342;
  --el-fill-color-blank: #1d1c33;
  --el-overlay-color: rgba(5, 4, 18, 0.62);
}
.logindlg.darklg .loginSub { color: #a6a2c4; }
.logindlg.darklg .el-form-item__label { color: #edeaf8; }
.logindlg.darklg .el-input__wrapper {
  background: #242342;
  box-shadow: 0 0 0 1px #32305a inset;
}
.logindlg.darklg .el-input__inner { color: #edeaf8; }
.logindlg.darklg .el-input__inner::placeholder { color: #6f6c8f; }
.logindlg .loginSub { font-size: 12px; color: var(--el-text-color-secondary); margin: 4px 0 16px; }
.logindlg .loginbtn-full {
  width: 100%;
  border: none;
  background: linear-gradient(135deg, #6d28d9, #8b5cf6);
  --el-button-hover-bg-color: transparent;
  --el-button-hover-border-color: transparent;
  --el-button-hover-text-color: #fff;
}
.logindlg .loginbtn-full:hover { filter: brightness(1.08); }
.logindlg .el-dialog__title { font-weight: 800; }
</style>
