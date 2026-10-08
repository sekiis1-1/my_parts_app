<template>
  <div class="purchase-manager">
    <h2>発注・入荷管理</h2>

    <!-- モード切り替えサブタブ -->
    <div class="sub-tabs">
      <button
        :class="{ active: activeMode === 'supplier_based' }"
        @click="activeMode = 'supplier_based'"
      >
        仕入先起点で発注（メイン）
      </button>
      <button
        :class="{ active: activeMode === 'site_based' }"
        @click="activeMode = 'site_based'"
      >
        現場起点で一括発注
      </button>
      <button
        :class="{ active: activeMode === 'history' }"
        @click="switchHistoryTab"
      >
        発注履歴・入荷確認
      </button>
    </div>

    <!-- =================================================== -->
    <!-- 1. 仕入先起点で発注 (メイン)                        -->
    <!-- =================================================== -->
    <div v-if="activeMode === 'supplier_based'" class="card">
      <h3>仕入先指定発注</h3>
      <p class="description">特定の仕入先に対して品目をまとめて発注します。</p>

      <form @submit.prevent="submitSupplierOrder" class="form-container">
        <div class="form-row">
          <label>
            発注日 *:
            <input type="date" v-model="supplierForm.order_date" required />
          </label>
          <label>
            発注登録者 (自社) *:
            <select v-model="supplierForm.employee_id" required>
              <option value="">選択してください</option>
              <option v-for="e in employees" :key="e.employee_id" :value="e.employee_id">
                {{ e.employee_name }}
              </option>
            </select>
          </label>
          <label>
            仕入先 *:
            <select v-model="supplierForm.supplier_id" @change="onMainSupplierChange" required>
              <option value="">仕入先を選択してください</option>
              <option v-for="s in suppliers" :key="s.supplier_id" :value="s.supplier_id">
                {{ s.supplier_name }}
              </option>
            </select>
          </label>
        </div>

        <div class="form-row">
          <label>
            現場名 (任意):
            <input type="text" v-model="supplierForm.site_name" placeholder="例: ○○ビル改修現場" />
          </label>
          <label>
            現場担当者 (任意):
            <select v-model="supplierForm.assigned_employee_id">
              <option value="">選択してください</option>
              <option v-for="e in employees" :key="e.employee_id" :value="e.employee_id">
                {{ e.employee_name }}
              </option>
            </select>
          </label>
        </div>

        <div class="form-row">
          <label class="full-width">
            備考:
            <input type="text" v-model="supplierForm.notes" placeholder="納入に関する伝達事項など" />
          </label>
        </div>

        <!-- 明細テーブル -->
        <div class="table-section">
          <h4>発注明細</h4>
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 38%;">品目 (メーカー / 品名 / 型式) *</th>
                <th style="width: 10%;">数量 *</th>
                <th style="width: 15%;">単価 (円)</th>
                <th style="width: 12%;">送料 (円)</th>
                <th style="width: 18%;">明細備考</th>
                <th style="width: 7%;">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(item, index) in supplierForm.items" :key="index">
                <td>
                  <div class="item-cell">
                    <select
                      v-model="item.item_id"
                      @change="onSupplierFormItemChange(item)"
                      :disabled="!supplierForm.supplier_id"
                      required
                    >
                      <option value="">
                        {{ supplierForm.supplier_id ? '品目を選択してください' : '先に上部で仕入先を選択してください' }}
                      </option>
                      <option value="__NEW__" class="option-new">+ 新規品目を入力する</option>
                      <option
                        v-for="i in getFilteredItems(supplierForm.supplier_id)"
                        :key="i.item_id"
                        :value="i.item_id"
                      >
                        {{ i.item_name }} {{ i.item_number ? `(${i.item_number})` : '' }}
                      </option>
                    </select>

                    <div v-if="item.item_id === '__NEW__'" class="custom-item-inputs">
                      <div class="input-tag">メーカー</div>
                      <input type="text" v-model="item.custom_maker" placeholder="例: ACME" required />
                      <div class="input-tag">品名</div>
                      <input type="text" v-model="item.custom_item_name" placeholder="例: 高圧ポンプ" required />
                      <div class="input-tag">型式 / メーカー品番</div>
                      <input type="text" v-model="item.custom_item_number" placeholder="例: PU-2026" required />
                    </div>

                    <div v-else-if="item.item_id" class="item-details">
                      <div class="item-maker">メーカー: {{ getItemMaker(item.item_id) || '-' }}</div>
                      <div class="item-name">{{ getItemName(item.item_id) }}</div>
                      <div class="item-number">型式: {{ getItemNumber(item.item_id) || '-' }}</div>
                    </div>
                  </div>
                </td>
                <td>
                  <input type="number" min="1" v-model.number="item.quantity" required />
                </td>
                <td>
                  <input type="number" min="0" v-model.number="item.unit_price" />
                  <div v-if="isPriceChanged(supplierForm.supplier_id, item)" class="price-notice">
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
                    @click="removeSupplierFormItem(index)"
                    :disabled="supplierForm.items.length === 1"
                  >
                    削除
                  </button>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="table-actions">
            <button type="button" class="btn-secondary" @click="addSupplierFormItem">+ 明細行を追加</button>
          </div>
        </div>

        <div class="summary-footer">
          <div class="total-display">
            <span>品目小計: <strong>¥{{ calcTotalAmount(supplierForm.items).toLocaleString() }}</strong></span>
            <span>送料合計: <strong>¥{{ calcTotalShipping(supplierForm.items).toLocaleString() }}</strong></span>
            <span class="grand-total">総合計: <strong>¥{{ (calcTotalAmount(supplierForm.items) + calcTotalShipping(supplierForm.items)).toLocaleString() }}</strong></span>
          </div>
          <button type="submit" class="btn-primary" :disabled="isSubmitting || !supplierForm.supplier_id">
            {{ isSubmitting ? '登録中...' : '発注を発行' }}
          </button>
        </div>
      </form>
    </div>

    <!-- =================================================== -->
    <!-- 2. 現場起点で一括発注                               -->
    <!-- =================================================== -->
    <div v-if="activeMode === 'site_based'" class="card">
      <h3>現場起点 一括発注登録</h3>
      <p class="description">複数仕入先の資材を一度に入力し、仕入先ごとに自動分割して発注を発行します。</p>

      <form @submit.prevent="submitSiteBulkOrder" class="form-container">
        <div class="form-row">
          <label>
            発注日 *:
            <input type="date" v-model="siteForm.order_date" required />
          </label>
          <label>
            発注登録者 (自社) *:
            <select v-model="siteForm.employee_id" required>
              <option value="">選択してください</option>
              <option v-for="e in employees" :key="e.employee_id" :value="e.employee_id">
                {{ e.employee_name }}
              </option>
            </select>
          </label>
          <label>
            現場名 *:
            <input type="text" v-model="siteForm.site_name" placeholder="例: ○○ビル改修工事現場" required />
          </label>
          <label>
            現場担当者:
            <select v-model="siteForm.assigned_employee_id">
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
            <input type="text" v-model="siteForm.notes" placeholder="現場全体に関する申し送り事項" />
          </label>
        </div>

        <div class="table-section">
          <h4>発注明細（仕入先・送料個別指定）</h4>
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 18%;">仕入先 *</th>
                <th style="width: 30%;">品目 (メーカー / 品名 / 型式) *</th>
                <th style="width: 8%;">数量 *</th>
                <th style="width: 12%;">単価 (円)</th>
                <th style="width: 10%;">送料 (円)</th>
                <th style="width: 16%;">明細備考</th>
                <th style="width: 6%;">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(item, index) in siteForm.items" :key="index">
                <td>
                  <select v-model="item.supplier_id" @change="onSiteFormSupplierChange(item)" required>
                    <option value="">仕入先を選択</option>
                    <option v-for="s in suppliers" :key="s.supplier_id" :value="s.supplier_id">
                      {{ s.supplier_name }}
                    </option>
                  </select>
                </td>
                <td>
                  <div class="item-cell">
                    <select
                      v-model="item.item_id"
                      @change="onSiteFormItemChange(item)"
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

                    <div v-if="item.item_id === '__NEW__'" class="custom-item-inputs">
                      <div class="input-tag">メーカー</div>
                      <input type="text" v-model="item.custom_maker" placeholder="例: ACME" required />
                      <div class="input-tag">品名</div>
                      <input type="text" v-model="item.custom_item_name" placeholder="例: 高圧ポンプ" required />
                      <div class="input-tag">型式 / メーカー品番</div>
                      <input type="text" v-model="item.custom_item_number" placeholder="例: PU-2026" required />
                    </div>

                    <div v-else-if="item.item_id" class="item-details">
                      <div class="item-maker">メーカー: {{ getItemMaker(item.item_id) || '-' }}</div>
                      <div class="item-name">{{ getItemName(item.item_id) }}</div>
                      <div class="item-number">型式: {{ getItemNumber(item.item_id) || '-' }}</div>
                    </div>
                  </div>
                </td>
                <td>
                  <input type="number" min="1" v-model.number="item.quantity" required />
                </td>
                <td>
                  <input type="number" min="0" v-model.number="item.unit_price" />
                  <div v-if="isPriceChanged(item.supplier_id, item)" class="price-notice">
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
                    @click="removeSiteFormItem(index)"
                    :disabled="siteForm.items.length === 1"
                  >
                    削除
                  </button>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="table-actions">
            <button type="button" class="btn-secondary" @click="addSiteFormItem">+ 明細行を追加</button>
          </div>
        </div>

        <div class="summary-footer">
          <div class="total-display">
            <span>品目小計: <strong>¥{{ calcTotalAmount(siteForm.items).toLocaleString() }}</strong></span>
            <span>送料合計: <strong>¥{{ calcTotalShipping(siteForm.items).toLocaleString() }}</strong></span>
            <span class="grand-total">総合計: <strong>¥{{ (calcTotalAmount(siteForm.items) + calcTotalShipping(siteForm.items)).toLocaleString() }}</strong></span>
          </div>
          <button type="submit" class="btn-primary" :disabled="isSubmitting">
            {{ isSubmitting ? '登録中...' : '一括発注を発行' }}
          </button>
        </div>
      </form>
    </div>

    <!-- =================================================== -->
    <!-- 3. 発注履歴・入荷確認                               -->
    <!-- =================================================== -->
    <div v-if="activeMode === 'history'" class="card">
      <h3>発注履歴・入荷処理</h3>
      <p class="description">登録された発注の確認および入荷処理を行います。</p>

      <table class="data-table">
        <thead>
          <tr>
            <th>発注ID</th>
            <th>発注日</th>
            <th>仕入先名</th>
            <th>現場名</th>
            <th>登録者名</th>
            <th>送料</th>
            <th>ステータス</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <template v-for="order in orderHistory" :key="order.order_id">
            <tr>
              <td><strong>#{{ order.order_id }}</strong></td>
              <td>{{ order.order_date }}</td>
              <td>{{ order.supplier?.supplier_name || order.supplier_name || `ID: ${order.supplier_id}` }}</td>
              <td>{{ order.site_name || '-' }}</td>
              <td>{{ order.employee?.employee_name || order.employee_name || `ID: ${order.employee_id}` }}</td>
              <td>¥{{ order.shipping_fee?.toLocaleString() }}</td>
              <td>
                <span :class="['status-badge', getStatusClass(order.status)]">
                  {{ getStatusText(order.status) }}
                </span>
              </td>
              <td>
                <button class="btn-secondary btn-sm" @click="toggleOrderDetails(order.order_id)">
                  {{ expandedOrderId === order.order_id ? '閉じる' : '明細表示' }}
                </button>
              </td>
            </tr>

            <!-- 明細行アコーディオン展開 -->
            <tr v-if="expandedOrderId === order.order_id" class="details-row">
              <td colspan="8">
                <div v-if="loadingDetails" class="p-10 text-muted">明細読み込み中...</div>
                <div v-else-if="currentOrderDetails" class="details-container">
                  <h5>発注ID #{{ currentOrderDetails.order_id }} 明細一覧</h5>
                  <p v-if="currentOrderDetails.notes" class="notes-text">備考: {{ currentOrderDetails.notes }}</p>

                  <table class="data-table sub-table">
                    <thead>
                      <tr>
                        <th>明細ID</th>
                        <th>メーカー</th>
                        <th>品名</th>
                        <th>型式</th>
                        <th>数量</th>
                        <th>単価</th>
                        <th>入荷状態</th>
                        <th>操作</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="item in currentOrderDetails.items" :key="item.order_item_id">
                        <td>{{ item.order_item_id }}</td>
                        <td>{{ item.maker || '-' }}</td>
                        <td><strong>{{ item.item_name }}</strong></td>
                        <td>{{ item.item_number || '-' }}</td>
                        <td>{{ item.quantity }} {{ item.unit || '個' }}</td>
                        <td>¥{{ item.unit_price?.toLocaleString() }}</td>
                        <td>
                          <span v-if="item.received_at" class="badge-success">
                            入荷済 ({{ formatDate(item.received_at) }})
                          </span>
                          <span v-else class="badge-warning">未入荷</span>
                        </td>
                        <td>
                          <button
                            v-if="!item.received_at"
                            class="btn-primary btn-sm"
                            @click="receiveItem(currentOrderDetails.order_id, item.order_item_id)"
                          >
                            入荷確定
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </td>
            </tr>
          </template>
          <tr v-if="orderHistory.length === 0">
            <td colspan="8" class="text-center p-20 text-muted">発注履歴が存在しません。</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue';
