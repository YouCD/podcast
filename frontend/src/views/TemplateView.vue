<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useTemplateStore } from "@/stores/template";
import type {
  CreateTemplateRequest,
  UpdateTemplateRequest,
} from "@/types/types";
import { getTruncatedData } from "@/util/tools.ts";

// 使用store
const templateStore = useTemplateStore();

// 表单相关
const showCreateForm = ref(false);
const showEditForm = ref(false);
const editingId = ref<number | null>(null);

// 折叠状态管理
const expandedTemplates = ref<Set<number>>(new Set());

const formData = ref({
  key_name: "",
  data: "",
});

// 加载数据
const loadData = async () => {
  const success = await templateStore.loadTemplates();
  if (!success) {
    ElMessage.error("加载Template列表失败");
  }
};

// 创建Template
const handleCreate = async () => {
  if (!formData.value.key_name.trim() || !formData.value.data.trim()) {
    ElMessage.warning("请输入完整的Template信息");
    return;
  }

  const requestData: CreateTemplateRequest = {
    key_name: formData.value.key_name,
    data: formData.value.data,
  };

  const result = await templateStore.createNewTemplate(requestData);
  if (result) {
    ElMessage.success("Template创建成功");
    showCreateForm.value = false;
    resetForm();
  } else {
    ElMessage.error("Template创建失败");
  }
};

// 编辑Template
const handleEdit = (template: any) => {
  editingId.value = template.id;
  formData.value.key_name = template.key_name;
  formData.value.data = template.data;
  showEditForm.value = true;
};

// 更新Template
const handleUpdate = async () => {
  if (!editingId.value) return;

  if (!formData.value.key_name.trim() || !formData.value.data.trim()) {
    ElMessage.warning("请输入完整的Template信息");
    return;
  }

  const requestData: UpdateTemplateRequest = {
    key_name: formData.value.key_name,
    data: formData.value.data,
  };

  const result = await templateStore.updateExistingTemplate(
    editingId.value,
    requestData,
  );
  if (result) {
    ElMessage.success("Template更新成功");
    showEditForm.value = false;
    resetForm();
  } else {
    ElMessage.error("Template更新失败");
  }
};

