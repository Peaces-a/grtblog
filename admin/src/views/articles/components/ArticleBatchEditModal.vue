<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { NButton, NCard, NForm, NFormItem, NModal, NSelect } from 'naive-ui'

import { useDiscreteApi } from '@/composables/useDiscreteApi'
import { listCategories, listTags } from '@/services/taxonomy'

import type {
  ArticleBatchTagMode,
  BatchUpdateArticlesPayload,
} from '@/services/articles'
import type { CategoryItem, TagItem } from '@/services/taxonomy'

const props = withDefaults(
  defineProps<{
    open: boolean
    ids: number[]
    loading?: boolean
  }>(),
  { loading: false },
)

const emit = defineEmits<{
  close: []
  submit: [payload: BatchUpdateArticlesPayload]
}>()

const { message } = useDiscreteApi()

type TriState = 'keep' | 'on' | 'off'
type TagModeValue = 'keep' | ArticleBatchTagMode

const CATEGORY_KEEP = '__keep__'
const CATEGORY_CLEAR = '__clear__'

const categoryValue = ref<string | number>(CATEGORY_KEEP)
const tagMode = ref<TagModeValue>('keep')
const tagIds = ref<number[]>([])
const categories = ref<CategoryItem[]>([])
const tags = ref<TagItem[]>([])
const taxonomyLoading = ref(false)

const publishState = ref<TriState>('keep')
const topState = ref<TriState>('keep')
const originalState = ref<TriState>('keep')
const showCoverState = ref<TriState>('keep')
const showCoverHeroState = ref<TriState>('keep')

const categoryOptions = computed(() => [
  { label: '不修改', value: CATEGORY_KEEP },
  { label: '清空分类', value: CATEGORY_CLEAR },
  ...categories.value.map((category) => ({ label: category.name, value: category.id })),
])

const tagModeOptions = [
  { label: '不修改', value: 'keep' },
  { label: '追加标签', value: 'append' },
  { label: '覆盖标签', value: 'replace' },
  { label: '清空标签', value: 'clear' },
]

const tagOptions = computed(() => tags.value.map((tag) => ({ label: tag.name, value: tag.id })))

const booleanOptions = (onLabel: string, offLabel: string) => [
  { label: '不修改', value: 'keep' },
  { label: onLabel, value: 'on' },
  { label: offLabel, value: 'off' },
]

const publishOptions = booleanOptions('发布', '草稿')
const topOptions = booleanOptions('置顶', '取消置顶')
const originalOptions = booleanOptions('原创', '转载')
const showCoverOptions = booleanOptions('开启', '关闭')
const showCoverHeroOptions = booleanOptions('开启', '关闭')

function resetForm() {
  categoryValue.value = CATEGORY_KEEP
  tagMode.value = 'keep'
  tagIds.value = []
  publishState.value = 'keep'
  topState.value = 'keep'
  originalState.value = 'keep'
  showCoverState.value = 'keep'
  showCoverHeroState.value = 'keep'
}

async function loadTaxonomy() {
  taxonomyLoading.value = true
  try {
    const [categoryList, tagList] = await Promise.all([listCategories(), listTags()])
    categories.value = categoryList
    tags.value = tagList
  } catch (error) {
    console.error(error)
    message.error('加载分类或标签失败')
  } finally {
    taxonomyLoading.value = false
  }
}

function handleShowChange(visible: boolean) {
  if (!visible) emit('close')
}

function handleSubmit() {
  if (props.ids.length === 0) return

  const payload: BatchUpdateArticlesPayload = { ids: [...props.ids] }
  let hasChange = false

  if (categoryValue.value === CATEGORY_CLEAR) {
    payload.clearCategory = true
    hasChange = true
  } else if (typeof categoryValue.value === 'number') {
    payload.categoryId = categoryValue.value
    hasChange = true
  }

  if (tagMode.value !== 'keep') {
    payload.tagMode = tagMode.value
    hasChange = true
    if (tagMode.value === 'append' || tagMode.value === 'replace') {
      if (tagIds.value.length === 0) {
        message.warning('请选择要设置的标签')
        return
      }
      payload.tagIds = [...tagIds.value]
    }
  }

  if (publishState.value !== 'keep') {
    payload.isPublished = publishState.value === 'on'
    hasChange = true
  }
  if (topState.value !== 'keep') {
    payload.isTop = topState.value === 'on'
    hasChange = true
  }
  if (originalState.value !== 'keep') {
    payload.isOriginal = originalState.value === 'on'
    hasChange = true
  }
  if (showCoverState.value !== 'keep') {
    payload.showCover = showCoverState.value === 'on'
    hasChange = true
  }
  if (showCoverHeroState.value !== 'keep') {
    payload.showCoverHero = showCoverHeroState.value === 'on'
    hasChange = true
  }

  if (!hasChange) {
    message.warning('请至少选择一项要修改的内容')
    return
  }

  emit('submit', payload)
}

watch(
  () => props.open,
  (open) => {
    if (!open) return
    resetForm()
    void loadTaxonomy()
  },
)

onMounted(() => {
  if (props.open) void loadTaxonomy()
})
</script>

<template>
  <NModal
    :show="open"
    :mask-closable="!loading"
    :close-on-esc="!loading"
    @update:show="handleShowChange"
  >
    <NCard
      title="批量管理 · 批量修改"
      :bordered="false"
      size="small"
      style="width: min(760px, 94vw)"
    >
      <div class="mb-4 text-sm opacity-70">
        已选择 {{ ids.length }} 篇文章。只修改下面明确选择的项目，未选择的字段保持原值。
      </div>

      <NForm
        label-placement="top"
        class="space-y-1"
      >
        <div class="grid grid-cols-1 gap-x-4 gap-y-3 md:grid-cols-2">
          <NFormItem label="文章分类">
            <NSelect
              v-model:value="categoryValue"
              :options="categoryOptions"
              :loading="taxonomyLoading"
              placeholder="选择分类"
            />
          </NFormItem>

          <NFormItem label="标签处理">
            <NSelect
              v-model:value="tagMode"
              :options="tagModeOptions"
            />
          </NFormItem>

          <NFormItem
            v-if="tagMode === 'append' || tagMode === 'replace'"
            label="选择标签"
            class="md:col-span-2"
          >
            <NSelect
              v-model:value="tagIds"
              multiple
              filterable
              :options="tagOptions"
              :loading="taxonomyLoading"
              placeholder="选择要追加或覆盖的标签"
            />
          </NFormItem>

          <NFormItem label="发布状态">
            <NSelect
              v-model:value="publishState"
              :options="publishOptions"
            />
          </NFormItem>

          <NFormItem label="置顶">
            <NSelect
              v-model:value="topState"
              :options="topOptions"
            />
          </NFormItem>

          <NFormItem label="原创状态">
            <NSelect
              v-model:value="originalState"
              :options="originalOptions"
            />
          </NFormItem>

          <NFormItem label="归档悬停封面图">
            <NSelect
              v-model:value="showCoverState"
              :options="showCoverOptions"
            />
          </NFormItem>

          <NFormItem label="顶部封面大图">
            <NSelect
              v-model:value="showCoverHeroState"
              :options="showCoverHeroOptions"
            />
          </NFormItem>
        </div>
      </NForm>

      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton
            :disabled="loading"
            @click="emit('close')"
          >
            取消
          </NButton>
          <NButton
            type="primary"
            :loading="loading"
            :disabled="!ids.length"
            @click="handleSubmit"
          >
            应用修改
          </NButton>
        </div>
      </template>
    </NCard>
  </NModal>
</template>
