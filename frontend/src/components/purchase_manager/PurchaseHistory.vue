<template>
  <div class="card">
    <h3>発注履歴・入荷処理</h3>
    <p class="description">登録された発注の確認および入荷処理を行います。</p>

    <table class="data-table">
      <thead>
        <tr>
          <th>発注ID</th>
          <th>発注日</th>
          <th>仕入先名</th>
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
            <td>
              {{ order.supplier_name || order.supplier?.supplier_name || getSupplierNameById(order.supplier_id) }}
            </td>
            <td>
              {{ order.employee_name || order.employee?.employee_name || getEmployeeNameById(order.employee_id) }}
            </td>
            <td>¥{{ order.shipping_fee?.toLocaleString() }}</td>
            <td>
              <span :class="['status-badge', getStatusClass(order.status)]">
                {{ getStatusText(order.status) }}
              </span>
            </td>
            <td>
              <div class="action-buttons">
                <button class="btn-secondary btn-sm" @click="$emit('toggleDetails', order.order_id)">
                  {{ expandedOrderId === order.order_id ? '閉じる' : '現場・明細表示' }}
                </button>
                <button
                  v-if="order.status === 'ORDERED'"
                  class="btn-danger-sm"
                  @click="$emit('cancelOrder', order.order_id)"
                >
                  キャンセル
                </button>
              </div>
            </td>
          </tr>

          <!-- 三層展開行 -->
          <tr v-if="expandedOrderId === order.order_id" class="details-row">
            <td colspan="7">
              <div v-if="loadingDetails" class="p-10 text-muted">明細読み込み中...</div>
              <div v-else-if="editingOrderId === order.order_id && editOrderForm" class="details-container">
                <div class="details-top-bar">
                  <h5>発注ID #{{ editOrderForm.order_id }} 明細編集</h5>
                  <div class="action-buttons">
                    <button class="btn-primary btn-sm" :disabled="isSubmitting" @click="$emit('saveEditedOrder')">
                      {{ isSubmitting ? '保存中...' : '変更を保存' }}
                    </button>
                    <button class="btn-secondary btn-sm" :disabled="isSubmitting" @click="$emit('cancelEditOrder')">
                      編集キャンセル
                    </button>
                  </div>
                </div>

                <div class="edit-header-fields">
                  <label class="edit-field">
                    <span>発注日 *</span>
                    <input type="date" v-model="editOrderForm.order_date" required />
                  </label>
                  <label class="edit-field edit-field-wide">
                    <span>全体備考</span>
                    <textarea v-model="editOrderForm.notes" rows="1" class="input-textarea-sm"></textarea>
                  </label>
                </div>

                <div v-for="(site, siteIdx) in editOrderForm.sites" :key="site.order_site_id || `edit-site-${siteIdx}`" class="site-detail-block mt-10">
                  <div class="site-detail-header edit-site-header">
                    <label class="edit-site-name">
                      <strong>現場名:</strong>
                      <input
                        type="text"
                        v-model="site.site_name"
                        placeholder="（空欄の場合は在庫補充）"
                        class="edit-input"
                      />
                    </label>
                    <span v-if="site.assigned_employee_name" class="ml-10 text-muted">担当: {{ site.assigned_employee_name }}</span>
                  </div>

                  <table class="data-table sub-table">
                    <thead>
                      <tr>
                        <th>明細ID</th>
                        <th>品目（メーカー / 品名 / 型式）</th>
                        <th style="width: 80px;">数量 *</th>
                        <th style="width: 110px;">単価 (円) *</th>
                        <th style="width: 100px;">送料 (円)</th>
                        <th style="width: 100px;">小計</th>
                        <th>明細備考</th>
                        <th style="width: 90px;">状態/操作</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(item, itemIdx) in site.items" :key="item.order_item_id || `new-${siteIdx}-${itemIdx}`">
                        <td>{{ item.order_item_id || '新規' }}</td>
                        <td>
                          <template v-if="item.received_at || item.order_item_id > 0">
                            <div><strong>{{ item.item_name }}</strong></div>
                            <div class="sub-text">{{ item.maker || '-' }} / {{ item.item_number || '-' }}</div>
                          </template>
                          <template v-else>
                            <select v-model="item.item_id" @change="$emit('editItemSelect', item)" class="edit-select">
                              <option value="">品目を選択してください</option>
                              <option v-for="itm in items" :key="itm.item_id" :value="itm.item_id">
                                {{ itm.maker ? `${itm.maker} / ` : '' }}{{ itm.item_name }} ({{ itm.item_number || '型式なし' }})
                              </option>
                            </select>
                          </template>
                        </td>
                        <td>
                          <span v-if="item.received_at">{{ item.quantity }} {{ item.unit || '個' }}</span>
                          <input v-else type="number" min="1" v-model.number="item.quantity" class="edit-input" />
                        </td>
                        <td>
                          <span v-if="item.received_at">¥{{ Number(item.unit_price || 0).toLocaleString() }}</span>
                          <input v-else type="number" min="0" step="any" v-model.number="item.unit_price" class="edit-input" />
                        </td>
                        <td>
                          <span v-if="item.received_at">¥{{ Number(item.shipping_fee || 0).toLocaleString() }}</span>
                          <input v-else type="number" min="0" step="any" v-model.number="item.shipping_fee" class="edit-input" />
                        </td>
                        <td>¥{{ (Number(item.quantity || 0) * Number(item.unit_price || 0)).toLocaleString() }}</td>
                        <td>
                          <input type="text" v-model="item.item_notes" placeholder="備考" class="edit-input" />
                        </td>
                        <td>
                          <span v-if="item.received_at" class="badge-success">入荷済</span>
                          <button
                            v-else
                            type="button"
                            class="btn-danger-sm"
                            @click="$emit('removeEditSiteItem', siteIdx, itemIdx)"
                          >
                            削除
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                  <div class="mt-10">
                    <button type="button" class="btn-secondary btn-sm" @click="$emit('addEditSiteItem', siteIdx)">
                      + 明細を追加
                    </button>
                  </div>
                </div>

                <div class="order-totals-bar mt-10">
                  <span>品目合計: <strong>¥{{ calcOrderItemsTotal(editOrderForm).toLocaleString() }}</strong></span>
                  <span>送料合計: <strong>¥{{ calcOrderShippingTotal(editOrderForm).toLocaleString() }}</strong></span>
                  <span class="grand-total">総合計: <strong>¥{{ (calcOrderItemsTotal(editOrderForm) + calcOrderShippingTotal(editOrderForm)).toLocaleString() }}</strong></span>
                </div>
              </div>

              <div v-else-if="currentOrderDetails" class="details-container">
                <div class="details-top-bar">
                  <h5>発注ID #{{ currentOrderDetails.order_id }} 現場別明細一覧</h5>
                  <div class="action-buttons">
                    <button
                      v-if="currentOrderDetails.status !== 'CANCELLED' && currentOrderDetails.status !== 'RECEIVED'"
                      class="btn-primary btn-sm"
                      @click="$emit('startEditOrder', currentOrderDetails)"
                    >
                      明細編集
                    </button>
                    <button
                      v-if="currentOrderDetails.status === 'ORDERED'"
                      class="btn-danger-sm"
                      @click="$emit('cancelOrder', currentOrderDetails.order_id)"
                    >
                      発注キャンセル
                    </button>
                  </div>
                </div>
                <p v-if="currentOrderDetails.notes" class="notes-text">全体備考: {{ currentOrderDetails.notes }}</p>

                <div v-for="site in currentOrderDetails.sites" :key="site.order_site_id || 'unassigned'" class="site-detail-block mt-10">
                  <div class="site-detail-header">
                    <strong>現場名: {{ site.site_name || '（現場指定なし）' }}</strong>
                    <span v-if="site.assigned_employee_name" class="ml-10 text-muted">担当: {{ site.assigned_employee_name }}</span>
                  </div>

                  <table class="data-table sub-table">
                    <thead>
                      <tr>
                        <th>明細ID</th>
                        <th>メーカー</th>
                        <th>品名</th>
                        <th>型式</th>
                        <th>数量</th>
                        <th>単価</th>
                        <th>小計</th>
                        <th>送料</th>
                        <th>明細備考</th>
                        <th>入荷状態</th>
                        <th>操作</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="item in site.items" :key="item.order_item_id">
                        <td>{{ item.order_item_id }}</td>
                        <td>{{ item.maker || '-' }}</td>
                        <td><strong>{{ item.item_name }}</strong></td>
                        <td>{{ item.item_number || '-' }}</td>
                        <td>{{ item.quantity }} {{ item.unit || '個' }}</td>
                        <td>¥{{ Number(item.unit_price || 0).toLocaleString() }}</td>
                        <td>¥{{ (Number(item.quantity || 0) * Number(item.unit_price || 0)).toLocaleString() }}</td>
                        <td>¥{{ Number(item.shipping_fee || 0).toLocaleString() }}</td>
                        <td>{{ item.item_notes || '-' }}</td>
                        <td>
                          <span v-if="item.received_at" class="badge-success">
                            入荷済 ({{ formatDate(item.received_at) }})
                          </span>
                          <span v-else-if="currentOrderDetails.status === 'CANCELLED'" class="badge-cancelled">
                            キャンセル済
                          </span>
                          <span v-else class="badge-warning">未入荷</span>
                        </td>
                        <td>
                          <button
                            v-if="!item.received_at && currentOrderDetails.status !== 'CANCELLED'"
                            class="btn-primary btn-sm"
                            @click="$emit('receiveItem', currentOrderDetails.order_id, item.order_item_id)"
                          >
                            入荷確定
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <div class="order-totals-bar mt-10">
                  <span>品目合計: <strong>¥{{ calcOrderItemsTotal(currentOrderDetails).toLocaleString() }}</strong></span>
                  <span>送料合計: <strong>¥{{ calcOrderShippingTotal(currentOrderDetails).toLocaleString() }}</strong></span>
                  <span class="grand-total">総合計: <strong>¥{{ (calcOrderItemsTotal(currentOrderDetails) + calcOrderShippingTotal(currentOrderDetails)).toLocaleString() }}</strong></span>
                </div>
              </div>
            </td>
          </tr>
        </template>
        <tr v-if="orderHistory.length === 0">
          <td colspan="7" class="text-center p-20 text-muted">発注履歴が存在しません。</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