import { fetchEmployees, fetchSuppliers, fetchItems } from '../api.js';

const activeMode = ref('supplier_based');

const employees = ref([]);
const suppliers = ref([]);
const items = ref([]);
const supplierItems = ref([]);
const orderHistory = ref([]);
const isSubmitting = ref(false);

const expandedOrderId = ref(null);
const currentOrderDetails = ref(null);
const loadingDetails = ref(false);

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

// 1. 仕入先起点フォーム
const supplierForm = reactive({
  order_date: new Date().toISOString().substring(0, 10),
  employee_id: '',
  supplier_id: '',
  site_name: '',
  assigned_employee_id: '',
  notes: '',
  items: [createEmptyItem()]
});

// 2. 現場起点フォーム
const siteForm = reactive({
  order_date: new Date().toISOString().substring(0, 10),
  employee_id: '',
  site_name: '',
  assigned_employee_id: '',
  notes: '',
  items: [createEmptyItem()]
});

// マスタデータ読み込み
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
    console.error('マスタデータ取得エラー:', err);
  }
};

// 発注履歴取得
const fetchOrderHistory = async () => {
  try {
    const res = await fetch('/api/purchase-orders');
    if (res.ok) {
      orderHistory.value = await res.json();
    }
  } catch (err) {
    console.error('発注履歴取得エラー:', err);
  }
};

