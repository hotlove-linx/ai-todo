import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as categoryApi from '../api/category'
import type { Category } from '../types'

export const useCategoryStore = defineStore('category', () => {
  const categories = ref<Category[]>([])
  const selectedCategoryId = ref<number | null>(null)

  async function fetchCategories() {
    const res = await categoryApi.getCategories()
    categories.value = res.data.data || []
  }

  async function createCategory(name: string, color: string) {
    const res = await categoryApi.createCategory(name, color)
    categories.value.push(res.data.data)
    return res.data.data
  }

  async function updateCategory(id: number, data: { name?: string; color?: string }) {
    const res = await categoryApi.updateCategory(id, data)
    const idx = categories.value.findIndex((c) => c.id === id)
    if (idx !== -1) categories.value[idx] = res.data.data
  }

  async function deleteCategory(id: number) {
    await categoryApi.deleteCategory(id)
    categories.value = categories.value.filter((c) => c.id !== id)
    if (selectedCategoryId.value === id) selectedCategoryId.value = null
  }

  function selectCategory(id: number | null) {
    selectedCategoryId.value = id
  }

  return { categories, selectedCategoryId, fetchCategories, createCategory, updateCategory, deleteCategory, selectCategory }
})
