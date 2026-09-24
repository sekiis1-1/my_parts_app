<template>
  <div class="purchase-manager">
    <h2>現場起点 一括発注管理</h2>

    <!-- 一括発注登録カード -->
    <div class="card">
      <h3>新規一括発注登録</h3>
      <form @submit.prevent="submitBulkOrder" class="form-container">
        <!-- 現場・発注基本情報 -->
        <div class="form-row">
          <label>
            発注日:
            <input type="date" v-model="form.order_date" required />
          </label>
          <label>
            発注登録者 (自社):
            <select v-model="form.employee_id" required>
              <option value="">選択してください</option>
              <option v-for="e in employees" :key="e.employee_id" :value="e.employee_id">
                {{ e.employee_name }}
              </option>
            </select>
          </label>
          <label>
            現場名:
            <input type="text" v-model="form.site_name" placeholder="例: ○○ビル改修工事現場" />
          </label>
          <label>
            現場担当者:
            <select v-model="form.assigned_employee_id">
              <option value="">選択してください</option>
              <option v-for="e in employees" :key="e.employee_id" :value="e.employee_id">
                {{ e.employee_name }}
              </option>
            </select>
          </label>
        </div>

        <div class="form-row">
          <label class="full-width">
            全体備考:
            <input type="text" v-model="form.notes" placeholder="現場全体に関する申し送り事項" />
          </label>
        </div>

        <!-- 明細リストテーブル -->
        <div class="table-section">
          <h4>発注明細（仕入先・送料個別指定）</h4>
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 18%;">仕入先 *</th>
                <th style="width: 30%;">品目 (メーカー / 品名 / 型式) *</th>
                <th style="width: 8%;">数量</th>
                <th style="width: 12%;">単価 (円)</th>
                <th style="width: 10%;">送料 (円)</th>
                <th style="width: 16%;">明細備考</th>
                <th style="width: 6%;">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(item, index) in form.items" :key="index">
                <!-- 仕入先選択 -->
                <td>
                  <select v-model="item.supplier_id" @change="onSupplierChange(item)" required>
                    <option value="">仕入先を選択</option>
                    <option v-for="s in suppliers" :key="s.supplier_id" :value="s.supplier_id">
                      {{ s.supplier_name }}
                    </option>
                  </select>
                </td>

                <!-- 品目選択または新規手動入力セル -->
                <td>
                  <div class="item-cell">
                    <select
                      v-model="item.item_id"
                      @change="onItemChange(item)"
                      :disabled="!item.supplier_id"
                      required
                    >
                      <option value="">
                        {{ item.supplier_id ? '品目を選択してください' : '先に仕入先を選択してください' }}
                      </option>
                      <option value="__NEW__" class="option-new">+ 新規品目を入力する</option>
                      <option
                        v-for="i in getFilteredItems(item.supplier_id)"
                        :key="i.item_id"
                        :value="i.item_id"
                      >
                        {{ i.item_name }} {{ i.item_number ? `(${i.item_number})` : '' }}
                      </option>
                    </select>

                    <!-- 手動入力モード（__NEW__ 選択時） -->
                    <div v-if="item.item_id === '__NEW__'" class="custom-item-inputs">
                      <div class="input-tag">1段目（メーカー）</div>
                      <input
                        type="text"
                        v-model="item.custom_maker"
                        placeholder="例: ACME"
                        required
                      />
                      <div class="input-tag">2段目（品名）</div>
                      <input
                        type="text"
                        v-model="item.custom_item_name"
                        placeholder="例: 高圧ポンプユニット"
                        required
                      />
                      <div class="input-tag">3段目（型式 / メーカー品番）</div>
                      <input
                        type="text"
                        v-model="item.custom_item_number"
                        placeholder="例: PU-2026-X"
                        required
                      />
                    </div>

                    <!-- 既存品目選択時の 3段表示 details -->
                    <div v-else class="item-details">
                      <div class="item-maker">メーカー: {{ getItemMaker(item.item_id) || '-' }}</div>
                      <div class="item-name">{{ getItemName(item.item_id) || '（未選択）' }}</div>
                      <div class="item-number">型式: {{ getItemNumber(item.item_id) || '-' }}</div>
                    </div>
                  </div>
                </td>

                <td>
                  <input type="number" min="1" v-model.number="item.quantity" required />
                </td>

                <!-- 単価入力 -->
                <td>
                  <input type="number" min="0" v-model.number="item.unit_price" />
                  <div v-if="isPriceChanged(item)" class="price-notice">
                    改定登録対象
                  </div>
                </td>

                <td>
                  <input type="number" min="0" v-model.number="item.shipping_fee" />
                </td>
                <td>
                  <input type="text" v-model="item.item_notes" placeholder="備考" />
                </td>
                <td>
                  <button
                    type="button"
                    class="btn-sm btn-danger"
                    @click="removeItem(index)"
                    :disabled="form.items.length === 1"
                  >
                    削除
                  </button>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="table-actions">
            <button type="button" class="btn-secondary" @click="addItem">+ 明細行を追加</button>
          </div>
        </div>

        <!-- 金額合計 ＆ 送信処理 -->
        <div class="summary-footer">
          <div class="total-display">
            <span>品目小計: <strong>¥{{ totalItemAmount.toLocaleString() }}</strong></span>
            <span>送料合計: <strong>¥{{ totalShippingFee.toLocaleString() }}</strong></span>
            <span class="grand-total">総合計: <strong>¥{{ grandTotal.toLocaleString() }}</strong></span>
          </div>

          <div class="form-actions">
            <button type="submit" class="btn-primary" :disabled="isSubmitting">
              {{ isSubmitting ? '登録中...' : '一括発注を発行' }}
            </button>
          </div>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue';