const switchHistoryTab = () => {
  activeMode.value = 'history';
  fetchOrderHistory();
};

// ★ 指摘3の修正：指定仕入先の取扱品目で絞り込み＆品名（五十音順）で昇順ソート
const getFilteredItems = (supplierId) => {
  let list = items.value;

  if (supplierId) {
    // 数値/文字列の型の違いによるスキップを防ぐため String() で統一比較
    const sIdStr = String(supplierId);
    const validItemIds = supplierItems.value
      .filter(si => String(si.supplier_id) === sIdStr)
      .map(si => String(si.item_id));

    if (validItemIds.length > 0) {
      list = items.value.filter(i => validItemIds.includes(String(i.item_id)));
    }
  }

  // ★ 日本語の五十音順（あいうえお順）にソートして返却
  return [...list].sort((a, b) => {
    const nameA = a.item_name || '';
    const nameB = b.item_name || '';
    return nameA.localeCompare(nameB, 'ja');
  });
};

const onMainSupplierChange = () => {
  supplierForm.items.forEach(item => {
    item.supplier_id = supplierForm.supplier_id;
    if (item.item_id !== '__NEW__') {
      const validItems = getFilteredItems(supplierForm.supplier_id);
      if (!validItems.some(i => String(i.item_id) === String(item.item_id))) {
        item.item_id = '';
        item.unit_price = 0;
        item.initial_unit_price = null;
      } else if (item.item_id) {
        onSupplierFormItemChange(item);
      }
    }
  });
};

