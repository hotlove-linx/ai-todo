<template>
  <aside class="sidebar">
    <!-- User Info -->
    <div class="user-section">
      <div class="user-info" @click="showUserMenu = !showUserMenu">
        <div class="user-avatar">{{ getInitials(authStore.username) }}</div>
        <span class="user-name">{{ authStore.username }}</span>
        <ChevronDown :size="14" class="user-chevron" />
      </div>
      <div v-if="showUserMenu" class="user-menu" @click="showUserMenu = false">
        <div class="menu-item" @click="$router.push('/settings')">
          <Settings :size="16" />
          <span>修改密码</span>
        </div>
        <div class="menu-item menu-item-danger" @click="handleLogout">
          <LogOut :size="16" />
          <span>退出登录</span>
        </div>
      </div>
    </div>

    <!-- Quick Filters -->
    <nav class="nav-section">
      <div
        class="nav-item"
        :class="{ active: currentView === 'all' }"
        @click="switchView('all')"
      >
        <ListTodo :size="18" />
        <span>全部任务</span>
      </div>
      <div
        class="nav-item"
        :class="{ active: currentView === 'today' }"
        @click="switchView('today')"
      >
        <CalendarDays :size="18" />
        <span>今天</span>
      </div>
      <div
        class="nav-item"
        :class="{ active: currentView === 'week' }"
        @click="switchView('week')"
      >
        <CalendarRange :size="18" />
        <span>本周</span>
      </div>
      <div
        class="nav-item"
        :class="{ active: currentView === 'deleted' }"
        @click="switchView('deleted')"
      >
        <Trash2 :size="18" />
        <span>已删除</span>
      </div>
    </nav>

    <div class="divider" />

    <!-- Categories -->
    <div class="category-section">
      <div class="section-header">
        <span class="section-title">分类</span>
        <button class="add-btn" @click="showAddCategory = true" title="新建分类">
          <Plus :size="16" />
        </button>
      </div>

      <!-- Add Category Inline -->
      <div v-if="showAddCategory" class="category-add-form">
        <div class="color-dot-btn" :style="{ background: newCategoryColor }" @click="showColorPicker = !showColorPicker" />
        <input
          ref="categoryInput"
          v-model="newCategoryName"
          class="category-input"
          placeholder="分类名称"
          maxlength="20"
          @keyup.enter="addCategory"
          @keyup.escape="cancelAddCategory"
        />
        <button class="icon-btn" @click="addCategory"><Check :size="14" /></button>
        <button class="icon-btn" @click="cancelAddCategory"><X :size="14" /></button>
      </div>
      <div v-if="showColorPicker" class="color-picker">
        <div
          v-for="c in PRESET_COLORS"
          :key="c"
          class="color-option"
          :class="{ selected: newCategoryColor === c }"
          :style="{ background: c }"
          @click="newCategoryColor = c; showColorPicker = false"
        />
      </div>

      <div
        v-for="cat in categoryStore.categories"
        :key="cat.id"
        class="nav-item category-item"
        :class="{ active: currentView === 'category' && categoryStore.selectedCategoryId === cat.id }"
        @click="selectCategory(cat)"
        @mouseenter="hoveredCategory = cat.id"
        @mouseleave="hoveredCategory = null"
      >
        <span class="category-dot" :style="{ background: cat.color }" />
        <span class="category-name">{{ cat.name }}</span>
        <div v-if="hoveredCategory === cat.id && !cat.is_default" class="category-actions" @click.stop>
          <button class="icon-btn-sm" @click="startEditCategory(cat)" title="编辑">
            <Pencil :size="12" />
          </button>
          <button class="icon-btn-sm" @click="confirmDeleteCategory(cat)" title="删除">
            <Trash2 :size="12" />
          </button>
        </div>
      </div>
    </div>

    <div class="sidebar-footer">
      <div class="divider" />
      <div class="nav-item" :class="{ active: $route.path === '/stats' }" @click="$router.push('/stats')">
        <BarChart2 :size="18" />
        <span>统计</span>
      </div>
      <div class="nav-item" :class="{ active: $route.path === '/settings' }" @click="$router.push('/settings')">
        <SettingsIcon :size="18" />
        <span>设置</span>
      </div>
    </div>

    <!-- Edit Category Modal -->
    <Modal :visible="editingCategory !== null" title="编辑分类" :width="400" :closable="true" @close="editingCategory = null">
      <div class="form-group">
        <label>分类名称</label>
        <input v-model="editCategoryName" class="input" maxlength="20" />
      </div>
      <div class="form-group">
        <label>颜色</label>
        <div class="color-picker inline">
          <div
            v-for="c in PRESET_COLORS"
            :key="c"
            class="color-option"
            :class="{ selected: editCategoryColor === c }"
            :style="{ background: c }"
            @click="editCategoryColor = c"
          />
        </div>
      </div>
      <template #footer>
        <button class="btn btn-secondary" @click="editingCategory = null">取消</button>
        <button class="btn btn-primary" @click="saveEditCategory">保存</button>
      </template>
    </Modal>

    <!-- Confirm Delete -->
    <ConfirmModal
      :visible="deletingCategory !== null"
      title="删除分类"
      :message="`确定要删除分类「${deletingCategory?.name}」吗？该分类下的任务将归入默认分类。`"
      confirm-text="删除"
      :danger="true"
      @confirm="doDeleteCategory"
      @cancel="deletingCategory = null"
    />

    <!-- Confirm Logout -->
    <ConfirmModal
      :visible="showLogoutConfirm"
      title="退出登录"
      message="确定要退出登录吗？"
      confirm-text="退出"
      :danger="true"
      @confirm="doLogout"
      @cancel="showLogoutConfirm = false"
    />
  </aside>
