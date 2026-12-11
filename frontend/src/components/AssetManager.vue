<template>
  <div class="asset-manager">
    <h2>社内資産・シリアル貸与返却管理</h2>

    <!-- 資産新規登録フォーム -->
    <div class="card">
      <h3>新規資産（シリアル管理）登録</h3>
      <form @submit.prevent="registerAsset" class="form-grid">
        <label>
          対象品目:
          <select v-model="newAsset.item_id" required>
            <option value="">品目を選択してください</option>
            <option v-for="item in items" :key="item.item_id" :value="item.item_id">
              {{ item.item_id }} - {{ item.item_name }}
            </option>
          </select>
        </label>
        <label>
          シリアル番号 / IMEI:
          <input type="text" v-model="newAsset.serial_number" placeholder="例: SN-2026-9999" required />
        </label>
        <button type="submit" class="btn-primary">資産登録</button>
      </form>
    </div>

    <!-- 資産一覧および貸与・返却操作 -->
    <div class="card">
      <h3>社内資産一覧</h3>
      <table class="data-table">
        <thead>
          <tr>
            <th>資産ID</th>
            <th>品名</th>
            <th>シリアル番号</th>
            <th>ステータス</th>
            <th>現在の使用者</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="asset in assets" :key="asset.asset_id">
            <td>{{ asset.asset_id }}</td>
            <td>{{ asset.item_name }}</td>
            <td>{{ asset.serial_number }}</td>
            <td>
              <span :class="['badge', asset.status === '保管中' ? 'badge-success' : 'badge-warning']">
                {{ asset.status }}
              </span>
            </td>
            <td>{{ asset.employee_name || '-' }}</td>
            <td>
              <!-- 貸与フォーム -->
              <div v-if="asset.status === '保管中'" class="action-cell">
                <select v-model="assignEmployeeMap[asset.asset_id]">
                  <option value="">使用者を選択</option>
                  <option v-for="emp in employees" :key="emp.employee_id" :value="emp.employee_id">
                    {{ emp.employee_name }}
                  </option>
                </select>
                <button @click="assignAsset(asset.asset_id)" class="btn-sm">貸与</button>
              </div>
              <!-- 返却ボタン -->
              <div v-else class="action-cell">
                <button @click="returnAsset(asset.asset_id)" class="btn-sm btn-danger">返却</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';

const assets = ref([]);
const items = ref([]);
const employees = ref([]);
const assignEmployeeMap = ref({});

const newAsset = ref({
  item_id: '',
  serial_number: ''
});

const fetchAssets = async () => {
  const res = await fetch('/api/assets');
  assets.value = await res.json();
};

const fetchMasterData = async () => {
  const resItems = await fetch('/api/items');
  items.value = await resItems.json();

  const resEmp = await fetch('/api/employees');
  employees.value = await resEmp.json();
};

const registerAsset = async () => {
  const res = await fetch('/api/assets/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(newAsset.value)
  });
  if (res.ok) {
    alert('登録が完了しました');
    newAsset.value = { item_id: '', serial_number: '' };
    fetchAssets();
  } else {
    const err = await res.text();
    alert('エラー: ' + err);
  }
};

const assignAsset = async (assetId) => {
  const employeeId = assignEmployeeMap.value[assetId];
  if (!employeeId) {
    alert('使用者を選択してください');
    return;
  }
  const res = await fetch('/api/assets/assign', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ asset_id: assetId, employee_id: employeeId })
  });
  if (res.ok) {
    fetchAssets();
  } else {
    const err = await res.text();
    alert('エラー: ' + err);
  }
};

const returnAsset = async (assetId) => {
  if (!confirm('返却処理を実行しますか？')) return;
  const res = await fetch('/api/assets/return', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ asset_id: assetId })
  });
  if (res.ok) {
    fetchAssets();
  } else {
    const err = await res.text();
    alert('エラー: ' + err);
  }
};

onMounted(() => {
  fetchAssets();
  fetchMasterData();
});
</script>

<style scoped>
.asset-manager { display: flex; flex-direction: column; gap: 20px; }
.card { background: #fff; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
.form-grid { display: flex; gap: 15px; align-items: flex-end; }
.data-table { width: 100%; border-collapse: collapse; margin-top: 10px; }
.data-table th, .data-table td { border: 1px solid #ddd; padding: 8px; text-align: left; }
.badge { padding: 4px 8px; border-radius: 4px; font-weight: bold; }
.badge-success { background: #e6fffa; color: #047857; }
.badge-warning { background: #ffbebf; color: #b45309; }
.action-cell { display: flex; gap: 5px; }
.btn-primary { background: #2563eb; color: #fff; border: none; padding: 8px 16px; border-radius: 4px; cursor: pointer; }
.btn-sm { padding: 4px 8px; cursor: pointer; }
.btn-danger { background: #dc2626; color: #fff; border: none; border-radius: 4px; }
</style>