const onSupplierFormItemChange = (item) => {
  if (item.item_id === '__NEW__') {
    item.unit_price = 0;
    item.initial_unit_price = null;
    return;
  }
  setPriceForSelectedItem(supplierForm.supplier_id, item);
};

const onSiteFormSupplierChange = (item) => {
  if (item.item_id === '__NEW__') return;
  const validItems = getFilteredItems(item.supplier_id);
  if (!validItems.some(i => String(i.item_id) === String(item.item_id))) {
    item.item_id = '';
    item.unit_price = 0;
    item.initial_unit_price = null;
  } else if (item.item_id) {
    onSiteFormItemChange(item);
  }
};

const onSiteFormItemChange = (item) => {
  if (item.item_id === '__NEW__') {
    item.unit_price = 0;
    item.initial_unit_price = null;
    return;
  }
  setPriceForSelectedItem(item.supplier_id, item);
};

const setPriceForSelectedItem = (supplierId, item) => {
  if (!supplierId || !item.item_id) return;
  const target = supplierItems.value.find(
    si => String(si.supplier_id) === String(supplierId) && String(si.item_id) === String(item.item_id)
  );
  if (target && target.latest_purchase_price !== undefined) {
    item.unit_price = Number(target.latest_purchase_price);
    item.initial_unit_price = Number(target.latest_purchase_price);
  } else {
    item.unit_price = 0;
    item.initial_unit_price = 0;
  }
};

