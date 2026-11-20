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
              <button class="btn-secondary btn-sm" @click="$emit('toggleDetails', order.order_id)">
                {{ expandedOrderId === order.order_id ? '閉じる' : '現場・明細表示' }}
              </button>
            </td>
          </tr>

          <!-- 三層展開行 -->
          <tr v-if="expandedOrderId === order.order_id" class="details-row">
            <td colspan="7">
              <div v-if="loadingDetails" class="p-10 text-muted">明細読み込み中...</div>
              <div v-else-if="currentOrderDetails" class="details-container">
                <h5>発注ID #{{ currentOrderDetails.order_id }} 現場別明細一覧</h5>
                <p v-if="currentOrderDetails.notes" class="notes-text">全体備考: {{ currentOrderDetails.notes }}</p>

                <div v-for="site in currentOrderDetails.sites" :key="site.order_site_id" class="site-detail-block mt-10">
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
                            @click="$emit('receiveItem', currentOrderDetails.order_id, item.order_item_id)"
                          >
                            入荷確定
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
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
  getStatusText: { type: Function, required: true },
  getStatusClass: { type: Function, required: true },
  formatDate: { type: Function, required: true },
  getSupplierNameById: { type: Function, default: (id) => `ID: ${id}` },
  getEmployeeNameById: { type: Function, default: (id) => `ID: ${id}` }
});

defineEmits(['toggleDetails', 'receiveItem']);
</script>

<style scoped>
.description { font-size: 0.88rem; color: #64748b; margin-bottom: 12px; }
.status-badge { padding: 3px 8px; border-radius: 12px; font-size: 0.8rem; font-weight: bold; }
.status-ordered { background: #dbeafe; color: #1e40af; }
.status-partial { background: #fef3c7; color: #92400e; }
.status-received { background: #dcfce7; color: #166534; }

.badge-success { color: #15803d; font-weight: bold; font-size: 0.82rem; }
.badge-warning { color: #b45309; font-weight: bold; font-size: 0.82rem; }
.details-row { background-color: #f8fafc; }
.details-container { padding: 12px; }
.site-detail-block { background: #ffffff; border: 1px solid #cbd5e1; border-radius: 6px; padding: 10px; }
.site-detail-header { border-bottom: 1px solid #e2e8f0; padding-bottom: 6px; font-size: 0.9rem; }
.sub-table { margin-top: 6px; background: #ffffff; }
.notes-text { font-size: 0.85rem; color: #475569; margin-top: 4px; }
.btn-sm { padding: 4px 8px; font-size: 0.8rem; border-radius: 4px; }
.btn-secondary { background: #e5e7eb; color: #374151; border: none; padding: 6px 12px; border-radius: 4px; cursor: pointer; font-size: 0.85rem; }
.btn-primary.btn-sm { background: #2563eb; color: white; border: none; cursor: pointer; }
.ml-10 { margin-left: 10px; }
.mt-10 { margin-top: 10px; }
.text-center { text-align: center; }
.p-20 { padding: 20px; }
.p-10 { padding: 10px; }
</style>