<script setup lang="ts">
import { ElMessage } from "element-plus";

type DemoType = "success" | "error" | "warning" | "info";

function show(type: DemoType, message: string, duration: number = 3000) {
  ElMessage({ type, message, duration });
}
</script>

<template>
  <div class="demo-container">
    <h1>ElMessage 组件演示</h1>
    <div class="button-group">
      <el-button type="success" @click="show('success', '这是一条成功的消息')">
        成功通知
      </el-button>
      <el-button type="danger" @click="show('error', '这是一条错误的消息')">
        错误通知
      </el-button>
      <el-button type="warning" @click="show('warning', '这是一条警告的消息')">
        警告通知
      </el-button>
      <el-button type="info" @click="show('info', '这是一条信息提示')">
        信息通知
      </el-button>

      <el-button @click="show('success', '这条消息不会自动关闭', 0)">
        常驻通知
      </el-button>

      <el-button @click="show('info', '这条消息会很快消失', 1000)">
        快速消失
      </el-button>
    </div>

    <div class="instructions">
      <h2>使用说明</h2>
      <p>1. ElMessage 是 Element Plus 全局消息提示，在任何地方都可以直接调用</p>
      <p>2. 支持四种类型: success, error, warning, info</p>
      <p>3. 可以设置自动关闭时间（毫秒），设置为 0 则不自动关闭</p>
      <p>4. 用户可以手动关闭通知</p>
    </div>
  </div>
</template>

<style scoped>
.demo-container {
  padding: 20px;
  max-width: 800px;
  margin: 0 auto;
}

.button-group {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin: 20px 0;
}

.instructions {
  margin-top: 30px;
  padding: 20px;
  background-color: #f5f5f5;
  border-radius: 4px;
}

.instructions h2 {
  margin-top: 0;
}

.instructions p {
  margin: 10px 0;
}

@media (prefers-color-scheme: dark) {
  .instructions {
    background-color: #333;
    color: white;
  }
}
</style>