const getItemMaker = (itemId) => {
  const found = items.value.find(i => String(i.item_id) === String(itemId));
  return found ? found.maker : '';
};
const getItemName = (itemId) => {
  const found = items.value.find(i => String(i.item_id) === String(itemId));
  return found ? found.item_name : '';
};
const getItemNumber = (itemId) => {
  const found = items.value.find(i => String(i.item_id) === String(itemId));
  return found ? found.item_number : '';
};

const isPriceChanged = (supplierId, item) => {
  return (
    item.item_id !== '__NEW__' &&
    supplierId &&
    item.item_id &&
    item.initial_unit_price !== null &&
    Number(item.unit_price) !== Number(item.initial_unit_price)
  );
};

// 行操作
const addSupplierFormItem = () => {
  const newItem = createEmptyItem();
  newItem.supplier_id = supplierForm.supplier_id;
  supplierForm.items.push(newItem);
};
const removeSupplierFormItem = (idx) => {
  if (supplierForm.items.length > 1) supplierForm.items.splice(idx, 1);
};

const addSiteFormItem = () => {
  const lastIndex = siteForm.items.length - 1;
  if (lastIndex >= 0) {
    const last = siteForm.items[lastIndex];
    siteForm.items.push({
      supplier_id: last.supplier_id,
      item_id: last.item_id,
      custom_maker: last.custom_maker,
      custom_item_name: last.custom_item_name,
      custom_item_number: last.custom_item_number,
      quantity: last.quantity,
      unit_price: last.unit_price,
      initial_unit_price: last.initial_unit_price,
      shipping_fee: last.shipping_fee,
      item_notes: last.item_notes
    });
  } else {
    siteForm.items.push(createEmptyItem());
  }
};
const removeSiteFormItem = (idx) => {
  if (siteForm.items.length > 1) siteForm.items.splice(idx, 1);
};

