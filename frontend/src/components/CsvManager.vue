<template>
  <div class="csv-manager">
    <h2>CSV一括データ管理</h2>

    <!-- CSVエクスポート -->
    <div class="card">
      <h3>データエクスポート（ダウンロード）</h3>
      <p class="description">指定したマスタ・データのCSVファイルをダウンロードします。</p>

      <h4>分類・基本マスタ</h4>
      <div class="action-grid mb-15">
        <button @click="downloadCsv('categories')" class="btn-primary">大分類カテゴリ CSV出力</button>
        <button @click="downloadCsv('sub_categories')" class="btn-primary">中分類カテゴリ CSV出力</button>
        <button @click="downloadCsv('small_categories')" class="btn-primary">小分類カテゴリ CSV出力</button>
        <button @click="downloadCsv('suppliers')" class="btn-primary">仕入先マスタ CSV出力</button>

        <!-- ★追加: メーカーマスタ出力 -->
        <!-- <button @click="downloadCsv('warehouses')" class="btn-primary">倉庫マスタ CSV出力</button> -->
        <button @click="downloadCsv('makers')" class="btn-primary">メーカーマスタ CSV出力</button>
        <button @click="downloadCsv('employees')" class="btn-primary">従業員マスタ CSV出力</button>
      </div>

      <h4>品目・業務データ</h4>
      <div class="action-grid">
        <button @click="downloadCsv('items')" class="btn-primary">品目マスタ CSV出力</button>
        <button @click="downloadCsv('supplier_items')" class="btn-primary">仕入先取扱設定 CSV出力</button>
        <button @click="downloadCsv('item_prices')" class="btn-primary">仕入単価履歴 CSV出力</button>
        <button @click="downloadCsv('purchase_orders')" class="btn-primary">発注ヘッダー CSV出力</button>
        <button @click="downloadCsv('purchase_order_sites')" class="btn-primary">発注現場 CSV出力</button>
        <button @click="downloadCsv('purchase_order_items')" class="btn-primary">発注明細 CSV出力</button>
        <!-- <button @click="downloadCsv('stocks')" class="btn-primary">在庫一覧 CSV出力</button> -->
        <!-- <button @click="downloadCsv('assets')" class="btn-primary">社内資産 CSV出力</button> -->
      </div>
    </div>

    <!-- CSVインポート -->
    <div class="card">
      <h3>データインポート（一括登録・更新）</h3>
      <p class="description">
        CSVファイルをアップロードしてデータを一括登録します。<br />
        <span class="notice">※ 外部キー制約保護のため「①独立・分類マスタ ➔ ②品目マスタ ➔ ③単価・業務データ」の順序で登録してください。</span>
      </p>
      <form @submit.prevent="uploadCsv" class="form-container">
        <div class="form-row">
          <label>
            対象データ種別:
            <select v-model="targetType" required>
              <option value="">選択してください</option>
              <optgroup label="1. 分類階層マスタ">
                <option value="categories">大分類カテゴリマスタ</option>
                <option value="sub_categories">中分類カテゴリマスタ</option>
                <option value="small_categories">小分類カテゴリマスタ</option>
              </optgroup>
              <optgroup label="2. 独立基本マスタ">
                <option value="suppliers">仕入先マスタ</option>
                <!-- <option value="warehouses">倉庫マスタ</option> -->
                <option value="makers">メーカーマスタ</option>
                <option value="employees">従業員マスタ</option>
              </optgroup>
              <optgroup label="3. 中核マスタ・価格">
                <option value="items">品目マスタ</option>
                <option value="supplier_items">仕入先取扱設定マスタ</option>
                <option value="item_prices">仕入単価改定履歴マスタ</option>
              </optgroup>
              <optgroup label="4. 発注データ">
                <option value="purchase_orders">発注ヘッダー</option>
                <option value="purchase_order_sites">発注現場グループ</option>
                <option value="purchase_order_items">発注明細</option>
              </optgroup>
              <!-- <optgroup label="5. 業務データ">
                <option value="stocks" disabled>在庫データ (次フェーズ実装予定)</option>
                <option value="assets" disabled>社内資産データ (次フェーズ実装予定)</option>
              </optgroup> -->
            </select>
          </label>
          <label>
            CSVファイル:
            <input type="file" ref="fileInput" accept=".csv" @change="handleFileChange" required />
          </label>
        </div>
        <button type="submit" class="btn-primary" :disabled="!selectedFile || !targetType">
          インポート実行
        </button>
      </form>
      <div
        v-if="importResultMessage"
        class="result-box"
        :class="importResultType"
        role="status"
      >
        <pre class="result-text">{{ importResultMessage }}</pre>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue';

const targetType = ref('');
const selectedFile = ref(null);
const fileInput = ref(null);
const importResultMessage = ref('');
const importResultType = ref('success'); // 'success' | 'warning' | 'error'

const handleFileChange = (event) => {
  const files = event.target.files;
  if (files && files.length > 0) {
    selectedFile.value = files[0];
  } else {
    selectedFile.value = null;
  }
};

const downloadCsv = (type) => {
  window.location.href = `/api/csv/export?type=${type}`;
};

const resetForm = () => {
  selectedFile.value = null;
  targetType.value = '';
  if (fileInput.value) fileInput.value.value = '';
};

const uploadCsv = async () => {
  if (!selectedFile.value || !targetType.value) return;

  importResultMessage.value = '';

  const formData = new FormData();
  formData.append('file', selectedFile.value);
  formData.append('type', targetType.value);

  try {
    const res = await fetch('/api/csv/import', {
      method: 'POST',
      body: formData
    });

    const resText = await res.text();
    const message = resText.trim() || (res.ok ? 'CSVのインポートが完了しました' : 'インポートに失敗しました');

    if (res.ok) {
      importResultType.value = 'success';
      importResultMessage.value = message;
      resetForm();
    } else {
      // 重複品目を無視して一部登録された場合と、エラー終了した場合を見分けやすくする
      const hasPartialSuccess = message.includes('登録完了:') && !message.includes('登録完了: 0 件');
      importResultType.value = hasPartialSuccess ? 'warning' : 'error';
      importResultMessage.value = message;
      if (hasPartialSuccess) {
        resetForm();
      }
    }
  } catch (err) {
    const errMsg = '通信エラーが発生しました: ' + err.message;
    importResultType.value = 'error';
    importResultMessage.value = errMsg;
  }
};
</script>

<style scoped>
.csv-manager { display: flex; flex-direction: column; gap: 20px; }
.description { font-size: 0.9rem; color: #4b5563; margin-bottom: 12px; }
.notice { color: #d97706; font-size: 0.85rem; font-weight: 500; }
.action-grid { display: flex; gap: 12px; flex-wrap: wrap; }
.mb-15 { margin-bottom: 15px; }
.form-container { display: flex; flex-direction: column; gap: 12px; }
.form-row { display: flex; gap: 15px; flex-wrap: wrap; }
.form-row label { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; flex: 1; min-width: 200px; }
.form-row input, .form-row select { padding: 6px 10px; border: 1px solid #ccc; border-radius: 4px; }
h4 { font-size: 0.95rem; color: #374151; margin-bottom: 8px; }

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