defineProps({
  orderHistory: { type: Array, default: () => [] },
  expandedOrderId: { type: Number, default: null },
  currentOrderDetails: { type: Object, default: null },
  loadingDetails: { type: Boolean, default: false },
  editingOrderId: { type: Number, default: null },
  editOrderForm: { type: Object, default: null },
  items: { type: Array, default: () => [] },
  isSubmitting: { type: Boolean, default: false },
  getStatusText: { type: Function, required: true },
  getStatusClass: { type: Function, required: true },
  formatDate: { type: Function, required: true },
  getSupplierNameById: { type: Function, default: (id) => `ID: ${id}` },
  getEmployeeNameById: { type: Function, default: (id) => `ID: ${id}` }
});

defineEmits([
  'toggleDetails',
  'receiveItem',
  'cancelOrder',
  'startEditOrder',
  'cancelEditOrder',
  'addEditSiteItem',
  'removeEditSiteItem',
  'editItemSelect',
  'saveEditedOrder'
]);

const calcOrderItemsTotal = (order) => {
  if (!order?.sites) return 0;
  return order.sites.reduce((sum, site) => {
    const siteSum = (site.items || []).reduce(
      (s, it) => s + Number(it.quantity || 0) * Number(it.unit_price || 0),
      0
    );
    return sum + siteSum;
  }, 0);
};

