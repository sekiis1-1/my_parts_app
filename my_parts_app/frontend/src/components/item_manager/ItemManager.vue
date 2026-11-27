<template>
  <div class="item-manager">
    <h2>品目（パーツ）管理</h2>

    <!-- 新規品目登録カード -->
    <ItemRegisterForm
      :show-form="showRegisterForm"
      :items="items"
      :categories="categories"
      :makers="makers"
      :next-item-id="nextItemID"
      @toggle="toggleShowRegister"
      @fetch-next-id="(id) => fetchNextID(id)"
      @register="handleRegisterItem"
    />

    <!-- 検索・ソート・CSV出力 コントロールパネル -->
    <ItemSearchPanel
      v-model:searchQuery="searchQuery"
      v-model:selectedMaker="selectedMaker"
      v-model:sortKey="sortKey"
      :uniqueMakers="uniqueMakers"
      :filteredCount="displayItems.length"
      :totalCount="items.length"
      @export-csv="exportCurrentListToCSV"
    />

    <!-- 登録済み品目一覧 -->
    <ItemTable
      :displayItems="displayItems"
      @open-detail="openDetailModal"
    />

    <!-- 品目詳細・編集モーダル -->
    <ItemDetailModal
      :is-open="selectedItem !== null"
      :item="selectedItem"
      :makers="makers"
      @close="closeDetailModal"
      @save="saveItemChanges"
    />
  </div>
</template>

<script setup>
import ItemDetailModal from './ItemDetailModal.vue';
import ItemRegisterForm from './ItemRegisterForm.vue';
import ItemSearchPanel from './ItemSearchPanel.vue';
import ItemTable from './ItemTable.vue';
import { useItems } from '@/composables/useItems.js'; // パスは適宜調整

// カスタムフックからすべてのステートとメソッドを取得
const {
  items,
  categories,
  makers,
  nextItemID,
  searchQuery,
  selectedMaker,
  sortKey,
  selectedItem,
  showRegisterForm,
  uniqueMakers,
  displayItems,
  toggleShowRegister,
  fetchNextID,
  openDetailModal,
  closeDetailModal,
  saveItemChanges,
  handleRegisterItem
} = useItems();

// 日付フォーマットヘルパー（CSV出力用）
const formatDate = (dateStr) => {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return '-';
  return d.toLocaleDateString('ja-JP');
};

const formatDateTime = (dateStr) => {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return '-';
  return d.toLocaleString('ja-JP');
};

// CSV値エスケープ用ヘルパー
const escapeCsvCell = (val) => {
  if (val === null || val === undefined) return '""';
  const str = String(val).replace(/"/g, '""');
  return `"${str}"`;
};

// 日時フォーマットヘルパー（YYYY-MM-DD HH:MM:SS 形式に統一）
const formatCsvTimestamp = (dateStr) => {
  if (!dateStr) return '';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return String(dateStr);

  const pad = (n) => String(n).padStart(2, '0');
  const yyyy = d.getFullYear();
  const mm = pad(d.getMonth() + 1);
  const dd = pad(d.getDate());
  const hh = pad(d.getHours());
  const mi = pad(d.getMinutes());
  const ss = pad(d.getSeconds());

  return `${yyyy}-${mm}-${dd} ${hh}:${mi}:${ss}`;
};

// CSVエクスポート処理（CSV管理側の items エクスポートと同項目・画面のソート順を維持）
const exportCurrentListToCSV = () => {
  if (displayItems.value.length === 0) {
    alert('出力対象のデータがありません。');
    return;
  }

  const headers = [
    'item_id',
    'small_category_id',
    'item_type',
    'maker',
    'item_name',
    'item_number',
    'notes',
    'unit',
    'selling_price',
    'selling_price_updated_at',
    'reorder_point',
    'is_asset_managed',
    'updated_at'
  ];

  const csvRows = displayItems.value.map((item) =>
    [
      escapeCsvCell(item.item_id || ''),
      escapeCsvCell(item.small_category_id || ''),
      escapeCsvCell(item.item_type || 'パーツ'),
      escapeCsvCell(item.maker || ''),
      escapeCsvCell(item.item_name || ''),
      escapeCsvCell(item.item_number || ''),
      escapeCsvCell(item.notes || ''),
      escapeCsvCell(item.unit || '個'),
      item.selling_price ?? 0,
      escapeCsvCell(formatCsvTimestamp(item.selling_price_updated_at)),
      item.reorder_point ?? 0,
      item.is_asset_managed ? 'true' : 'false',
      escapeCsvCell(formatCsvTimestamp(item.updated_at))
    ].join(',')
  );

  const bom = '\uFEFF';
  const csvContent = bom + [headers.join(','), ...csvRows].join('\r\n');

  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.setAttribute('download', `items_list_${new Date().toISOString().slice(0, 10)}.csv`);
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
};
</script>

<style scoped>
.item-manager { 
  display: flex; 
  flex-direction: column; 
  gap: 20px; 
}
</style>