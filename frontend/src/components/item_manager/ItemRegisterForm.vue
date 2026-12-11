<template>
  <div class="card">
    <div class="card-header-flex">
      <h3>新規品目登録</h3>
      <button @click="$emit('toggle')" class="btn-secondary btn-sm">
        {{ showForm ? '▲ フォームを閉じる' : '＋ 新規品目登録を開く' }}
      </button>
    </div>

    <form v-if="showForm" @submit.prevent="handleRegister" class="form-container">
      <!-- 既存品目をベースにする検索・予測変換エリア -->
      <div ref="autocompleteBoxRef" class="autocomplete-box">
        <label class="autocomplete-label">
          🔍 既存品目をベースにしてコピー作成 (オプション):
          <input
            type="text"
            v-model="baseSearchQuery"
            @input="onBaseSearchInput"
            @focus="onBaseSearchInput"
            placeholder="品名や型式を入力して過去の品目を候補表示..."
            class="input-text"
            autocomplete="off"
          />
        </label>
        <ul v-if="showSuggestions && filteredSuggestions.length > 0" class="suggestions-list">
          <li
            v-for="item in filteredSuggestions"
            :key="item.item_id"
            @click="selectBaseItem(item)"
            class="suggestion-item"
          >
            <span class="sugg-id">[{{ item.item_id }}]</span>
            <span class="sugg-name"><strong>{{ item.item_name }}</strong></span>
            <span class="sugg-sub">({{ item.maker || 'メーカー不明' }} / {{ item.item_number || '型式なし' }})</span>
          </li>
        </ul>
      </div>

      <!-- 分類選択エリア -->
      <div class="form-row">
        <label>
          大分類:
          <select v-model="selectedCategory" @change="onCategoryChange" required>
            <option value="">選択してください</option>
            <option v-for="c in categories" :key="c.category_id" :value="c.category_id">
              {{ c.category_id }} - {{ c.category_name }}
            </option>
          </select>
        </label>

        <label>
          中分類:
          <select v-model="selectedSubCategory" @change="onSubCategoryChange" :disabled="!subCategories.length" required>
            <option value="">選択してください</option>
            <option v-for="sc in subCategories" :key="sc.sub_category_id" :value="sc.sub_category_id">
              {{ sc.sub_category_id }} - {{ sc.sub_category_name }}
            </option>
          </select>
        </label>

        <label>
          小分類:
          <select v-model="form.small_category_id" @change="$emit('fetch-next-id', form.small_category_id)" :disabled="!smallCategories.length" required>
            <option value="">選択してください</option>
            <option v-for="sm in smallCategories" :key="sm.small_category_id" :value="sm.small_category_id">
              {{ sm.small_category_id }} - {{ sm.small_category_name }}
            </option>
          </select>
        </label>
      </div>

      <!-- 自動採番プレビュー -->
      <div class="form-row preview-row">
        <span>採番予定品目ID: <strong>{{ nextItemId || '小分類を選択してください' }}</strong></span>
      </div>

      <!-- 基本情報入力 -->
      <div class="form-row">
        <label>
          品名:
          <input type="text" v-model="form.item_name" placeholder="例: 三相誘導モータ 2.2kW" required />
        </label>
        
        <label>
          品目タイプ:
          <select v-model="form.item_type" required>
            <option v-for="t in availableItemTypes" :key="t" :value="t">{{ t }}</option>
          </select>
        </label>

        <label>
          メーカー:
          <select v-model="form.maker" required>
            <option value="">選択してください</option>
            <option v-for="m in availableMakers" :key="m.maker_id" :value="m.maker_name">
              {{ m.maker_name }}
            </option>
            <option value="__NEW__" class="option-new">+ 新規メーカーを登録する</option>
          </select>
          <input
            v-if="form.maker === '__NEW__'"
            type="text"
            v-model="customMakerName"
            placeholder="新規メーカー名を入力"
            class="mt-1"
            required
          />
        </label>
      </div>

      <div class="form-row">
        <label>
          型式 / メーカー品番:
          <input type="text" v-model="form.item_number" placeholder="例: MOT-22" />
        </label>
        
        <label>
          単位:
          <select v-model="form.unit" required>
            <option v-for="u in availableUnits" :key="u" :value="u">{{ u }}</option>
          </select>
        </label>

        <label>
          売価 (円):
          <input type="number" v-model.number="form.selling_price" min="0" />
        </label>
        <label>
          発注点:
          <input type="number" v-model.number="form.reorder_point" min="0" />
        </label>
      </div>

      <div class="form-row checkbox-row">
        <label class="inline-label">
          <input type="checkbox" v-model="form.is_asset_managed" />
          個体管理（社内資産・シリアル管理）対象にする
        </label>
      </div>

      <div class="form-row">
        <label class="full-width">
          補足・備考:
          <textarea v-model="form.notes" rows="2"></textarea>
        </label>
      </div>

      <!-- 重複エラーメッセージ表示（赤字） -->
      <div v-if="duplicateErrorMsg" class="error-msg-red">
        {{ duplicateErrorMsg }}
      </div>

      <button type="submit" class="btn-primary" :disabled="!form.small_category_id">登録実行</button>
    </form>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue';
