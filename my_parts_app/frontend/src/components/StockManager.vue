<script setup>
import { ref, onMounted } from 'vue'

const stocks = ref([])
const warehouses = ref([])
const loading = ref(false)        // データ読み込み中フラグ
const submitting = ref(false)     // フォーム送信中フラグ
const notification = ref(null)   // 通知メッセージ状態 { type: 'success' | 'error', text: '' }

const form = ref({
  item_id: '',
  warehouse_id: '',
  transaction_type: '入庫',
  quantity: 1,
  actual_unit_price: 0,
  employee_id: 'EMP-001'
})

// 通知表示用ヘパー関数
const showNotification = (type, text) => {
  notification.value = { type, text }
}

// フォームリセット
const resetForm = () => {
  form.value.item_id = ''
  form.value.quantity = 1
  form.value.actual_unit_price = 0
}

// 初期データ取得
const loadData = async () => {
  loading.value = true
  try {
    const [resStock, resWH] = await Promise.all([
      fetch('/api/stock'),
      fetch('/api/warehouses')
    ])
    if (resStock.ok) stocks.value = (await resStock.json()) || []
    if (resWH.ok) {
      const whData = (await resWH.json()) || []
      warehouses.value = whData
      if (whData.length > 0 && !form.value.warehouse_id) {
        form.value.warehouse_id = whData[0].warehouse_id
      }
    }
  } catch (err) {
    showNotification('error', 'データの取得に失敗しました: ' + err.message)
  } finally {
    loading.value = false
  }
}

// フォーム送信処理（入出庫実行）
const handleSubmit = async () => {
  notification.value = null
  submitting.value = true

  try {
    const res = await fetch('/api/stock/transactions', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        ...form.value,
        quantity: Number(form.value.quantity),
        actual_unit_price: Number(form.value.actual_unit_price)
      })
    })

    if (!res.ok) {
      const errText = await res.text()
      throw new Error(errText || '処理に失敗しました')
    }

    showNotification('success', `【成功】${form.value.transaction_type}処理が完了しました`)
    resetForm()     // 入力欄をクリア
    await loadData() // 在庫一覧を再取得して最新化
  } catch (err) {
    showNotification('error', '【エラー】' + err.message)
  } finally {
    submitting.value = false
  }
}

onMounted(loadData)
</script>

<template>
  <div class="stock-container">
    <h2>在庫管理・入出庫処理</h2>

    <!-- 通知エリア（エラー / 成功メッセージ） -->
    <div
      v-if="notification"
      :class="['notification-bar', notification.type]"
    >
      <span>{{ notification.text }}</span>
      <button class="close-btn" @click="notification = null">×</button>
    </div>

    <!-- 入出庫登録フォーム -->
    <form @submit.prevent="handleSubmit" class="form-card">
      <h3>入出庫登録</h3>
      <div class="form-grid">
        <div>
          <label>品目ID: </label>
          <input
            v-model.trim="form.item_id"
            type="text"
            placeholder="例: ITM-RLY-00001"
            required
            class="input-field"
          />
        </div>

        <div>
          <label>対象倉庫: </label>
          <select v-model="form.warehouse_id" required class="input-field">
            <option v-for="wh in warehouses" :key="wh.warehouse_id" :value="wh.warehouse_id">
              {{ wh.warehouse_name }} ({{ wh.warehouse_id }})
            </option>
          </select>
        </div>

        <div>
          <label>処理区分: </label>
          <select v-model="form.transaction_type" class="input-field">
            <option value="入庫">入庫 (+)</option>
            <option value="出庫">出庫 (-)</option>
            <option value="棚卸調整">棚卸調整</option>
          </select>
        </div>

        <div>
          <label>数量: </label>
          <input
            v-model.number="form.quantity"
            type="number"
            min="1"
            required
            class="input-field"
          />
        </div>

        <div>
          <label>単価: </label>
          <input
            v-model.number="form.actual_unit_price"
            type="number"
            min="0"
            class="input-field"
          />
        </div>

        <div>
          <label>担当者ID: </label>
          <input
            v-model.trim="form.employee_id"
            type="text"
            class="input-field"
          />
        </div>
      </div>

      <button type="submit" :disabled="submitting" class="submit-btn">
        {{ submitting ? '送信中...' : '処理実行' }}
      </button>
    </form>

    <!-- 在庫一覧表示 -->
    <h3>現在庫一覧</h3>
    <p v-if="loading">読み込み中...</p>
    <table v-else class="stock-table">
      <thead>
        <tr>
          <th>品目ID</th>
          <th>倉庫ID</th>
          <th>現在庫数</th>
          <th>棚番</th>
        </tr>
      </thead>
      <tbody>
        <tr v-if="stocks.length === 0">
          <td colspan="4" class="empty-cell">在庫データがありません</td>
        </tr>
        <tr v-for="stock in stocks" :key="`${stock.item_id}-${stock.warehouse_id}`">
          <td>{{ stock.item_id }}</td>
          <td>{{ stock.warehouse_id }}</td>
          <td class="stock-num">{{ stock.current_stock }}</td>
          <td>{{ stock.rack_location || '-' }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.stock-container {
  padding: 20px;
  max-width: 900px;
  margin: 0 auto;
}

.notification-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  border-radius: 4px;
  margin-bottom: 20px;
  font-weight: bold;
}
.notification-bar.success {
  background-color: #d4edda;
  color: #155724;
  border: 1px solid #c3e6cb;
}
.notification-bar.error {
  background-color: #f8d7da;
  color: #721c24;
  border: 1px solid #f5c6cb;
}
.close-btn {
  background: none;
  border: none;
  font-size: 18px;
  cursor: pointer;
  color: inherit;
}

.form-card {
  border: 1px solid #ddd;
  border-radius: 6px;
  padding: 20px;
  background-color: #fff;
  margin-bottom: 30px;
}

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 15px;
}

.input-field {
  width: 100%;
  padding: 8px;
  margin-top: 4px;
  box-sizing: border-box;
  border: 1px solid #ccc;
  border-radius: 4px;
}

.submit-btn {
  margin-top: 20px;
  padding: 10px 24px;
  background-color: #007bff;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 15px;
}
.submit-btn:disabled {
  background-color: #6c757d;
  cursor: not-allowed;
}

.stock-table {
  width: 100%;
  border-collapse: collapse;
  background-color: #fff;
}
.stock-table th, .stock-table td {
  border: 1px solid #ddd;
  padding: 10px;
  text-align: left;
}
.stock-table th {
  background-color: #f4f4f4;
}
.stock-num {
  text-align: right;
  font-weight: bold;
}
.empty-cell {
  text-align: center;
  color: #777;
}
</style>