import { fetchEmployees, fetchSuppliers, fetchItems } from '../api.js';

const employees = ref([]);
const suppliers = ref([]);
const items = ref([]);
const supplierItems = ref([]);
const isSubmitting = ref(false);

const createEmptyItem = () => ({
  supplier_id: '',
  item_id: '',
  custom_maker: '',
  custom_item_name: '',
  custom_item_number: '',
  quantity: 1,
  unit_price: 0,
  initial_unit_price: null,
  shipping_fee: 0,
  item_notes: ''
});

const form = reactive({
  order_date: new Date().toISOString().substring(0, 10),
  employee_id: '',
  site_name: '',
  assigned_employee_id: '',
  notes: '',
  items: [createEmptyItem()]
});

// マスタデータ一括ロード
const loadMasterData = async () => {
  try {
    employees.value = await fetchEmployees();
    suppliers.value = await fetchSuppliers();
    items.value = await fetchItems();

    const resSI = await fetch('/api/supplier-items');
    if (resSI.ok) {
      supplierItems.value = await resSI.json();
    }
  } catch (err) {
    alert('マスタデータの取得に失敗しました: ' + err.message);
  }
};

// 選択した仕入先に紐づく品目一覧（該当なしまたは制限なしの場合は全品目を表示）
const getFilteredItems = (supplierId) => {
  if (!supplierId) return items.value;
  const validItemIds = supplierItems.value
    .filter(si => si.supplier_id === supplierId)
    .map(si => si.item_id);

  // 該当する品目がない場合（ヒットしなかった場合）はすべて表示する
  if (validItemIds.length === 0) return items.value;
  return items.value.filter(i => validItemIds.includes(i.item_id));
};

// 仕入先変更時のハンドラ
const onSupplierChange = (item) => {
  if (item.item_id === '__NEW__') return;
  const validItems = getFilteredItems(item.supplier_id);
  if (!validItems.some(i => i.item_id === item.item_id)) {
    item.item_id = '';
    item.unit_price = 0;
    item.initial_unit_price = null;
  } else if (item.item_id) {
    onItemChange(item);
  }
};

