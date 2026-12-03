<script setup>
import { ref } from 'vue';

const targetType = defineModel('targetType', { type: String, default: '' });
const fileInputRef = ref(null);

const resetFileInput = () => {
  if (fileInputRef.value) {
    fileInputRef.value.value = '';
  }
};

defineExpose({ resetFileInput });

defineProps({
  selectedFile: {
    type: Object,
    default: null
  },
  isUploading: {
    type: Boolean,
    default: false
  },
  showLoadingIndicator: {
    type: Boolean,
    default: false
  },
  elapsedSeconds: {
    type: Number,
    default: 0
  },
  importResultMessage: {
    type: String,
    default: ''
  },
  importResultType: {
    type: String,
    default: 'success'
  },
  importGroups: {
    type: Array,
    default: () => [
      {
        label: '1. 分類階層マスタ',
        options: [
          { value: 'categories', label: '大分類カテゴリマスタ' },
          { value: 'sub_categories', label: '中分類カテゴリマスタ' },
          { value: 'small_categories', label: '小分類カテゴリマスタ' }
        ]
      },
      {
        label: '2. 独立基本マスタ',
        options: [
          { value: 'suppliers', label: '仕入先マスタ' },
          { value: 'makers', label: 'メーカーマスタ' },
          { value: 'employees', label: '従業員マスタ' }
        ]
      },
      {
        label: '3. 中核マスタ・価格',
        options: [
          { value: 'items', label: '品目マスタ' },
          { value: 'supplier_items', label: '仕入先取扱設定マスタ' },
          { value: 'item_prices', label: '仕入単価改定履歴マスタ' }
        ]
      },
      {
        label: '4. 発注データ',
        options: [
          { value: 'purchase_orders', label: '発注ヘッダー' },
          { value: 'purchase_order_sites', label: '発注現場グループ' },
          { value: 'purchase_order_items', label: '発注明細' }
        ]
      }
    ]
  }
});

const emit = defineEmits(['file-change', 'submit']);
</script>

<template>
  <div class="card">
    <h3>データインポート（一括登録・更新）</h3>
    <p class="description">
      CSVファイルをアップロードしてデータを一括登録します。<br />
      <span class="notice">
        ※ 外部キー制約保護のため、以下の順序（全12テーブル）で登録してください：<br />
        ① 分類階層：大分類カテゴリ（<code>categories</code>）➔ 中分類カテゴリ（<code>sub_categories</code>）➔ 小分類カテゴリ（<code>small_categories</code>）<br />
        ② 基本マスタ：仕入先（<code>suppliers</code>）・メーカー（<code>makers</code>）・従業員（<code>employees</code>）<br />
        ③ 品目・単価：品目（<code>items</code>）➔ 仕入先取扱設定（<code>supplier_items</code>）➔ 仕入単価改定履歴（<code>item_prices</code>）<br />
        ④ 発注データ：発注ヘッダー（<code>purchase_orders</code>）➔ 発注現場グループ（<code>purchase_order_sites</code>）➔ 発注明細（<code>purchase_order_items</code>）
      </span>
    </p>
    <form @submit.prevent="emit('submit')" class="form-container">
      <div class="form-row">
        <label>
          対象データ種別:
          <select v-model="targetType" :disabled="isUploading" required>
            <option value="">選択してください</option>
            <optgroup
              v-for="group in importGroups"
              :key="group.label"
              :label="group.label"
            >
              <option
                v-for="opt in group.options"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </option>
            </optgroup>
          </select>
        </label>
        <label>
          CSVファイル:
          <input
            ref="fileInputRef"
            type="file"
            accept=".csv"
            :disabled="isUploading"
            @change="emit('file-change', $event)"
            required
          />
        </label>
      </div>
      <button
        type="submit"
        class="btn-primary"
        :disabled="!selectedFile || !targetType || isUploading"
      >
        {{ isUploading ? 'インポート中...' : 'インポート実行' }}
      </button>
    </form>

    <div
      v-if="showLoadingIndicator"
      class="loading-box"
      role="status"
      aria-live="polite"
    >
      <div class="loading-header">
        <span class="spinner" aria-hidden="true"></span>
        <span class="loading-title">
          CSVファイルを解析・登録処理中...（{{ elapsedSeconds }}秒経過）
        </span>
      </div>
      <p class="loading-subtext">
        件数が多い場合は処理に時間がかかります。完了するまで画面を閉じずにお待ちください。
      </p>
    </div>

    <div
      v-if="importResultMessage"
      class="result-box"
      :class="importResultType"
      role="status"
    >
      <pre class="result-text">{{ importResultMessage }}</pre>
    </div>
  </div>
</template>

<style scoped>
.description {
  font-size: 0.9rem;
  color: #4b5563;
  margin-bottom: 12px;
}

.notice {
  color: #d97706;
  font-size: 0.85rem;
  font-weight: 500;
}

.form-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.form-row {
  display: flex;
  gap: 15px;
  flex-wrap: wrap;
}

.form-row label {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 0.9rem;
  flex: 1;
  min-width: 200px;
}

.form-row input,
.form-row select {
  padding: 6px 10px;
  border: 1px solid #ccc;
  border-radius: 4px;
}

.loading-box {
  margin-top: 14px;
  padding: 12px 14px;
  border-radius: 6px;
  border: 1px solid #93c5fd;
  background-color: #eff6ff;
  color: #1e3a8a;
}

.loading-header {
  display: flex;
  align-items: center;
  gap: 10px;
  font-weight: 600;
  font-size: 0.92rem;
}

.spinner {
  width: 18px;
  height: 18px;
  border: 2.5px solid #bfdbfe;
  border-top-color: #2563eb;
  border-radius: 50%;
  animation: csv-spin 0.8s linear infinite;
  flex-shrink: 0;
}

@keyframes csv-spin {
  to {
    transform: rotate(360deg);
  }
}

.loading-subtext {
  margin: 6px 0 0 28px;
  font-size: 0.82rem;
  color: #1d4ed8;
}

.result-box {
  margin-top: 14px;
  padding: 12px 14px;
  border-radius: 6px;
  border: 1px solid transparent;
  font-size: 0.875rem;
}

.result-box.success {
  background-color: #ecfdf5;
  border-color: #6ee7b7;
  color: #065f46;
}

.result-box.warning {
  background-color: #fffbeb;
  border-color: #fcd34d;
  color: #92400e;
}

.result-box.error {
  background-color: #fef2f2;
  border-color: #fca5a5;
  color: #991b1b;
}

.result-text {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: inherit;
}
</style>