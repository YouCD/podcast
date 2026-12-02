<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { usePromptStore } from "@/stores/prompt";
import type { CreatePromptRequest, UpdatePromptRequest } from "@/types/types";
import { getTruncatedData } from "@/util/tools.ts";

// 使用store
const promptStore = usePromptStore();

// 表单相关
const showCreateForm = ref(false);
const showEditForm = ref(false);
const editingId = ref<number | null>(null);

// 折叠状态管理
const expandedPrompts = ref<Set<number>>(new Set());

const formData = ref({
  key_name: "",
  data: "",
});

// 加载数据
const loadData = async () => {
  const success = await promptStore.loadPrompts();
  if (!success) {
    ElMessage.error("加载Prompt列表失败");
  }
};

// 创建Prompt
const handleCreate = async () => {
  if (!formData.value.key_name.trim() || !formData.value.data.trim()) {
    ElMessage.warning("请输入完整的Prompt信息");
    return;
  }

  const requestData: CreatePromptRequest = {
    key_name: formData.value.key_name,
    data: formData.value.data,
  };

  const result = await promptStore.createNewPrompt(requestData);
  if (result) {
    ElMessage.success("Prompt创建成功");
    showCreateForm.value = false;
    resetForm();
  } else {
    ElMessage.error("Prompt创建失败");
  }
};

// 编辑Prompt
const handleEdit = (prompt: any) => {
  editingId.value = prompt.id;
  formData.value.key_name = prompt.key_name;
  formData.value.data = prompt.data;
  showEditForm.value = true;
};

// 更新Prompt
const handleUpdate = async () => {
  if (!editingId.value) return;

  if (!formData.value.key_name.trim() || !formData.value.data.trim()) {
    ElMessage.warning("请输入完整的Prompt信息");
    return;
  }

  const requestData: UpdatePromptRequest = {
    key_name: formData.value.key_name,
    data: formData.value.data,
  };

  const result = await promptStore.updateExistingPrompt(
    editingId.value,
    requestData,
  );
  if (result) {
    ElMessage.success("Prompt更新成功");
    showEditForm.value = false;
    resetForm();
  } else {
    ElMessage.error("Prompt更新失败");
  }
};

// 删除Prompt
const handleDelete = async (id: number) => {
  try {
    await ElMessageBox.confirm("确定要删除这个Prompt吗？", "提示", {
      confirmButtonText: "删除",
      cancelButtonText: "取消",
      type: "warning",
    });
  } catch {
    return; // 用户取消
  }

  const success = await promptStore.deleteExistingPrompt(id);
  if (success) {
    ElMessage.success("Prompt删除成功");
  } else {
    ElMessage.error("Prompt删除失败");
  }
};

// 重置表单
const resetForm = () => {
  formData.value = {
    key_name: "",
    data: "",
  };
  editingId.value = null;
};

// 取消操作
const handleCancel = () => {
  showCreateForm.value = false;
  showEditForm.value = false;
  resetForm();
};

// 格式化时间
const formatTime = (timeString: string) => {
  return new Date(timeString).toLocaleString("zh-CN");
};

// 切换Prompt展开/折叠状态
const toggleExpand = (promptId: number) => {
  if (expandedPrompts.value.has(promptId)) {
    expandedPrompts.value.delete(promptId);
  } else {
    expandedPrompts.value.add(promptId);
  }
};

// 检查Prompt是否展开
const isExpanded = (promptId: number) => {
  return expandedPrompts.value.has(promptId);
};

// 组件挂载时加载数据
onMounted(() => {
  loadData();
});
</script>
<script lang="ts">
import { defineComponent } from "vue";
import { useUserStore } from "@/stores/user.ts";