// 品目選択時のハンドラ
const onItemChange = (item) => {
  if (item.item_id === '__NEW__') {
    item.unit_price = 0;
    item.initial_unit_price = null;
    return;
  }

  if (!item.supplier_id || !item.item_id) return;

  const target = supplierItems.value.find(
    si => si.supplier_id === item.supplier_id && si.item_id === item.item_id
  );

  if (target && target.purchase_price !== undefined) {
    item.unit_price = Number(target.purchase_price);
    item.initial_unit_price = Number(target.purchase_price);
  } else {
    item.unit_price = 0;
    item.initial_unit_price = 0;
  }
};

// 表示ヘルパー（メーカー、品名、型式）
const getItemMaker = (itemId) => {
  if (!itemId || itemId === '__NEW__') return '';
  const found = items.value.find(i => i.item_id === itemId);
  return found ? found.maker : '';
};

const getItemName = (itemId) => {
  if (!itemId || itemId === '__NEW__') return '';
  const found = items.value.find(i => i.item_id === itemId);
  return found ? found.item_name : '';
};

const getItemNumber = (itemId) => {
  if (!itemId || itemId === '__NEW__') return '';
  const found = items.value.find(i => i.item_id === itemId);
  return found ? found.item_number : '';
};

// 単価が変更されたかどうかの判定
const isPriceChanged = (item) => {
  return (
    item.item_id !== '__NEW__' &&
    item.supplier_id &&
    item.item_id &&
    item.initial_unit_price !== null &&
    Number(item.unit_price) !== Number(item.initial_unit_price)
  );
};

// 明細行追加（直上の内容を引き継ぐ）
const addItem = () => {
  const lastIndex = form.items.length - 1;
  if (lastIndex >= 0) {
    const lastItem = form.items[lastIndex];
    form.items.push({
      supplier_id: lastItem.supplier_id,
      item_id: lastItem.item_id,
      custom_maker: lastItem.custom_maker,
      custom_item_name: lastItem.custom_item_name,
      custom_item_number: lastItem.custom_item_number,
      quantity: lastItem.quantity,
      unit_price: lastItem.unit_price,
      initial_unit_price: lastItem.initial_unit_price,
      shipping_fee: lastItem.shipping_fee,
      item_notes: lastItem.item_notes
    });
  } else {
    form.items.push(createEmptyItem());
  }
};

const removeItem = (index) => {
  if (form.items.length > 1) {
    form.items.splice(index, 1);
  }
};

// 合計金額計算
const totalItemAmount = computed(() => {
  return form.items.reduce((sum, item) => sum + (Number(item.quantity || 0) * Number(item.unit_price || 0)), 0);
});

const totalShippingFee = computed(() => {
  return form.items.reduce((sum, item) => sum + Number(item.shipping_fee || 0), 0);
});

const grandTotal = computed(() => {
  return totalItemAmount.value + totalShippingFee.value;
});

