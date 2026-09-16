<template>
  <div class="csv-manager">
    <h2>CSV一括データ管理</h2>

    <!-- CSVエクスポート -->
    <div class="card">
      <h3>データエクスポート（ダウンロード）</h3>
      <p class="description">指定したマスタ・データのCSVファイルをダウンロードします。</p>

      <h4>独立マスタ（基本情報）</h4>
      <div class="action-grid mb-15">
        <button @click="downloadCsv('categories')" class="btn-primary">大分類カテゴリ CSV出力</button>
        <button @click="downloadCsv('suppliers')" class="btn-primary">仕入先マスタ CSV出力</button>
        <button @click="downloadCsv('warehouses')" class="btn-primary">倉庫マスタ CSV出力</button>
        <button @click="downloadCsv('employees')" class="btn-primary">従業員マスタ CSV出力</button>
      </div>

      <h4>品目・業務データ</h4>
      <div class="action-grid">
        <button @click="downloadCsv('items')" class="btn-primary">品目マスタ CSV出力</button>
        <button @click="downloadCsv('stocks')" class="btn-primary">在庫一覧 CSV出力</button>
        <button @click="downloadCsv('assets')" class="btn-primary">社内資産 CSV出力</button>
      </div>
    </div>

    <!-- CSVインポート -->
    <div class="card">
      <h3>データインポート（一括登録・更新）</h3>
      <p class="description">
        CSVファイルをアップロードしてデータを一括登録します。<br />
        <span class="notice">※ データの整合性を保つため、①独立マスタ ➔ ②品目マスタ ➔ ③在庫・資産データの順で登録を行ってください。</span>
      </p>
      <form @submit.prevent="uploadCsv" class="form-container">
        <div class="form-row">
          <label>
            対象データ種別:
            <select v-model="targetType" required>
              <option value="">選択してください</option>
              <optgroup label="1. 独立マスタ（推奨）">
                <option value="categories">大分類カテゴリマスタ</option>
                <option value="suppliers">仕入先マスタ</option>
                <option value="warehouses">倉庫マスタ</option>
                <option value="employees">従業員マスタ</option>
              </optgroup>
              <optgroup label="2. 品目・業務データ">
                <option value="items" disabled>品目マスタ (次フェーズ実装予定)</option>
                <option value="stocks" disabled>在庫データ (次フェーズ実装予定)</option>
                <option value="assets" disabled>社内資産データ (次フェーズ実装予定)</option>
              </optgroup>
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
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue';

const targetType = ref('');
const selectedFile = ref(null);
const fileInput = ref(null);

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

const uploadCsv = async () => {
  if (!selectedFile.value || !targetType.value) return;

  const formData = new FormData();
  formData.append('file', selectedFile.value);
  formData.append('type', targetType.value);

  try {
    const res = await fetch('/api/csv/import', {
      method: 'POST',
      body: formData
    });

    if (res.ok) {
      alert('CSVのインポートが完了しました');
      selectedFile.value = null;
      targetType.value = '';
      if (fileInput.value) fileInput.value.value = '';
    } else {
      const errText = await res.text();
      alert('インポートエラー: ' + errText);
    }
  } catch (err) {
    alert('通信エラーが発生しました: ' + err.message);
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
</style>