import { fetchSubCategories, fetchSmallCategories } from '@/api.js';
import { normalizeForSearch } from '@/composables/useItems.js';

const props = defineProps({
  showForm: { type: Boolean, required: true },
  items: { type: Array, default: () => [] },
  categories: { type: Array, default: () => [] },
  makers: { type: Array, default: () => [] },
  nextItemId: { type: String, default: '' }
});

const emit = defineEmits(['toggle', 'register', 'fetch-next-id']);

const DEFAULT_ITEM_TYPES = ['PARTS', 'SERVICE'];
const DEFAULT_UNITS = ['個', 'ケース', '式'];

const form = ref({
  small_category_id: '',
  item_type: 'PARTS',
  maker: '',
  item_name: '',
  item_number: '',
  notes: '',
  unit: '個',
  selling_price: 0,
  reorder_point: 0,
  is_asset_managed: false
});

const customMakerName = ref('');
const duplicateErrorMsg = ref('');
const autocompleteBoxRef = ref(null);

// 分類連動用ステート
const selectedCategory = ref('');
const selectedSubCategory = ref('');
const subCategories = ref([]);
const smallCategories = ref([]);

// 予測変換用ステート
const baseSearchQuery = ref('');
const showSuggestions = ref(false);
const filteredSuggestions = ref([]);

// 既存コピー元が非標準のマスタ値を持っていても選択が消えないよう選択肢を補完
const availableMakers = computed(() => {
  if (!form.value.maker || form.value.maker === '__NEW__') {
    return props.makers;
  }
  const exists = props.makers.some((m) => m.maker_name === form.value.maker);
  if (exists) return props.makers;
  return [{ maker_id: '__EXISTING__', maker_name: form.value.maker }, ...props.makers];
});

const availableItemTypes = computed(() => {
  if (form.value.item_type && !DEFAULT_ITEM_TYPES.includes(form.value.item_type)) {
    return [form.value.item_type, ...DEFAULT_ITEM_TYPES];
  }
  return DEFAULT_ITEM_TYPES;
});

const availableUnits = computed(() => {
  if (form.value.unit && !DEFAULT_UNITS.includes(form.value.unit)) {
    return [form.value.unit, ...DEFAULT_UNITS];
  }
  return DEFAULT_UNITS;
});

const handleDocumentClick = (e) => {
  if (autocompleteBoxRef.value && !autocompleteBoxRef.value.contains(e.target)) {
    showSuggestions.value = false;
  }
};

const handleDocumentKeydown = (e) => {
  if (e.key === 'Escape') {
    showSuggestions.value = false;
  }
};

onMounted(() => {
  document.addEventListener('click', handleDocumentClick);
  document.addEventListener('keydown', handleDocumentKeydown);
});

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocumentClick);
  document.removeEventListener('keydown', handleDocumentKeydown);
});