// 計算関数
const calcTotalAmount = (itemList) => itemList.reduce((s, i) => s + (Number(i.quantity || 0) * Number(i.unit_price || 0)), 0);
const calcTotalShipping = (itemList) => itemList.reduce((s, i) => s + Number(i.shipping_fee || 0), 0);

// 新規品目・改定単価の先行登録処理
const processCustomAndPriceUpdates = async (supplierId, itemList, orderDate) => {
  for (const item of itemList) {
    if (item.item_id === '__NEW__') {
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
      if (!resItem.ok) throw new Error('新規品目登録失敗: ' + (await resItem.text()));
      const createdItem = await resItem.json();

      const resSI = await fetch('/api/supplier-items', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({
          supplier_id: supplierId || item.supplier_id,
          item_id: createdItem.item_id,
          latest_purchase_price: item.unit_price
        })
      });
      if (!resSI.ok) throw new Error('仕入先取扱設定失敗: ' + (await resSI.text()));

      item.item_id = createdItem.item_id;
    }
  }

  const priceUpdates = itemList.filter(item => isPriceChanged(supplierId || item.supplier_id, item));
  for (const item of priceUpdates) {
    await fetch('/api/supplier-items/prices', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify({
        supplier_id: supplierId || item.supplier_id,
        item_id: item.item_id,
        purchase_price: item.unit_price,
        start_date: orderDate
      })
    });
  }
};

// 1. 仕入先起点発注 送信
const submitSupplierOrder = async () => {
  isSubmitting.value = true;
  try {
    await processCustomAndPriceUpdates(supplierForm.supplier_id, supplierForm.items, supplierForm.order_date);

    const payload = {
      order_date: supplierForm.order_date,
      supplier_id: supplierForm.supplier_id,
      employee_id: supplierForm.employee_id,
      site_name: supplierForm.site_name,
      assigned_employee_id: supplierForm.assigned_employee_id,
      notes: supplierForm.notes,
      shipping_fee: calcTotalShipping(supplierForm.items),
      items: supplierForm.items.map(i => ({
        item_id: i.item_id,
        quantity: i.quantity,
        unit_price: i.unit_price,
        shipping_fee: i.shipping_fee,
        item_notes: i.item_notes
      }))
    };

    const res = await fetch('/api/purchase-orders', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify(payload)
    });

    if (res.ok) {
      alert('発注の登録が完了しました。');
      supplierForm.supplier_id = '';
      supplierForm.site_name = '';
      supplierForm.assigned_employee_id = '';
      supplierForm.notes = '';
      supplierForm.items = [createEmptyItem()];
      loadMasterData();
    } else {
      alert('発注登録エラー: ' + (await res.text()));
    }
  } catch (err) {
    alert('エラーが発生しました: ' + err.message);
  } finally {
    isSubmitting.value = false;
  }
};

// 2. 現場起点一括発注 送信
const submitSiteBulkOrder = async () => {
  isSubmitting.value = true;
  try {
    await processCustomAndPriceUpdates(null, siteForm.items, siteForm.order_date);

    const payload = {
      order_date: siteForm.order_date,
      employee_id: siteForm.employee_id,
      site_name: siteForm.site_name,
      assigned_employee_id: siteForm.assigned_employee_id,
      notes: siteForm.notes,
      items: siteForm.items.map(i => ({
        supplier_id: i.supplier_id,
        item_id: i.item_id,
        quantity: i.quantity,
        unit_price: i.unit_price,
        shipping_fee: i.shipping_fee,
        item_notes: i.item_notes
      }))
    };

    const res = await fetch('/api/purchase-orders/bulk', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify(payload)
    });

    if (res.ok) {
      alert('一括発注の登録が完了しました。');
      siteForm.site_name = '';
      siteForm.assigned_employee_id = '';
      siteForm.notes = '';
      siteForm.items = [createEmptyItem()];
      loadMasterData();
    } else {
      alert('発注登録エラー: ' + (await res.text()));
    }
  } catch (err) {
    alert('エラーが発生しました: ' + err.message);
  } finally {
    isSubmitting.value = false;
  }
};

