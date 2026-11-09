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

// CSVエクスポート処理
const exportCurrentListToCSV = () => {
  if (displayItems.value.length === 0) {
    alert('出力対象のデータがありません。');
    return;
  }

  const headers = ['品目コード', '小分類名', 'メーカー', '品名', '品番/型式', '単位', '標準売価', '売価更新日', '安全発注点', '個体管理対象', '備考', '更新日時'];
  
  const csvRows = displayItems.value.map(item => [
    `"${(item.item_id || '').replace(/"/g, '""')}"`,
    `"${(item.small_category_name || item.small_category_id || '').replace(/"/g, '""')}"`,
    `"${(item.maker || '').replace(/"/g, '""')}"`,
    `"${(item.item_name || '').replace(/"/g, '""')}"`,
    `"${(item.item_number || '').replace(/"/g, '""')}"`,
    `"${(item.unit || '個').replace(/"/g, '""')}"`,
    item.selling_price || 0,
    `"${formatDate(item.selling_price_updated_at)}"`,
    item.reorder_point || 0,
    item.is_asset_managed ? '対象' : '対象外',
    `"${(item.notes || '').replace(/"/g, '""')}"`,
    `"${formatDateTime(item.updated_at)}"`
  ].join(','));

  const bom = '\uFEFF';
  const csvContent = bom + [headers.join(','), ...csvRows].join('\r\n');

  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.setAttribute('download', `items_list_${new Date().toISOString().slice(0,10)}.csv`);
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
};
</script>

<style scoped>
.item-manager { 
  display: flex; 
  flex-direction: column; 
  gap: 20px; 
}
</style>