const onBaseSearchInput = () => {
  const q = normalizeForSearch(baseSearchQuery.value);
  if (q === '') {
    filteredSuggestions.value = [];
    showSuggestions.value = false;
    return;
  }
  filteredSuggestions.value = props.items.filter(item => {
    const id = normalizeForSearch(item.item_id);
    const name = normalizeForSearch(item.item_name);
    const maker = normalizeForSearch(item.maker);
    const number = normalizeForSearch(item.item_number);
    return id.includes(q) || name.includes(q) || maker.includes(q) || number.includes(q);
  }).slice(0, 10);
  showSuggestions.value = true;
};

const selectBaseItem = async (item) => {
  baseSearchQuery.value = `${item.item_id} - ${item.item_name}`;
  showSuggestions.value = false;
  duplicateErrorMsg.value = '';

  form.value.item_name = item.item_name || '';
  form.value.maker = item.maker || '';
  form.value.item_number = item.item_number || '';
  form.value.item_type = item.item_type || 'PARTS';
  form.value.unit = item.unit || '個';
  form.value.selling_price = item.selling_price || 0;
  form.value.reorder_point = item.reorder_point || 0;
  form.value.is_asset_managed = item.is_asset_managed || false;
  form.value.notes = item.notes || '';

  // 分類選択を一旦リセットしてから逆引きする
  selectedCategory.value = '';
  selectedSubCategory.value = '';
  subCategories.value = [];
  smallCategories.value = [];
  form.value.small_category_id = '';
  emit('fetch-next-id', '');

  if (item.small_category_id) {
    try {
      const [allSubs, allSmalls] = await Promise.all([
        fetchSubCategories(),
        fetchSmallCategories()
      ]);
      const targetSmall = allSmalls.find(sm => sm.small_category_id === item.small_category_id);
      const targetSub = targetSmall
        ? allSubs.find(sc => sc.sub_category_id === targetSmall.sub_category_id)
        : null;

      if (targetSmall && targetSub) {
        selectedCategory.value = targetSub.category_id;
        subCategories.value = allSubs.filter(sc => sc.category_id === targetSub.category_id);
        selectedSubCategory.value = targetSub.sub_category_id;
        smallCategories.value = allSmalls.filter(sm => sm.sub_category_id === targetSub.sub_category_id);
        form.value.small_category_id = targetSmall.small_category_id;
        emit('fetch-next-id', form.value.small_category_id);
      }
    } catch (err) {
      console.error('分類逆引き失敗:', err);
    }
  }
};

const onCategoryChange = async () => {
  subCategories.value = [];
  smallCategories.value = [];
  selectedSubCategory.value = '';
  form.value.small_category_id = '';
  emit('fetch-next-id', '');

  if (!selectedCategory.value) return;
  try {
    subCategories.value = await fetchSubCategories(selectedCategory.value);
  } catch (err) {
    console.error('中分類取得失敗:', err);
  }
};

const onSubCategoryChange = async () => {
  smallCategories.value = [];
  form.value.small_category_id = '';
  emit('fetch-next-id', '');

  if (!selectedSubCategory.value) return;
  try {
    smallCategories.value = await fetchSmallCategories(selectedSubCategory.value);
  } catch (err) {
    console.error('小分類取得失敗:', err);
  }
};