// 明細トグル＆入荷処理
const toggleOrderDetails = async (orderId) => {
  if (expandedOrderId.value === orderId) {
    expandedOrderId.value = null;
    currentOrderDetails.value = null;
    return;
  }
  expandedOrderId.value = orderId;
  loadingDetails.value = true;
  try {
    const res = await fetch(`/api/purchase-orders/${orderId}`);
    if (res.ok) {
      currentOrderDetails.value = await res.json();
    }
  } catch (err) {
    alert('明細取得エラー: ' + err.message);
  } finally {
    loadingDetails.value = false;
  }
};

const receiveItem = async (orderId, orderItemId) => {
  if (!confirm('この品目が入荷されたことを確定しますか？')) return;
  try {
    const res = await fetch(`/api/purchase-orders/${orderId}/items/${orderItemId}/receive`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify({ warehouseID: 'WH-001', employeeID: 'EMP-001' })
    });
    if (res.ok) {
      alert('入荷処理が完了しました');
      toggleOrderDetails(orderId); // 再読み込み
      fetchOrderHistory();
    } else {
      alert('入荷処理エラー: ' + (await res.text()));
    }
  } catch (err) {
    alert('通信エラー: ' + err.message);
  }
};

// ステータス表示ヘルパー
const getStatusText = (status) => {
  switch (status) {
    case 'ORDERED': return '発注済';
    case 'PARTIAL': return '一部入荷';
    case 'RECEIVED': return '入荷完了';
    default: return status || '未処理';
  }
};

const getStatusClass = (status) => {
  switch (status) {
    case 'ORDERED': return 'status-ordered';
    case 'PARTIAL': return 'status-partial';
    case 'RECEIVED': return 'status-received';
    default: return '';
  }
};

const formatDate = (dateStr) => {
  if (!dateStr) return '';
  return dateStr.substring(0, 10);
};

onMounted(() => {
  loadMasterData();
});
</script>

<style scoped>
.purchase-manager { display: flex; flex-direction: column; gap: 20px; }
.description { font-size: 0.88rem; color: #64748b; margin-bottom: 12px; }

/* サブタブ切替ナビ */
.sub-tabs { display: flex; gap: 8px; border-bottom: 2px solid #cbd5e1; margin-bottom: 10px; }
.sub-tabs button {
  padding: 8px 16px; border: none; background: #e2e8f0; color: #475569;
  font-weight: 600; font-size: 0.9rem; cursor: pointer; border-radius: 6px 6px 0 0; transition: all 0.2s;
}
.sub-tabs button.active { background: #2563eb; color: #ffffff; }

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

/* 手動入力フォームスタイル */
.custom-item-inputs { background: #fff7ed; border: 1px dashed #f59e0b; padding: 6px 8px; border-radius: 4px; margin-top: 4px; display: flex; flex-direction: column; gap: 4px; }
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

/* ステータスバッジ */
.status-badge { padding: 3px 8px; border-radius: 12px; font-size: 0.8rem; font-weight: bold; }
.status-ordered { background: #dbeafe; color: #1e40af; }
.status-partial { background: #fef3c7; color: #92400e; }
.status-received { background: #dcfce7; color: #166534; }

.badge-success { color: #15803d; font-weight: bold; font-size: 0.82rem; }
.badge-warning { color: #b45309; font-weight: bold; font-size: 0.82rem; }
.details-row { background-color: #f8fafc; }
.details-container { padding: 12px; }
.sub-table { margin-top: 8px; background: #ffffff; }
.notes-text { font-size: 0.85rem; color: #475569; margin-top: 4px; }
.btn-sm { padding: 4px 8px; font-size: 0.8rem; border-radius: 4px; }
.btn-primary.btn-sm { background: #2563eb; color: white; border: none; cursor: pointer; }
.text-center { text-align: center; }
.p-20 { padding: 20px; }
.p-10 { padding: 10px; }
</style>