// 删除Template
const handleDelete = async (id: number) => {
  try {
    await ElMessageBox.confirm("确定要删除这个Template吗？", "提示", {
      confirmButtonText: "删除",
      cancelButtonText: "取消",
      type: "warning",
    });
  } catch {
    return; // 用户取消
  }

  const success = await templateStore.deleteExistingTemplate(id);
  if (success) {
    ElMessage.success("Template删除成功");
  } else {
    ElMessage.error("Template删除失败");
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

// 切换Template展开/折叠状态
const toggleExpand = (templateId: number) => {
  if (expandedTemplates.value.has(templateId)) {
    expandedTemplates.value.delete(templateId);
  } else {
    expandedTemplates.value.add(templateId);
  }
};

// 检查Template是否展开
const isExpanded = (templateId: number) => {
  return expandedTemplates.value.has(templateId);
};

// 格式化时间
const formatTime = (timeString: string) => {
  return new Date(timeString).toLocaleString("zh-CN");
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
  <div class="template-container">
    <!-- 头部 -->
    <div class="header">
      <h1>HTML模板管理</h1>
      <el-button type="primary" :loading="templateStore.loading" @click="showCreateForm = true">
        新建Template
      </el-button>
    </div>

    <!-- 错误提示 -->
    <el-alert
      v-if="templateStore.error"
      class="error-message"
      type="error"
      :title="templateStore.error"
      show-icon
      closable
      @close="templateStore.clearError()"
    />

    <!-- 加载状态 -->
    <el-skeleton v-if="templateStore.loading" :rows="6" animated />

    <!-- Template列表 -->
    <div v-else class="template-list">
      <el-empty v-if="!templateStore.hasTemplates" description="暂无Template数据" />

      <div
        v-for="template in templateStore.templates"
        :key="template.id"
        class="template-item"
      >
        <div class="template-header">
          <h3>{{ template.key_name }}</h3>
          <div class="template-actions">
            <el-button size="small" plain @click="handleEdit(template)">编辑</el-button>
            <el-button size="small" type="danger" plain @click="handleDelete(template.id)">删除</el-button>
          </div>
        </div>
        <div class="template-content">
          <div class="content-display" @click="toggleExpand(template.id)">
            <highlightjs
              v-if="isExpanded(template.id)"
              language="xml"
              :code="template.data"
            />
            <highlightjs
              v-else
              language="xml"
              :code="getTruncatedData(template.data)"
            />
            <div class="expand-indicator">
              {{ isExpanded(template.id) ? "收起 ↑" : "展开 ↓" }}
            </div>
          </div>
        </div>
        <div class="template-meta">
          <span>创建时间: {{ formatTime(template.created_at) }}</span>
          <span>更新时间: {{ formatTime(template.updated_at) }}</span>
        </div>
      </div>
    </div>

    <!-- 创建Template对话框 -->
    <el-dialog
      v-model="showCreateForm"
      title="新建HTML模板"
      width="600px"
      :close-on-click-modal="false"
      @close="resetForm"
    >
      <el-form label-position="top">
        <el-form-item label="Key Name">
          <el-input v-model="formData.key_name" placeholder="请输入Key Name" />
        </el-form-item>
        <el-form-item label="HTML模板内容">
          <el-input
            v-model="formData.data"
            type="textarea"
            :rows="15"
            placeholder="请输入HTML模板内容"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="handleCancel">取消</el-button>
        <el-button type="primary" @click="handleCreate">创建</el-button>
      </template>
    </el-dialog>

    <!-- 编辑Template对话框 -->
    <el-dialog
      v-model="showEditForm"
      title="编辑HTML模板"
      width="600px"
      :close-on-click-modal="false"
      @close="resetForm"
    >
      <el-form label-position="top">
        <el-form-item label="Key Name">
          <el-input v-model="formData.key_name" placeholder="请输入Key Name" />
        </el-form-item>
        <el-form-item label="HTML模板内容">
          <el-input
            v-model="formData.data"
            type="textarea"
            :rows="15"
            placeholder="请输入HTML模板内容"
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
.template-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  min-height: 100vh;
  color: var(--color-text);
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

.template-list {
  display: grid;
  gap: 20px;
}

.template-item {
  border: 1px solid var(--color-border);
  border-radius: 8px;
  padding: 20px;
  background: var(--color-background-soft);
}

.template-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.template-header h3 {
  margin: 0;
  color: var(--color-heading);
}

.template-actions {
  display: flex;
  gap: 10px;
}

.template-content {
  margin-bottom: 15px;
}

.content-display {
  cursor: pointer;
  position: relative;
  transition: all 0.3s ease;
  color: var(--color-text);
}

.content-display:hover {
  background-color: var(--color-code-hover);
}

.template-content pre {
  white-space: pre-wrap;
  word-wrap: break-word;
  background: var(--color-code-bg);
  padding: 15px;
  border-radius: 4px;
  font-family: monospace;
  font-size: 14px;
  line-height: 1.5;
  margin: 0;
}

/* highlight.js 亮色主题的代码块背景在暗色下会是亮色孤岛，跟随主题令牌 */
.template-content :deep(.hljs) {
  background: var(--color-code-bg);
  color: var(--color-text);
}

.expand-indicator {
  text-align: center;
  padding: 8px;
  color: var(--el-color-primary);
  font-size: 12px;
  font-weight: bold;
  background: var(--el-color-primary-light-9);
  border-radius: 0 0 4px 4px;
  transition: all 0.3s ease;
}

.content-display:hover .expand-indicator {
  background: var(--el-color-primary-light-8);
}

.template-meta {
  display: flex;
  gap: 20px;
  font-size: 12px;
  color: var(--color-text);
}

@media (max-width: 768px) {
  .template-container {
    padding: 10px;
  }

  .header {
    flex-direction: column;
    gap: 15px;
    align-items: stretch;
  }

  .template-header {
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }

  .template-actions {
    justify-content: flex-end;
  }

  .template-meta {
    flex-direction: column;
    gap: 5px;
  }
}
</style>