const calcOrderShippingTotal = (order) => {
  if (!order?.sites) return 0;
  return order.sites.reduce((sum, site) => {
    const siteShip = (site.items || []).reduce(
      (s, it) => s + Number(it.shipping_fee || 0),
      0
    );
    return sum + siteShip;
  }, 0);
};
</script>

<style scoped>
.description { font-size: 0.88rem; color: #64748b; margin-bottom: 12px; }
.status-badge { padding: 3px 8px; border-radius: 12px; font-size: 0.8rem; font-weight: bold; }
.status-ordered { background: #dbeafe; color: #1e40af; }
.status-partial { background: #fef3c7; color: #92400e; }
.status-received { background: #dcfce7; color: #166534; }
.status-cancelled { background: #f1f5f9; color: #64748b; }

.badge-success { color: #15803d; font-weight: bold; font-size: 0.82rem; }
.badge-warning { color: #b45309; font-weight: bold; font-size: 0.82rem; }
.badge-cancelled { color: #64748b; font-weight: bold; font-size: 0.82rem; }
.details-row { background-color: #f8fafc; }
.details-container { padding: 12px; }
.details-top-bar { display: flex; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 6px; }
.action-buttons { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; }
.site-detail-block { background: #ffffff; border: 1px solid #cbd5e1; border-radius: 6px; padding: 10px; }
.site-detail-header { border-bottom: 1px solid #e2e8f0; padding-bottom: 6px; font-size: 0.9rem; }
.edit-site-header { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.edit-site-name { display: flex; align-items: center; gap: 8px; flex: 1; min-width: 240px; }
.edit-header-fields { display: flex; gap: 12px; flex-wrap: wrap; margin: 8px 0; }
.edit-field { display: flex; flex-direction: column; gap: 4px; font-size: 0.85rem; }
.edit-field-wide { flex: 1; min-width: 260px; }
.edit-field input, .edit-field textarea, .edit-input, .edit-select {
  padding: 4px 6px; border: 1px solid #cbd5e1; border-radius: 4px; font-size: 0.85rem; box-sizing: border-box;
}
.edit-input, .edit-select { width: 100%; }
.sub-text { color: #64748b; font-size: 0.78rem; }
.sub-table { margin-top: 6px; background: #ffffff; }
.notes-text { font-size: 0.85rem; color: #475569; margin-top: 4px; }
.order-totals-bar {
  display: flex; justify-content: flex-end; gap: 20px; align-items: center;
  padding: 8px 12px; background: #ffffff; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 0.9rem;
}
.grand-total { color: #2563eb; font-size: 1rem; }
.btn-sm { padding: 4px 8px; font-size: 0.8rem; border-radius: 4px; }
.btn-secondary { background: #e5e7eb; color: #374151; border: none; padding: 6px 12px; border-radius: 4px; cursor: pointer; font-size: 0.85rem; }
.btn-primary.btn-sm { background: #2563eb; color: white; border: none; cursor: pointer; }
.btn-danger-sm { background: #ef4444; color: white; border: none; padding: 4px 8px; border-radius: 4px; cursor: pointer; font-size: 0.8rem; }
.ml-10 { margin-left: 10px; }
.mt-10 { margin-top: 10px; }
.text-center { text-align: center; }
.p-20 { padding: 20px; }
.p-10 { padding: 10px; }
</style>