</template>

<script setup lang="ts">
import { ref, nextTick, onMounted } from 'vue'
import {
  ChevronDown, ListTodo, CalendarDays, CalendarRange, Trash2,
  Plus, Check, X, Pencil, BarChart2, Settings as SettingsIcon,
  LogOut, Settings,
} from 'lucide-vue-next'
import { useAuthStore } from '../stores/auth'
import { useCategoryStore } from '../stores/category'
import { useNotificationStore } from '../stores/notification'
import Modal from './Modal.vue'
import ConfirmModal from './ConfirmModal.vue'
import { getInitials, PRESET_COLORS } from '../utils'
import type { Category } from '../types'

const emit = defineEmits<{
  viewChange: [view: string, categoryId?: number]
}>()

const authStore = useAuthStore()
const categoryStore = useCategoryStore()
const notify = useNotificationStore()

const currentView = ref('all')
const showUserMenu = ref(false)
const showLogoutConfirm = ref(false)
const hoveredCategory = ref<number | null>(null)

// Add Category
const showAddCategory = ref(false)
const newCategoryName = ref('')
const newCategoryColor = ref(PRESET_COLORS[0])
const showColorPicker = ref(false)
const categoryInput = ref<HTMLInputElement>()

// Edit Category
const editingCategory = ref<Category | null>(null)
const editCategoryName = ref('')
const editCategoryColor = ref('')

// Delete Category
const deletingCategory = ref<Category | null>(null)

onMounted(() => {
  categoryStore.fetchCategories()
})

function switchView(view: string) {
  currentView.value = view
  categoryStore.selectCategory(null)
  emit('viewChange', view)
}

function selectCategory(cat: Category) {
  currentView.value = 'category'
  categoryStore.selectCategory(cat.id)
  emit('viewChange', 'category', cat.id)
}

async function addCategory() {
  const name = newCategoryName.value.trim()
  if (!name) return
  try {
    await categoryStore.createCategory(name, newCategoryColor.value)
    notify.success('分类已创建')
    cancelAddCategory()
  } catch (e: any) {
    notify.error('创建失败', e.message)
  }
}

function cancelAddCategory() {
  showAddCategory.value = false
  newCategoryName.value = ''
  newCategoryColor.value = PRESET_COLORS[0]
  showColorPicker.value = false
}

function startEditCategory(cat: Category) {
  editingCategory.value = cat
  editCategoryName.value = cat.name
  editCategoryColor.value = cat.color
}

async function saveEditCategory() {
  if (!editingCategory.value) return
  try {
    await categoryStore.updateCategory(editingCategory.value.id, {
      name: editCategoryName.value.trim(),
      color: editCategoryColor.value,
    })
    notify.success('分类已更新')
    editingCategory.value = null
  } catch (e: any) {
    notify.error('更新失败', e.message)
  }
}

function confirmDeleteCategory(cat: Category) {
  deletingCategory.value = cat
}

