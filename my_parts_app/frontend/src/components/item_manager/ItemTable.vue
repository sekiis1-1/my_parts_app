<template>
  <div class="card">
    <h3>登録済み品目一覧</h3>
    <div class="table-responsive">
      <table class="data-table">
        <thead>
          <tr>
            <th>ID (品目コード)</th>
            <th>小分類名</th>
            <th>メーカー</th>
            <th>品名</th>
            <th>品番/型式</th>
            <th>備考</th>
            <th>単位</th>
            <th>売価</th>
            <th>売価更新日</th>
            <th>更新日時</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in displayItems" :key="item.item_id">
            <td><strong>{{ item.item_id }}</strong></td>
            <td>{{ item.small_category_name || item.small_category_id }}</td>
            <td>{{ item.maker || '-' }}</td>
            <td>{{ item.item_name }}</td>
            <td>{{ item.item_number || '-' }}</td>
            <td>{{ item.notes ? (item.notes.length > 20 ? item.notes.slice(0, 20) + '...' : item.notes) : '-' }}</td>
            <td>{{ item.unit || '個' }}</td>
            <td>¥{{ (item.selling_price || 0).toLocaleString() }}</td>
            <td>{{ formatDate(item.selling_price_updated_at) }}</td>
            <td>
              <template v-if="formatTime(item.updated_at)">
                {{ formatDate(item.updated_at) }}<br>{{ formatTime(item.updated_at) }}
              </template>
              <template v-else>-</template>
            </td>
            <td>
              <button @click="$emit('open-detail', item)" class="btn-sm btn-info">
                👁 詳細
              </button>
            </td>
          </tr>
          <tr v-if="displayItems.length === 0">
            <td colspan="11" class="text-center">該当する品目がありません。</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup>
defineProps({
  displayItems: { type: Array, default: () => [] }
});

defineEmits(['open-detail']);

// 日付フォーマットヘルパー
const formatDate = (dateStr) => {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return '-';
  return d.toLocaleDateString('ja-JP');
};

const formatTime = (dateStr) => {
  if (!dateStr) return '';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return '';
  return d.toLocaleTimeString('ja-JP', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
};
</script>

<style scoped>
/* テーブル専用のレスポンシブ・幅調整スタイル */
.table-responsive { width: 100%; overflow-x: auto; -webkit-overflow-scrolling: touch; border: 1px solid #e2e8f0; border-radius: 6px; }
.data-table { width: 100%; min-width: 980px; border-collapse: collapse; table-layout: auto; }
.data-table th, .data-table td {
  font-size: 0.78rem;
  padding: 8px 6px;
  vertical-align: middle;
  white-space: normal;
  word-break: break-all;
}

/* 改行禁止を指定する列 */
.data-table th:nth-child(1), .data-table td:nth-child(1),
.data-table th:nth-child(3), .data-table td:nth-child(3),
.data-table th:nth-child(8), .data-table td:nth-child(8),
.data-table th:nth-child(9), .data-table td:nth-child(9),
.data-table th:nth-child(11), .data-table td:nth-child(11) {
  white-space: nowrap;
}

.data-table th:nth-child(10), .data-table td:nth-child(10) {
  white-space: normal;
  text-align: center;
}

/* 各列の幅割り当て */
.data-table th:nth-child(1), .data-table td:nth-child(1) { width: 100px; }
.data-table th:nth-child(2), .data-table td:nth-child(2) { width: 90px; }
.data-table th:nth-child(3), .data-table td:nth-child(3) { width: 90px; }
.data-table th:nth-child(4), .data-table td:nth-child(4) { width: 120px; }
.data-table th:nth-child(5), .data-table td:nth-child(5) { width: 90px; }
.data-table th:nth-child(6), .data-table td:nth-child(6) { width: 100px; }
.data-table th:nth-child(7), .data-table td:nth-child(7) { width: 50px; text-align: center; }
.data-table th:nth-child(8), .data-table td:nth-child(8) { width: 80px; text-align: right; }
.data-table th:nth-child(9), .data-table td:nth-child(9) { width: 80px; text-align: center; }
.data-table th:nth-child(10), .data-table td:nth-child(10) { width: 95px; }
.data-table th:nth-child(11), .data-table td:nth-child(11) { width: 70px; text-align: center; }

.text-center { text-align: center; color: #64748b; padding: 20px !important; }
.btn-sm { padding: 4px 8px; font-size: 0.78rem; border-radius: 4px; cursor: pointer; border: none; }
.btn-info { background: #0284c7; color: #fff; }
</style>