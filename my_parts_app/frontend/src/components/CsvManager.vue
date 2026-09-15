<template>
  <div class="csv-manager">
    <h2>CSV一括データ管理</h2>

    <!-- CSVエクスポート -->
    <div class="card">
      <h3>データエクスポート（ダウンロード）</h3>
      <p class="description">指定したマスタ・データのCSVファイルをダウンロードします。</p>
      <div class="action-grid">
        <button @click="downloadCsv('items')" class="btn-primary">品目マスタ CSV出力</button>
        <button @click="downloadCsv('stocks')" class="btn-primary">在庫一覧 CSV出力</button>
        <button @click="downloadCsv('assets')" class="btn-primary">社内資産 CSV出力</button>
      </div>
    </div>

    <!-- CSVインポート -->
    <div class="card">
      <h3>データインポート（一括登録）</h3>
      <p class="description">CSVファイルをアップロードしてデータを一括登録・更新します。</p>
      <form @submit.prevent="uploadCsv" class="form-container">
        <div class="form-row">
          <label>
            対象データ種別:
            <select v-model="targetType" required>
              <option value="">選択してください</option>
              <option value="items">品目マスタ</option>
              <option value="stocks">在庫データ</option>
              <option value="assets">社内資産データ</option>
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
.action-grid { display: flex; gap: 12px; flex-wrap: wrap; }
.form-container { display: flex; flex-direction: column; gap: 12px; }
.form-row { display: flex; gap: 15px; flex-wrap: wrap; }
.form-row label { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; flex: 1; min-width: 200px; }
.form-row input, .form-row select { padding: 6px 10px; border: 1px solid #ccc; border-radius: 4px; }
</style>