const handleRegister = () => {
  duplicateErrorMsg.value = '';
  const trimmedName = (form.value.item_name || '').trim();
  const trimmedNumber = (form.value.item_number || '').trim();

  if (!trimmedName) {
    duplicateErrorMsg.value = '品名は必須です。';
    return;
  }

  if (form.value.maker === '__NEW__' && !customMakerName.value.trim()) {
    duplicateErrorMsg.value = '新規メーカー名を入力してください。';
    return;
  }

  // 重複チェック（比較のみ正規化ヘルパーを使い、元の入力文字種は保持する）
  const normName = normalizeForSearch(trimmedName);
  const normNumber = normalizeForSearch(trimmedNumber);
  const dup = props.items.find(existing => {
    const existingName = normalizeForSearch(existing.item_name);
    const existingNumber = normalizeForSearch(existing.item_number);
    return existingName === normName && existingNumber === normNumber;
  });

  if (dup) {
    duplicateErrorMsg.value = `[品名: ${dup.item_name}] と [型式 / メーカー品番: ${dup.item_number || 'なし'}] が同一の品目がすでに登録されています (既存ID: ${dup.item_id})。`;
    return;
  }

  const payload = {
    ...form.value,
    item_name: trimmedName,
    item_number: trimmedNumber
  };

  // 親へデータを渡す（新規メーカー名も含める）
  emit('register', {
    formValue: payload,
    customMakerName: customMakerName.value,
    onError: (msg) => { duplicateErrorMsg.value = msg; },
    resetForm: () => {
      form.value = {
        small_category_id: '',
        item_type: 'PARTS',
        maker: '',
        item_name: '',
        item_number: '',
        notes: '',
        unit: '個',
        selling_price: 0,
        reorder_point: 0,
        is_asset_managed: false
      };
      baseSearchQuery.value = '';
      showSuggestions.value = false;
      duplicateErrorMsg.value = '';
      selectedCategory.value = '';
      selectedSubCategory.value = '';
      smallCategories.value = [];
      subCategories.value = [];
      customMakerName.value = '';
    }
  });
};
</script>

<style scoped>
/* 既存のフォーム関連のスタイルをここにそのまま記述できます */
.form-container { display: flex; flex-direction: column; gap: 12px; margin-top: 10px; }
.form-row { display: flex; gap: 15px; flex-wrap: wrap; }
.form-row label { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; flex: 1; min-width: 180px; }
.form-row input[type="text"], .form-row input[type="number"], .form-row select, .form-row textarea { padding: 6px 10px; border: 1px solid #ccc; border-radius: 4px; }
.preview-row { background: #e0f2fe; padding: 10px; border-radius: 4px; color: #0369a1; }
.checkbox-row { align-items: center; }
.inline-label { flex-direction: row !important; align-items: center; gap: 8px; cursor: pointer; }
.full-width { width: 100%; }
.option-new { font-weight: bold; color: #2563eb; }
.mt-1 { margin-top: 4px; }
.card-header-flex { display: flex; justify-content: space-between; align-items: center; }
.btn-sm { padding: 4px 10px; font-size: 0.85rem; border-radius: 4px; cursor: pointer; border: none; }
.btn-secondary { background: #64748b; color: #fff; padding: 8px 16px; border-radius: 4px; cursor: pointer; font-weight: 500; }
.btn-primary { background: #2563eb; color: #fff; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer; font-weight: 500; }
.error-msg-red { color: #dc2626; background-color: #fef2f2; border: 1px solid #fca5a5; padding: 10px 14px; border-radius: 4px; font-size: 0.9rem; font-weight: bold; margin-bottom: 10px; }
.autocomplete-box { position: relative; background: #f0f9ff; padding: 12px; border-radius: 6px; border: 1px solid #bae6fd; margin-bottom: 10px; }
.autocomplete-label { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; font-weight: 600; color: #0369a1; }
.suggestions-list { position: absolute; top: 100%; left: 0; right: 0; background: #fff; border: 1px solid #cbd5e1; border-radius: 4px; max-height: 200px; overflow-y: auto; z-index: 50; list-style: none; margin: 2px 0 0 0; padding: 0; box-shadow: 0 4px 6px rgba(0,0,0,0.1); }
.suggestion-item { padding: 8px 12px; font-size: 0.85rem; cursor: pointer; border-bottom: 1px solid #f1f5f9; display: flex; gap: 8px; align-items: center; }
.suggestion-item:hover { background: #e0f2fe; }
.sugg-id { color: #2563eb; font-weight: bold; }
.sugg-name { color: #1e293b; }
.sugg-sub { color: #64748b; font-size: 0.8rem; margin-left: auto; }
</style>