<template>
  <div class="stock-manager">
    <h2>拠点別在庫・入出庫管理</h2>

    <!-- 入出庫・棚卸調整トランザクション登録 -->
    <div class="card">
      <h3>入出庫・棚卸調整の登録[cite: 2]</h3>
      <form @submit.prevent="executeTransaction" class="form-container">
        <div class="form-row">
          <label>
            対象倉庫:
            <select v-model="transaction.warehouse_id" required>
              <option value="">倉庫を選択</option>
              <option v-for="w in warehouses" :key="w.warehouse_id" :value="w.warehouse_id">
                {{ w.warehouse_name }}
              </option>
            </select>
          </label>

          <label>
            対象品目:
            <select v-model="transaction.item_id" required>
              <option value="">品目を選択</option>
              <option v-for="i in items" :key="i.item_id" :value="i.item_id">
                {{ i.item_id }} - {{ i.item_name }}
              </option>
            </select>
          </label>

          <label>
            処理区分:
            <select v-model="transaction.transaction_type" required>
              <option value="入庫">入庫</option>
              <option value="出庫">出庫</option>
              <option value="棚卸調整">棚卸調整 (絶対値セット)</option>
            </select>
          </label>
        </div>

        <div class="form-row">
          <label>
            数量:
            <input type="number" v-model.number="transaction.quantity" min="1" required />
          </label>

          <label>
            確定仕入単価 (円):
            <input type="number" v-model.number="transaction.actual_unit_price" min="0" />
          </label>

          <label>
            担当者:
            <select v-model="transaction.employee_id">
              <option value="">担当者を選択</option>
              <option v-for="e in employees" :key="e.employee_id" :value="e.employee_id">
                {{ e.employee_name }}
              </option>
            </select>
          </label>
        </div>

        <button type="submit" class="btn-primary">処理実行</button>
      </form>
    </div>

    <!-- 現在庫一覧 -->
    <div class="card">
      <div class="card-header">
        <h3>拠点別現在庫一覧</h3>
        <select v-model="filterWarehouse" @change="fetchStocks">
          <option value="">すべての倉庫</option>
          <option v-for="w in warehouses" :key="w.warehouse_id" :value="w.warehouse_id">
            {{ w.warehouse_name }}
          </option>
        </select>
      </div>

      <table class="data-table">
        <thead>
          <tr>
            <th>倉庫名</th>
            <th>品目コード</th>
            <th>品名</th>
            <th>現在庫数</th>
            <th>棚番</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in stocks" :key="s.warehouse_id + '-' + s.item_id">
            <td>{{ s.warehouse_name }}</td>
            <td><strong>{{ s.item_id }}</strong></td>
            <td>{{ s.item_name }}</td>
            <td>
              <strong :class="s.current_stock > 0 ? 'text-normal' : 'text-danger'">
                {{ s.current_stock }}
              </strong>
            </td>
            <td>{{ s.rack_location || '-' }}</td>
            <td>
              <button @click="viewHistory(s.item_id, s.warehouse_id)" class="btn-sm">履歴表示</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 入出庫履歴表示ダイアログ / エリア -->
    <div v-if="historyList.length > 0" class="card">
      <div class="card-header">
        <h3>入出庫・棚卸履歴 ({{ selectedHistoryItem }})</h3>
        <button @click="historyList = []" class="btn-sm btn-close">閉じる</button>
      </div>
      <table class="data-table">
        <thead>
          <tr>
            <th>日時</th>
            <th>区分</th>
            <th>数量</th>
            <th>確定単価</th>
            <th>担当者ID</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="h in historyList" :key="h.transaction_id">
            <td>{{ new Date(h.transaction_date).toLocaleString() }}</td>
            <td>
              <span :class="getBadgeClass(h.transaction_type)">
                {{ h.transaction_type }}
              </span>
            </td>
            <td>{{ h.quantity }}</td>
            <td>¥{{ h.actual_unit_price?.toLocaleString() }}</td>
            <td>{{ h.employee_id || '-' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';

const stocks = ref([]);
const warehouses = ref([]);
const items = ref([]);
const employees = ref([]);
const historyList = ref([]);
const selectedHistoryItem = ref('');
const filterWarehouse = ref('');

const transaction = ref({
  warehouse_id: '',
  item_id: '',
  transaction_type: '入庫',
  quantity: 1,
  actual_unit_price: 0,
  employee_id: ''
});

const fetchStocks = async () => {
  let url = '/api/stock';
  if (filterWarehouse.value) {
    url += `?warehouse_id=${filterWarehouse.value}`;
  }
  const res = await fetch(url);
  stocks.value = await res.json();
};

const fetchMasterData = async () => {
  const resW = await fetch('/api/warehouses');
  warehouses.value = await resW.json();

  const resI = await fetch('/api/items');
  items.value = await resI.json();

  const resE = await fetch('/api/employees');
  employees.value = await resE.json();
};

const executeTransaction = async () => {
  const res = await fetch('/api/stock/transactions', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json; charset=utf-8' },
    body: JSON.stringify(transaction.value)
  });

  if (res.ok) {
    alert('処理を完了しました');
    fetchStocks();
  } else {
    const err = await res.text();
    alert('エラー: ' + err);
  }
};

const viewHistory = async (itemId, warehouseId) => {
  selectedHistoryItem.value = itemId;
  const res = await fetch(`/api/stock/transactions?item_id=${itemId}&warehouse_id=${warehouseId}`);
  historyList.value = await res.json();
};

const getBadgeClass = (type) => {
  switch (type) {
    case '入庫': return 'badge badge-success';
    case '出庫': return 'badge badge-danger';
    default: return 'badge badge-warning';
  }
};

onMounted(() => {
  fetchStocks();
  fetchMasterData();
});
</script>

<style scoped>
.stock-manager { display: flex; flex-direction: column; gap: 20px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.form-container { display: flex; flex-direction: column; gap: 12px; margin-top: 10px; }
.form-row { display: flex; gap: 15px; flex-wrap: wrap; }
.form-row label { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; flex: 1; min-width: 180px; }
.form-row input, .form-row select { padding: 6px 10px; border: 1px solid #ccc; border-radius: 4px; }
.text-danger { color: #dc2626; }
.text-normal { color: #059669; }
.btn-sm { padding: 4px 8px; font-size: 0.85rem; cursor: pointer; }
.btn-close { background: #6b7280; color: #fff; border: none; border-radius: 4px; }
.badge { padding: 3px 8px; border-radius: 4px; font-size: 0.8rem; font-weight: bold; }
.badge-success { background: #d1fae5; color: #065f46; }
.badge-danger { background: #fee2e2; color: #991b1b; }
.badge-warning { background: #fef3c7; color: #92400e; }
</style>