export default defineComponent({
  async beforeRouteEnter(to, from, next) {
    // 在 beforeRouteEnter 内部使用 useUserStore
    const userStore = useUserStore();
    if (!userStore.isValidAuth) {
      ElMessage.error("请先登录后再使用此功能");
      console.warn("认证失败，令牌可能已过期");
      next("/"); // 使用 next 跳转，而不是 router.push
      return;
    }
    // 需要处理的逻辑
    next();
  },
});
</script>
<template>
  <div class="prompt-container">
    <!-- 头部 -->
    <div class="header">
      <h1>Prompt 管理</h1>
      <el-button type="primary" :loading="promptStore.loading" @click="showCreateForm = true">
        新建Prompt
      </el-button>
    </div>

    <!-- 错误提示 -->
    <el-alert
      v-if="promptStore.error"
      class="error-message"
      type="error"
      :title="promptStore.error"
      show-icon
      closable
      @close="promptStore.clearError()"
    />

    <!-- 加载状态 -->
    <el-skeleton v-if="promptStore.loading" :rows="6" animated />

    <!-- Prompt列表 -->
    <div v-else class="prompt-list">
      <el-empty v-if="!promptStore.hasPrompts" description="暂无Prompt数据" />

      <div
        v-for="prompt in promptStore.prompts"
        :key="prompt.id"
        class="prompt-item"
      >
        <div class="prompt-header">
          <h3>{{ prompt.key_name }}</h3>
          <div class="prompt-actions">
            <el-button size="small" plain @click="handleEdit(prompt)">编辑</el-button>
            <el-button size="small" type="danger" plain @click="handleDelete(prompt.id)">删除</el-button>
          </div>
        </div>
        <div class="prompt-content">
          <div class="content-display" @click="toggleExpand(prompt.id)">
            <highlightjs
              v-if="isExpanded(prompt.id)"
              language="markdown"
              :code="prompt.data"
            />
            <highlightjs
              v-else
              language="markdown"
              :code="getTruncatedData(prompt.data)"
            />
            <div class="expand-indicator">
              {{ isExpanded(prompt.id) ? "收起 ↑" : "展开 ↓" }}
            </div>
          </div>
        </div>
        <div class="prompt-meta">
          <span>创建时间: {{ formatTime(prompt.created_at) }}</span>
          <span>更新时间: {{ formatTime(prompt.updated_at) }}</span>
        </div>
      </div>
    </div>

    <!-- 创建Prompt对话框 -->
    <el-dialog
      v-model="showCreateForm"
      title="新建Prompt"
      width="600px"
      :close-on-click-modal="false"
      @close="resetForm"
    >
      <el-form label-position="top">
        <el-form-item label="Key Name">
          <el-input v-model="formData.key_name" placeholder="请输入Key Name" />
        </el-form-item>
        <el-form-item label="Data">
          <el-input
            v-model="formData.data"
            type="textarea"
            :rows="10"
            placeholder="请输入Prompt内容"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="handleCancel">取消</el-button>
        <el-button type="primary" @click="handleCreate">创建</el-button>
      </template>
    </el-dialog>

    <!-- 编辑Prompt对话框 -->
    <el-dialog
      v-model="showEditForm"
      title="编辑Prompt"
      width="600px"
      :close-on-click-modal="false"
      @close="resetForm"
    >
      <el-form label-position="top">
        <el-form-item label="Key Name">
          <el-input v-model="formData.key_name" placeholder="请输入Key Name" />
        </el-form-item>
        <el-form-item label="Data">
          <el-input
            v-model="formData.data"
            type="textarea"
            :rows="10"
            placeholder="请输入Prompt内容"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="handleCancel">取消</el-button>
        <el-button type="primary" @click="handleUpdate">更新</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.prompt-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header h1 {
  margin: 0;
  color: var(--color-heading);
}

.error-message {
  margin-bottom: 20px;
}

.prompt-list {
  display: grid;
  gap: 20px;
}

.prompt-item {
  border: 1px solid var(--color-border);
  border-radius: 8px;
  padding: 20px;
  background: var(--color-background-soft);
}

.prompt-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.prompt-header h3 {
  margin: 0;
  color: var(--color-heading);
}

.prompt-actions {
  display: flex;
  gap: 10px;
}

.prompt-content {
  margin-bottom: 15px;
}

.content-display {
  cursor: pointer;
  position: relative;
  transition: all 0.3s ease;
  color: gray;
}

.content-display:hover {
  background-color: #f0f0f0;
}

.prompt-content pre {
  white-space: pre-wrap;
  word-wrap: break-word;
  background: #f5f5f5;
  padding: 15px;
  border-radius: 4px;
  font-family: monospace;
  font-size: 14px;
  line-height: 1.5;
  margin: 0;
}

.expand-indicator {
  text-align: center;
  padding: 8px;
  color: #007bff;
  font-size: 12px;
  font-weight: bold;
  background: #e9f5ff;
  border-radius: 0 0 4px 4px;
  transition: all 0.3s ease;
}

.content-display:hover .expand-indicator {
  background: #d0e8ff;
}

.prompt-meta {
  display: flex;
  gap: 20px;
  font-size: 12px;
  color: var(--color-text);
}

@media (max-width: 768px) {
  .prompt-container {
    padding: 10px;
  }

  .header {
    flex-direction: column;
    gap: 15px;
    align-items: stretch;
  }

  .prompt-header {
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }

  .prompt-actions {
    justify-content: flex-end;
  }

  .prompt-meta {
    flex-direction: column;
    gap: 5px;
  }
}
</style>