// 送信処理（新規品目登録 ➔ 仕入先取扱設定追加 ➔ 一括発注発行）
const submitBulkOrder = async () => {
  isSubmitting.value = true;
  try {
    // 1. 新規入力された品目（__NEW__）を API 経由で items および supplier_items に登録
    for (const item of form.items) {
      if (item.item_id === '__NEW__') {
        // 品目マスタ (items) 登録
        const resItem = await fetch('/api/items', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json; charset=utf-8' },
          body: JSON.stringify({
            maker: item.custom_maker,
            item_name: item.custom_item_name,
            item_number: item.custom_item_number,
            item_type: 'パーツ',
            unit: '個'
          })
        });

        if (!resItem.ok) {
          throw new Error('新規品目の登録に失敗しました: ' + (await resItem.text()));
        }

        const createdItem = await resItem.json();
        const newPartId = createdItem.item_id;

        // 仕入先取扱設定 (supplier_items) 登録
        const resSI = await fetch('/api/supplier-items', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json; charset=utf-8' },
          body: JSON.stringify({
            supplier_id: item.supplier_id,
            item_id: newPartId,
            purchase_price: item.unit_price
          })
        });

        if (!resSI.ok) {
          throw new Error('仕入先取扱設定の登録に失敗しました: ' + (await resSI.text()));
        }

        // 明細の item_id を発行された新しいIDへ差し替え
        item.item_id = newPartId;
      }
    }

    // 2. 単価が手動変更された既存品目について item_prices への新規追加
    const changedPriceItems = form.items.filter(item => isPriceChanged(item));
    if (changedPriceItems.length > 0) {
      const priceUpdatePromises = changedPriceItems.map(item =>
        fetch('/api/item-prices', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json; charset=utf-8' },
          body: JSON.stringify({
            supplier_id: item.supplier_id,
            item_id: item.item_id,
            purchase_price: item.unit_price,
            start_date: form.order_date
          })
        })
      );
      await Promise.all(priceUpdatePromises);
    }

    // 3. 一括発注登録リクエストの実行
    const res = await fetch('/api/purchase-orders/bulk', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify(form)
    });

    if (res.ok) {
      alert('一括発注の登録が完了しました。');
      form.site_name = '';
      form.assigned_employee_id = '';
      form.notes = '';
      form.items = [createEmptyItem()];
      loadMasterData();
    } else {
      const err = await res.text();
      alert('発注登録エラー: ' + err);
    }
  } catch (err) {
    alert('エラーが発生しました: ' + err.message);
  } finally {
    isSubmitting.value = false;
  }
};

onMounted(() => {
  loadMasterData();
});
</script>

<style scoped>
.purchase-manager { display: flex; flex-direction: column; gap: 20px; }
.form-container { display: flex; flex-direction: column; gap: 16px; margin-top: 10px; }
.form-row { display: flex; gap: 15px; flex-wrap: wrap; }
.form-row label { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; flex: 1; min-width: 180px; }
.form-row input, .form-row select { padding: 6px 10px; border: 1px solid #ccc; border-radius: 4px; }
.full-width { width: 100%; }
.table-section { margin-top: 10px; }
.table-section h4 { font-size: 0.95rem; color: #374151; margin-bottom: 8px; }

/* 3段表示 details スタイル */
.item-cell { display: flex; flex-direction: column; gap: 4px; }
.item-details { background: #f8fafc; padding: 6px 8px; border-radius: 4px; border: 1px solid #e2e8f0; font-size: 0.82rem; display: flex; flex-direction: column; gap: 2px; }
.item-maker { color: #475569; font-size: 0.78rem; font-weight: 500; }
.item-name { font-weight: 600; color: #1e293b; }
.item-number { color: #64748b; font-size: 0.78rem; }

/* 手動入力フォーム（3段入力）スタイル */
.custom-item-inputs { background: #ffbebf; border: 1px dashed #f59e0b; padding: 6px 8px; border-radius: 4px; margin-top: 4px; display: flex; flex-direction: column; gap: 4px; }
.input-tag { font-size: 0.72rem; color: #b45309; font-weight: bold; }
.custom-item-inputs input { padding: 4px 6px; font-size: 0.82rem; border: 1px solid #fcd34d; border-radius: 3px; }

.option-new { font-weight: bold; color: #2563eb; }
.price-notice { font-size: 0.72rem; color: #d97706; font-weight: bold; margin-top: 2px; }

.data-table input, .data-table select { width: 100%; padding: 4px 6px; border: 1px solid #ccc; border-radius: 4px; box-sizing: border-box; }
.table-actions { margin-top: 8px; }
.btn-secondary { background: #e5e7eb; color: #374151; border: none; padding: 6px 12px; border-radius: 4px; cursor: pointer; font-size: 0.85rem; }
.btn-secondary:hover { background: #d1d5db; }
.summary-footer { display: flex; justify-content: space-between; align-items: center; border-top: 2px solid #e5e7eb; padding-top: 16px; margin-top: 10px; }
.total-display { display: flex; gap: 20px; font-size: 0.95rem; }
.grand-total { color: #2563eb; font-size: 1.1rem; }
.btn-danger:disabled { opacity: 0.5; cursor: not-allowed; }
</style>