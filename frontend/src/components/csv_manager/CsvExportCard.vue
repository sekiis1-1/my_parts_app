<script setup>
defineProps({
  isExpanded: {
    type: Boolean,
    default: false
  },
  isExporting: {
    type: Boolean,
    default: false
  },
  exportErrorMessage: {
    type: String,
    default: ''
  },
  exportGroups: {
    type: Array,
    default: () => [
      {
        label: '1. 分類階層マスタ',
        items: [
          { type: 'categories', label: '大分類カテゴリ CSV出力' },
          { type: 'sub_categories', label: '中分類カテゴリ CSV出力' },
          { type: 'small_categories', label: '小分類カテゴリ CSV出力' }
        ]
      },
      {
        label: '2. 独立基本マスタ',
        items: [
          { type: 'suppliers', label: '仕入先マスタ CSV出力' },
          { type: 'makers', label: 'メーカーマスタ CSV出力' },
          { type: 'employees', label: '従業員マスタ CSV出力' }
        ]
      },
      {
        label: '3. 中核マスタ・価格',
        items: [
          { type: 'items', label: '品目マスタ CSV出力' },
          { type: 'supplier_items', label: '仕入先取扱設定 CSV出力' },
          { type: 'item_prices', label: '仕入単価改定履歴 CSV出力' }
        ]
      },
      {
        label: '4. 発注データ',
        items: [
          { type: 'purchase_orders', label: '発注ヘッダー CSV出力' },
          { type: 'purchase_order_sites', label: '発注現場グループ CSV出力' },
          { type: 'purchase_order_items', label: '発注明細 CSV出力' }
        ]
      }
    ]
  }
});

const emit = defineEmits(['export', 'toggle']);
</script>

<template>
  <div class="card" :class="{ 'is-expanded': isExpanded }">
    <div class="card-header-flex">
      <h3>データエクスポート（ダウンロード）</h3>
      <button type="button" class="btn-secondary btn-sm" @click="emit('toggle')">
        {{ isExpanded ? '▲ 閉じる' : '＋ 選択して開く' }}
      </button>
    </div>

    <p class="description">指定したマスタ・データのCSVファイルをダウンロードします。</p>

    <div v-if="isExpanded" class="expanded-content">
      <div class="bulk-export-box mb-15">
        <button
          type="button"
          class="btn-primary bulk-export-btn"
          :disabled="isExporting"
          @click="emit('export', 'all')"
        >
          {{ isExporting ? 'エクスポート中...' : '全テーブル一括 CSV出力' }}
        </button>
      </div>

      <div
        v-for="(group, idx) in exportGroups"
        :key="group.label"
        class="group-section"
        :class="{ 'mb-15': idx < exportGroups.length - 1 }"
      >
        <h4>{{ group.label }}</h4>
        <div class="action-grid">
          <button
            v-for="item in group.items"
            :key="item.type"
            type="button"
            class="btn-primary export-btn"
            :disabled="isExporting"
            @click="emit('export', item.type)"
          >
            {{ item.label }}
          </button>
        </div>
      </div>

      <div v-if="exportErrorMessage" class="export-error-box" role="alert">
        {{ exportErrorMessage }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.card.is-expanded {
  padding: 22px;
  border-color: #93c5fd;
  background-color: #f8fbff;
}

.card-header-flex {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}

.btn-sm {
  padding: 4px 10px;
  font-size: 0.85rem;
  border-radius: 4px;
  cursor: pointer;
  border: none;
}

.btn-secondary {
  background: #64748b;
  color: #fff;
  padding: 8px 16px;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
}

.description {
  font-size: 0.9rem;
  color: #4b5563;
  margin-top: 8px;
  margin-bottom: 12px;
}

.expanded-content {
  margin-top: 12px;
  padding-top: 14px;
  border-top: 1px solid #dbeafe;
}

.bulk-export-box {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.bulk-export-btn {
  padding: 10px 18px;
  font-size: 0.95rem;
  font-weight: 600;
}

.group-section {
  padding: 12px 14px;
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  background-color: #ffffff;
}

.action-grid {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.export-btn {
  padding: 9px 15px;
  font-size: 0.92rem;
}

.mb-15 {
  margin-bottom: 15px;
}

h4 {
  font-size: 0.98rem;
  color: #374151;
  margin: 0 0 10px;
}

.export-error-box {
  margin-top: 12px;
  padding: 10px 14px;
  border-radius: 6px;
  border: 1px solid #fca5a5;
  background-color: #fef2f2;
  color: #991b1b;
  font-size: 0.875rem;
}
</style>