async function doDeleteCategory() {
  if (!deletingCategory.value) return
  try {
    await categoryStore.deleteCategory(deletingCategory.value.id)
    notify.success('分类已删除')
    deletingCategory.value = null
  } catch (e: any) {
    notify.error('删除失败', e.message)
  }
}

function handleLogout() {
  showLogoutConfirm.value = true
}

function doLogout() {
  showLogoutConfirm.value = false
  authStore.logout()
}
</script>

<style scoped>
.sidebar {
  width: 240px;
  height: 100%;
  background: var(--bg-light);
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.user-section {
  padding: 16px;
  position: relative;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px;
  border-radius: var(--radius-btn);
  cursor: pointer;
  transition: background 0.15s;
}

.user-info:hover {
  background: var(--divider-light);
}

.user-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: var(--primary);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 16px;
  flex-shrink: 0;
}

.user-name {
  flex: 1;
  font-weight: 500;
  color: var(--text-title);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.user-chevron {
  color: var(--text-secondary);
}

.user-menu {
  position: absolute;
  top: 72px;
  left: 16px;
  right: 16px;
  background: white;
  border-radius: var(--radius-btn);
  box-shadow: var(--shadow-md);
  z-index: 100;
  padding: 4px;
}

.menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  color: var(--text-body);
  transition: background 0.15s;
}

.menu-item:hover {
  background: var(--divider-light);
}

.menu-item-danger {
  color: var(--error);
}

.nav-section {
  padding: 0 8px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 36px;
  padding: 0 12px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  color: var(--text-body);
  transition: all 0.15s;
  position: relative;
}

.nav-item:hover {
  background: var(--divider-light);
}

.nav-item.active {
  background: var(--primary-light);
  color: var(--primary);
}

.divider {
  height: 1px;
  background: var(--border);
  margin: 8px 16px;
}

.category-section {
  flex: 1;
  overflow-y: auto;
  padding: 0 8px;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 12px;
  margin-bottom: 4px;
}

.section-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.add-btn {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 2px;
  border-radius: 4px;
  display: flex;
  align-items: center;
}

.add-btn:hover {
  background: var(--divider-light);
  color: var(--primary);
}

.category-add-form {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px;
}

.color-dot-btn {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  cursor: pointer;
  flex-shrink: 0;
  border: 2px solid white;
  box-shadow: 0 0 0 1px var(--border);
}

.category-input {
  flex: 1;
  height: 28px;
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 0 8px;
  font-size: 13px;
  outline: none;
  min-width: 0;
}

.category-input:focus {
  border-color: var(--primary);
}

.icon-btn {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
  display: flex;
  align-items: center;
}

.icon-btn:hover {
  color: var(--primary);
  background: var(--divider-light);
}

.color-picker {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  padding: 8px 12px;
}

.color-picker.inline {
  padding: 0;
  margin-top: 8px;
}

.color-option {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  cursor: pointer;
  border: 2px solid transparent;
  transition: transform 0.15s;
}

.color-option:hover {
  transform: scale(1.15);
}

.color-option.selected {
  border-color: var(--text-title);
  box-shadow: 0 0 0 2px white inset;
}

.category-item {
  padding-right: 8px;
}

.category-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  flex-shrink: 0;
}

.category-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.category-actions {
  display: flex;
  gap: 2px;
  margin-left: auto;
}

.icon-btn-sm {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 3px;
  border-radius: 4px;
  display: flex;
  align-items: center;
}

.icon-btn-sm:hover {
  color: var(--primary);
  background: rgba(79, 70, 229, 0.1);
}

.sidebar-footer {
  padding: 0 8px 12px;
}

/* Form styles for modal */
.form-group {
  margin-bottom: 16px;
}

.form-group label {
  display: block;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-body);
  margin-bottom: 6px;
}

.input {
  width: 100%;
  height: 40px;
  border: 1px solid var(--border);
  border-radius: var(--radius-input);
  padding: 0 12px;
  font-size: 14px;
  outline: none;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.input:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
}

.btn {
  height: 36px;
  padding: 0 16px;
  border-radius: var(--radius-btn);
  font-size: 14px;
  font-weight: 500;
  border: none;
  cursor: pointer;
  transition: all 0.15s ease;
}

.btn:active { transform: scale(0.98); }
.btn-primary { background: var(--primary); color: white; }
.btn-primary:hover { background: var(--primary-hover); }
.btn-secondary { background: white; color: var(--text-body); border: 1px solid var(--border); }
.btn-secondary:hover { background: var(--divider-light); }
</style>
