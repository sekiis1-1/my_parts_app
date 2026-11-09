<template>
  <div class="card control-panel">
    <div class="search-filter-box">
      <!-- 類似検索 -->
      <div class="form-group search-group">
        <label>類似検索 (コード/品名/メーカー/型式/備考/小分類):</label>
        <input
          type="text"
          :value="searchQuery"
          @input="$emit('update:searchQuery', $event.target.value)"
          placeholder="キーワードを入力して絞り込み..."
          class="input-text"
        />
      </div>

      <!-- メーカーフィルター -->
      <div class="form-group">
        <label>メーカー絞り込み:</label>
        <select
          :value="selectedMaker"
          @change="$emit('update:selectedMaker', $event.target.value)"
          class="input-select"
        >
          <option value="">すべてのメーカー</option>
          <option v-for="m in uniqueMakers" :key="m" :value="m">{{ m }}</option>
        </select>
      </div>

      <!-- 並び替え順 -->
      <div class="form-group">
        <label>並び替え順:</label>
        <select
          :value="sortKey"
          @change="$emit('update:sortKey', $event.target.value)"
          class="input-select"
        >
          <option value="item_id_asc">品目コード (昇順)</option>
          <option value="item_id_desc">品目コード (降順)</option>
          <option value="item_name_asc">品名 (昇順)</option>
          <option value="maker_asc">メーカー (昇順)</option>
          <option value="small_category_asc">小分類名 (昇順)</option>
          <option value="selling_price_desc">売価 (高い順)</option>
          <option value="selling_price_asc">売価 (安い順)</option>
          <option value="updated_at_desc">更新日時 (新しい順)</option>
        </select>
      </div>
    </div>

    <div class="action-bar">
      <span class="count-badge">該当件数: {{ filteredCount }} / {{ totalCount }} 件</span>
      <button @click="$emit('export-csv')" class="btn-success">
        📥 表示中のリストをCSV出力
      </button>
    </div>
  </div>
</template>

<script setup>
defineProps({
  searchQuery: { type: String, default: '' },
  selectedMaker: { type: String, default: '' },
  sortKey: { type: String, default: 'item_id_asc' },
  uniqueMakers: { type: Array, default: () => [] },
  filteredCount: { type: Number, default: 0 },
  totalCount: { type: Number, default: 0 }
});

defineEmits([
  'update:searchQuery',
  'update:selectedMaker',
  'update:sortKey',
  'export-csv'
]);
</script>

<style scoped>
.control-panel { padding: 16px; display: flex; flex-direction: column; gap: 12px; background: #f8fafc; border: 1px solid #e2e8f0; }
.search-filter-box { display: flex; gap: 15px; flex-wrap: wrap; }
.search-group { flex: 2; min-width: 280px; }
.input-text, .input-select { width: 100%; padding: 6px 10px; border: 1px solid #cbd5e1; border-radius: 4px; }
.action-bar { display: flex; justify-content: space-between; align-items: center; border-top: 1px solid #e2e8f0; padding-top: 12px; }
.count-badge { font-weight: 600; color: #475569; font-size: 0.9rem; }
.btn-success { background: #16a34a; color: #fff; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer; font-weight: 500; }
</style>