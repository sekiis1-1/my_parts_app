<template>
  <div class="purchase-manager">
    <h2>発注・入荷管理</h2>

    <!-- モード切り替えサブタブ -->
    <div class="sub-tabs">
      <button
        :class="{ active: activeMode === 'supplier_based' }"
        @click="activeMode = 'supplier_based'"
      >
        仕入先起点で発注（現場別三層対応）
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
    <!-- 1. 仕入先起点で発注（三層構造 ＋ 3段階連動入力）  -->
    <!-- =================================================== -->
    <div v-if="activeMode === 'supplier_based'" class="card">
      <h3>仕入先指定発注</h3>
      <p class="description">特定の仕入先に対して、現場別にまとめた資材を発注します。</p>

      <form @submit.prevent="submitSupplierOrder" class="form-container">
        <!-- 1層目: ヘッダー基本情報 -->
        <div class="form-row">
          <div class="form-group">
            <span class="field-label">発注日 *</span>
            <input type="date" v-model="supplierForm.order_date" required />
          </div>

          <!-- 発注登録者（あいまい検索付きドロップダウン） -->
          <div class="form-group searchable-select-container">
            <span class="field-label">発注登録者 (自社) *</span>
            <div class="searchable-select-box" @click.stop>
              <input
                type="text"
                v-model="employeeSearchQuery"
                @focus="showEmployeeDropdown = true"
                @input="showEmployeeDropdown = true"
                placeholder="クリックして選択/検索..."
                class="input-search"
                autocomplete="off"
                required
              />
              <ul v-if="showEmployeeDropdown && filteredEmployees.length > 0" class="dropdown-list">
                <li
                  v-for="e in filteredEmployees"
                  :key="e.employee_id"
                  @click.stop="selectEmployee('supplierForm', null, e)"
                  class="dropdown-item"
                >
                  {{ e.employee_name }} <span class="sub-text">({{ e.employee_id }})</span>
                </li>
              </ul>
            </div>
          </div>

          <!-- 仕入先（あいまい検索付き ＋ 新規登録対応） -->
          <div class="form-group searchable-select-container">
            <span class="field-label">仕入先 *</span>
            <div class="searchable-select-box" @click.stop>
              <input
                type="text"
                v-model="supplierSearchQuery"
                @focus="showSupplierDropdown = true"
                @input="showSupplierDropdown = true"
                placeholder="クリックして選択/検索..."
                class="input-search"
                autocomplete="off"
                required
              />
              <ul v-if="showSupplierDropdown" class="dropdown-list">
                <li
                  v-for="s in filteredSuppliers"
                  :key="s.supplier_id"
                  @click.stop="selectSupplier(s)"
                  class="dropdown-item"
                >
                  {{ s.supplier_name }}
                </li>
                <li @click.stop="selectNewSupplier" class="dropdown-item option-new">
                  + 新規仕入先を登録する
                </li>
              </ul>
            </div>
            <input
              v-if="supplierForm.supplier_id === '__NEW__'"
              type="text"
              v-model="supplierForm.custom_supplier_name"
              placeholder="新しい仕入先名を入力"
              class="mt-4 input-search"
              required
            />
          </div>
        </div>

        <div class="form-row">
          <div class="form-group full-width">
            <span class="field-label">全体備考</span>
            <input type="text" v-model="supplierForm.notes" placeholder="納入に関する伝達事項など" />
          </div>
        </div>

        <!-- 2層目: 現場グループコンテナ -->
        <div class="sites-container mt-10">
          <h4>2. 納入現場・発注明細</h4>

          <div v-for="(site, siteIdx) in supplierForm.sites" :key="siteIdx" class="site-card">
            <div class="site-header">
              <span class="site-title">現場グループ #{{ siteIdx + 1 }}</span>
              <button
                type="button"
                class="btn-danger-sm"
                @click="removeSupplierSite(siteIdx)"
                :disabled="supplierForm.sites.length === 1"
              >
                現場を削除
              </button>
            </div>

            <div class="form-row">
              <div class="form-group">
                <span class="field-label">現場名 (任意)</span>
                <input type="text" v-model="site.site_name" placeholder="例: ○○ビル改修現場（※空欄の場合は在庫補充）" />
              </div>

              <!-- 現場担当者（あいまい検索付きドロップダウン） -->
              <div class="form-group searchable-select-container">
                <span class="field-label">現場担当者 (任意)</span>
                <div class="searchable-select-box" @click.stop>
                  <input
                    type="text"
                    v-model="site.employee_search_query"
                    @focus="site.show_dropdown = true"
                    @input="site.show_dropdown = true"
                    placeholder="クリックして選択/検索..."
                    class="input-search"
                    autocomplete="off"
                  />
                  <ul v-if="site.show_dropdown && getFilteredEmployees(site.employee_search_query).length > 0" class="dropdown-list">
                    <li
                      v-for="e in getFilteredEmployees(site.employee_search_query)"
                      :key="e.employee_id"
                      @click.stop="selectSiteEmployee(site, e)"
                      class="dropdown-item"
                    >
                      {{ e.employee_name }} <span class="sub-text">({{ e.employee_id }})</span>
                    </li>
                  </ul>
                </div>
              </div>
            </div>

            <!-- 3層目: 現場内の明細テーブル -->
            <div class="table-section mt-10">
              <table class="data-table">
                <thead>
                  <tr>
                    <th style="width: 18%;">メーカー *</th>
                    <th style="width: 20%;">品名 *</th>
                    <th style="width: 20%;">型式 / メーカー品番 *</th>
                    <th style="width: 8%;">数量 *</th>
                    <th style="width: 11%;">単価 (円)</th>
                    <th style="width: 9%;">送料 (円)</th>
                    <th style="width: 9%;">明細備考</th>
                    <th style="width: 5%;">操作</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(item, itemIdx) in site.items" :key="itemIdx">
                    <!-- 1段階目: メーカー -->
                    <td>
                      <select
                        v-model="item.selected_maker"
                        @change="onMakerChange(item)"
                        :disabled="!supplierForm.supplier_id"
                        required
                      >
                        <option value="">
                          {{ supplierForm.supplier_id ? 'メーカー選択' : '仕入先未選択' }}
                        </option>
                        <option value="__NEW__" class="option-new">+ 新規メーカー入力</option>
                        <option
                          v-for="m in getFilteredMakers(supplierForm.supplier_id)"
                          :key="m"
                          :value="m"
                        >
                          {{ m }}
                        </option>
                      </select>
                      <input
                        v-if="item.selected_maker === '__NEW__'"
                        type="text"
                        v-model="item.custom_maker"
                        placeholder="メーカー名を入力"
                        class="mt-4"
                        required
                      />
                    </td>

                    <!-- 2段階目: 品名 (supplier_idを引数に追加) -->
                    <td>
                      <select
                        v-if="item.selected_maker !== '__NEW__'"
                        v-model="item.selected_item_name"
                        @change="onItemNameChange(supplierForm.supplier_id, item)"
                        :disabled="!item.selected_maker"
                        required
                      >
                        <option value="">品名選択</option>
                        <option value="__NEW__" class="option-new">+ 新規品名入力</option>
                        <option
                          v-for="name in getFilteredItemNames(supplierForm.supplier_id, item.selected_maker)"
                          :key="name"
                          :value="name"
                        >
                          {{ name }}
                        </option>
                      </select>
                      <input
                        v-if="item.selected_maker === '__NEW__' || item.selected_item_name === '__NEW__'"
                        type="text"
                        v-model="item.custom_item_name"
                        placeholder="品名を入力"
                        class="mt-4"
                        required
                      />
                    </td>

                    <!-- 3段階目: 型式 / 品番 -->
                    <td>
                      <select
                        v-if="item.selected_maker !== '__NEW__' && item.selected_item_name !== '__NEW__'"
                        v-model="item.item_id"
                        @change="onItemNumberChange(supplierForm.supplier_id, item)"
                        :disabled="!item.selected_item_name"
                        required
                      >
                        <option value="">型式/品番選択</option>
                        <option value="__NEW__" class="option-new">+ 新規型式入力</option>
                        <option
                          v-for="itm in getFilteredItemNumbers(supplierForm.supplier_id, item.selected_maker, item.selected_item_name)"
                          :key="itm.item_id"
                          :value="itm.item_id"
                        >
                          {{ itm.item_number || '（型式指定なし）' }}
                        </option>
                      </select>
                      <input
                        v-if="item.selected_maker === '__NEW__' || item.selected_item_name === '__NEW__' || item.item_id === '__NEW__'"
                        type="text"
                        v-model="item.custom_item_number"
                        placeholder="型式/品番を入力"
                        class="mt-4"
                        required
                      />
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
                        @click="removeSupplierSiteItem(siteIdx, itemIdx)"
                        :disabled="site.items.length === 1"
                      >
                        削除
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>

              <div class="table-actions">
                <button type="button" class="btn-secondary-sm" @click="addSupplierSiteItem(siteIdx)">+ 明細行を追加</button>
              </div>
            </div>
          </div>

          <button type="button" class="btn-secondary mt-10" @click="addSupplierSite">+ 現場グループを追加</button>
        </div>

        <div class="summary-footer">
          <div class="total-display">
            <span>品目小計: <strong>¥{{ calcAllSupplierAmount().toLocaleString() }}</strong></span>
            <span>送料合計: <strong>¥{{ calcAllSupplierShipping().toLocaleString() }}</strong></span>
            <span class="grand-total">総合計: <strong>¥{{ (calcAllSupplierAmount() + calcAllSupplierShipping()).toLocaleString() }}</strong></span>
          </div>
          <button type="submit" class="btn-primary" :disabled="isSubmitting || !supplierForm.supplier_id">
            {{ isSubmitting ? '登録中...' : '発注を発行' }}
          </button>
        </div>
      </form>
    </div>

    <!-- =================================================== -->
    <!-- 2. 現場起点で一括発注                              -->
    <!-- =================================================== -->
    <div v-if="activeMode === 'site_based'" class="card">
      <h3>現場起点 一括発注登録</h3>
      <p class="description">複数仕入先の資材を一度に入力し、仕入先ごとに自動分割して発注を発行します。</p>

      <form @submit.prevent="submitSiteBulkOrder" class="form-container">
        <div class="form-row">
          <div class="form-group">
            <span class="field-label">発注日 *</span>
            <input type="date" v-model="siteForm.order_date" required />
          </div>

          <!-- 現場起点の発注登録者（あいまい検索付き） -->
          <div class="form-group searchable-select-container">
            <span class="field-label">発注登録者 (自社) *</span>
            <div class="searchable-select-box" @click.stop>
              <input
                type="text"
                v-model="employeeSearchQuery"
                @focus="showEmployeeDropdown = true"
                @input="showEmployeeDropdown = true"
                placeholder="クリックして選択/検索..."
                class="input-search"
                autocomplete="off"
                required
              />
              <ul v-if="showEmployeeDropdown && filteredEmployees.length > 0" class="dropdown-list">
                <li
                  v-for="e in filteredEmployees"
                  :key="e.employee_id"
                  @click.stop="selectEmployee('siteForm', null, e)"
                  class="dropdown-item"
                >
                  {{ e.employee_name }} <span class="sub-text">({{ e.employee_id }})</span>
                </li>
              </ul>
            </div>
          </div>

          <div class="form-group">
            <span class="field-label">現場名 *</span>
            <input type="text" v-model="siteForm.site_name" placeholder="例: ○○ビル改修工事現場" required />
          </div>

          <!-- 現場起点の現場担当者（あいまい検索付き） -->
          <div class="form-group searchable-select-container">
            <span class="field-label">現場担当者</span>
            <div class="searchable-select-box" @click.stop>
              <input
                type="text"
                v-model="siteForm.assigned_employee_query"
                @focus="siteForm.show_assigned_dropdown = true"
                @input="siteForm.show_assigned_dropdown = true"
                placeholder="クリックして選択/検索..."
                class="input-search"
                autocomplete="off"
              />
              <ul v-if="siteForm.show_assigned_dropdown && getFilteredEmployees(siteForm.assigned_employee_query).length > 0" class="dropdown-list">
                <li
                  v-for="e in getFilteredEmployees(siteForm.assigned_employee_query)"
                  :key="e.employee_id"
                  @click.stop="selectAssignedEmployeeForSiteForm(e)"
                  class="dropdown-item"
                >
                  {{ e.employee_name }} <span class="sub-text">({{ e.employee_id }})</span>
                </li>
              </ul>
            </div>
          </div>
        </div>

        <div class="form-row">
          <div class="form-group full-width">
            <span class="field-label">全体備考</span>
            <input type="text" v-model="siteForm.notes" placeholder="現場全体に関する申し送り事項" />
          </div>
        </div>

        <div class="table-section">
          <h4>発注明細（仕入先・メーカー・品名・型式指定）</h4>
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 15%;">仕入先 *</th>
                <th style="width: 15%;">メーカー *</th>
                <th style="width: 18%;">品名 *</th>
                <th style="width: 18%;">型式 / メーカー品番 *</th>
                <th style="width: 7%;">数量 *</th>
                <th style="width: 10%;">単価 (円)</th>
                <th style="width: 7%;">送料 (円)</th>
                <th style="width: 6%;">明細備考</th>
                <th style="width: 4%;">操作</th>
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

                <!-- 1段階目: メーカー -->
                <td>
                  <select
                    v-model="item.selected_maker"
                    @change="onMakerChange(item)"
                    :disabled="!item.supplier_id"
                    required
                  >
                    <option value="">メーカー選択</option>
                    <option value="__NEW__" class="option-new">+ 新規メーカー入力</option>
                    <option
                      v-for="m in getFilteredMakers(item.supplier_id)"
                      :key="m"
                      :value="m"
                    >
                      {{ m }}
                    </option>
                  </select>
                  <input
                    v-if="item.selected_maker === '__NEW__'"
                    type="text"
                    v-model="item.custom_maker"
                    placeholder="メーカー名"
                    class="mt-4"
                    required
                  />
                </td>

                <!-- 2段階目: 品名 (item.supplier_idを引数に追加) -->
                <td>
                  <select
                    v-if="item.selected_maker !== '__NEW__'"
                    v-model="item.selected_item_name"
                    @change="onItemNameChange(item.supplier_id, item)"
                    :disabled="!item.selected_maker"
                    required
                  >
                    <option value="">品名選択</option>
                    <option value="__NEW__" class="option-new">+ 新規品名入力</option>
                    <option
                      v-for="name in getFilteredItemNames(item.supplier_id, item.selected_maker)"
                      :key="name"
                      :value="name"
                    >
                      {{ name }}
                    </option>
                  </select>
                  <input
                    v-if="item.selected_maker === '__NEW__' || item.selected_item_name === '__NEW__'"
                    type="text"
                    v-model="item.custom_item_name"
                    placeholder="品名"
                    class="mt-4"
                    required
                  />
                </td>

                <!-- 3段階目: 型式 / 品番 -->
                <td>
                  <select
                    v-if="item.selected_maker !== '__NEW__' && item.selected_item_name !== '__NEW__'"
                    v-model="item.item_id"
                    @change="onItemNumberChange(item.supplier_id, item)"
                    :disabled="!item.selected_item_name"
                    required
                  >
                    <option value="">型式/品番選択</option>
                    <option value="__NEW__" class="option-new">+ 新規型式入力</option>
                    <option
                      v-for="itm in getFilteredItemNumbers(item.supplier_id, item.selected_maker, item.selected_item_name)"
                      :key="itm.item_id"
                      :value="itm.item_id"
                    >
                      {{ itm.item_number || '（型式指定なし）' }}
                    </option>
                  </select>
                  <input
                    v-if="item.selected_maker === '__NEW__' || item.selected_item_name === '__NEW__' || item.item_id === '__NEW__'"
                    type="text"
                    v-model="item.custom_item_number"
                    placeholder="型式/品番"
                    class="mt-4"
                    required
                  />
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
    <!-- 3. 発注履歴・入荷確認                              -->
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
              <td>{{ order.employee?.employee_name || order.employee_name || `ID: ${order.employee_id}` }}</td>
              <td>¥{{ order.shipping_fee?.toLocaleString() }}</td>
              <td>
                <span :class="['status-badge', getStatusClass(order.status)]">
                  {{ getStatusText(order.status) }}
                </span>
              </td>
              <td>
                <button class="btn-secondary btn-sm" @click="toggleOrderDetails(order.order_id)">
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
                              @click="receiveItem(currentOrderDetails.order_id, item.order_item_id)"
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
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue';
import { fetchEmployees, fetchSuppliers, fetchItems } from '../api.js';

const activeMode = ref('supplier_based');

const employees = ref([]);
const suppliers = ref([]);
const items = ref([]);
const supplierItems = ref([]);
const orderHistory = ref([]);
const isSubmitting = ref(false);

// 検索付きドロップダウン用のステート
const employeeSearchQuery = ref('');
const showEmployeeDropdown = ref(false);
const supplierSearchQuery = ref('');
const showSupplierDropdown = ref(false);

const expandedOrderId = ref(null);
const currentOrderDetails = ref(null);
const loadingDetails = ref(false);

const createEmptyItem = () => ({
  supplier_id: '',
  selected_maker: '',
  selected_item_name: '',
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

const createEmptySite = () => ({
  site_name: '',
  assigned_employee_id: '',
  employee_search_query: '',
  show_dropdown: false,
  items: [createEmptyItem()]
});

// 1. 仕入先起点フォーム
const supplierForm = reactive({
  order_date: new Date().toISOString().substring(0, 10),
  employee_id: '',
  supplier_id: '',
  custom_supplier_name: '',
  notes: '',
  sites: [createEmptySite()]
});

// 2. 現場起点フォーム
const siteForm = reactive({
  order_date: new Date().toISOString().substring(0, 10),
  employee_id: '',
  site_name: '',
  assigned_employee_id: '',
  assigned_employee_query: '',
  show_assigned_dropdown: false,
  notes: '',
  items: [createEmptyItem()]
});

const itemPrices = ref([]); // ★ 単価履歴マスタ (item_prices) 保持用変数

// 画面初期化 ＆ クリック時に各ドロップダウンを閉じるグローバルリスナー
onMounted(() => {
  loadMasterData();
  window.addEventListener('click', () => {
    showEmployeeDropdown.value = false;
    showSupplierDropdown.value = false;
    siteForm.show_assigned_dropdown = false;
    supplierForm.sites.forEach(s => s.show_dropdown = false);
  });
});

// マスタデータ読み込み
const loadMasterData = async () => {
  try {
    employees.value = await fetchEmployees();
    suppliers.value = await fetchSuppliers();
    items.value = await fetchItems();

    const resSI = await fetch('/api/supplier-items');
    if (resSI.ok) supplierItems.value = await resSI.json();

    // ★ 追加: 単価履歴データ (/api/supplier-items/prices) を取得
    const resIP = await fetch('/api/supplier-items/prices');
    if (resIP.ok) itemPrices.value = await resIP.json();
  } catch (err) {
    console.error('マスタデータ取得エラー:', err);
  }
};

const fetchOrderHistory = async () => {
  try {
    const res = await fetch('/api/purchase-orders');
    if (res.ok) orderHistory.value = await res.json();
  } catch (err) {
    console.error('発注履歴取得エラー:', err);
  }
};

const switchHistoryTab = () => {
  activeMode.value = 'history';
  fetchOrderHistory();
};

// --- あいまい検索用のフィルター computed ---
const filteredEmployees = computed(() => {
  const q = employeeSearchQuery.value.trim().toLowerCase();
  if (!q) return employees.value;
  return employees.value.filter(e => e.employee_name.toLowerCase().includes(q) || e.employee_id.toLowerCase().includes(q));
});

const getFilteredEmployees = (query) => {
  const q = (query || '').trim().toLowerCase();
  if (!q) return employees.value;
  return employees.value.filter(e => e.employee_name.toLowerCase().includes(q) || e.employee_id.toLowerCase().includes(q));
};

const filteredSuppliers = computed(() => {
  const q = supplierSearchQuery.value.trim().toLowerCase();
  if (!q) return suppliers.value;
  return suppliers.value.filter(s => s.supplier_name.toLowerCase().includes(q));
});

// --- 選択イベントハンドラ ---
const selectEmployee = (formType, siteObj, emp) => {
  if (formType === 'supplierForm' || formType === 'siteForm') {
    if (formType === 'supplierForm') supplierForm.employee_id = emp.employee_id;
    if (formType === 'siteForm') siteForm.employee_id = emp.employee_id;
    employeeSearchQuery.value = emp.employee_name;
    showEmployeeDropdown.value = false;
  }
};

const selectSiteEmployee = (site, emp) => {
  site.assigned_employee_id = emp.employee_id;
  site.employee_search_query = emp.employee_name;
  site.show_dropdown = false;
};

const selectAssignedEmployeeForSiteForm = (emp) => {
  siteForm.assigned_employee_id = emp.employee_id;
  siteForm.assigned_employee_query = emp.employee_name;
  siteForm.show_assigned_dropdown = false;
};

const selectSupplier = (sup) => {
  supplierForm.supplier_id = sup.supplier_id;
  supplierForm.custom_supplier_name = '';
  supplierSearchQuery.value = sup.supplier_name;
  showSupplierDropdown.value = false;
  onMainSupplierChange();
};

const selectNewSupplier = () => {
  supplierForm.supplier_id = '__NEW__';
  supplierSearchQuery.value = '+ 新規仕入先を登録';
  showSupplierDropdown.value = false;
};

// 既存の品目・メーカー連動ロジック
const getFilteredItems = (supplierId) => {
  let list = items.value;
  if (supplierId) {
    const sIdStr = String(supplierId);
    const validItemIds = supplierItems.value
      .filter(si => String(si.supplier_id) === sIdStr)
      .map(si => String(si.item_id));

    if (validItemIds.length > 0) {
      list = items.value.filter(i => validItemIds.includes(String(i.item_id)));
    }
  }
  return list;
};

// 1. メーカー一覧の抽出（重複除去・五十音順）
const getFilteredMakers = (supplierId) => {
  const validItems = getFilteredItems(supplierId);
  const makers = validItems.map(i => i.maker).filter(m => m && m.trim() !== '');
  return [...new Set(makers)].sort((a, b) => a.localeCompare(b, 'ja'));
};

// 2. 選択メーカーに紐づく品名一覧の抽出（重複除去・五十音順）
const getFilteredItemNames = (supplierId, maker) => {
  if (!maker || maker === '__NEW__') return [];
  const validItems = getFilteredItems(supplierId);
  const names = validItems
    .filter(i => String(i.maker) === String(maker))
    .map(i => i.item_name)
    .filter(n => n && n.trim() !== '');
  return [...new Set(names)].sort((a, b) => a.localeCompare(b, 'ja'));
};

// 3. 選択「メーカー＋品名」に紐づく型式/品番（および ItemID）一覧
const getFilteredItemNumbers = (supplierId, maker, itemName) => {
  if (!maker || maker === '__NEW__' || !itemName || itemName === '__NEW__') return [];
  const validItems = getFilteredItems(supplierId);
  return validItems.filter(
    i => String(i.maker) === String(maker) && String(i.item_name) === String(itemName)
  );
};

// 連動ハンドラ
const onMainSupplierChange = () => {
  supplierForm.sites.forEach(site => {
    site.items.forEach(item => {
      item.supplier_id = supplierForm.supplier_id;
      item.selected_maker = '';
      item.selected_item_name = '';
      item.item_id = '';
      item.unit_price = 0;
      item.initial_unit_price = null;
    });
  });
};

const onMakerChange = (item) => {
  item.selected_item_name = '';
  item.item_id = '';
  item.unit_price = 0;
  item.initial_unit_price = null;
};

// 【重要修正】品名変更時に型式が1つだけの場合は自動選択して単価も代入
const onItemNameChange = (supplierId, item) => {
  item.item_id = '';
  item.unit_price = 0;
  item.initial_unit_price = null;

  if (!item.selected_maker || !item.selected_item_name || item.selected_item_name === '__NEW__') {
    return;
  }

  const candidates = getFilteredItemNumbers(supplierId, item.selected_maker, item.selected_item_name);

  // 型式候補が1つだけなら自動選択して単価をセット
  if (candidates.length === 1) {
    item.item_id = candidates[0].item_id;
    setPriceForSelectedItem(supplierId, item);
  }
};

const onSiteFormSupplierChange = (item) => {
  item.selected_maker = '';
  item.selected_item_name = '';
  item.item_id = '';
  item.unit_price = 0;
  item.initial_unit_price = null;
};

// 単価履歴の中から適用開始日・ID・更新日時が最も新しいレコードを抽出するソートヘルパー関数
const sortPricesByLatest = (priceList) => {
  return priceList.sort((a, b) => {
    const dateA = new Date(a.start_date || a.StartDate || 0).getTime();
    const dateB = new Date(b.start_date || b.StartDate || 0).getTime();

    // 1. 適用開始日 (start_date) の降順比較
    if (dateB !== dateA) return dateB - dateA;

    // 2. start_date が同日の場合、price_id の降順比較 (IDが大きい=後から登録された)
    const idA = Number(a.price_id || a.PriceID || 0);
    const idB = Number(b.price_id || b.PriceID || 0);
    if (idB !== idA) return idB - idA;

    // 3. 作成・更新日時の降順比較
    const timeA = new Date(a.updated_at || a.created_at || 0).getTime();
    const timeB = new Date(b.updated_at || b.created_at || 0).getTime();
    return timeB - timeA;
  });
};

// 選択された品番に紐づく仕入単価 (item_prices.purchase_price) を自動代入する非同期関数
const setPriceForSelectedItem = async (supplierId, item) => {
  if (!item.item_id || item.item_id === '__NEW__') {
    item.unit_price = 0;
    item.initial_unit_price = null;
    return;
  }

  const itemIdStr = String(item.item_id);
  const supplierIdStr = supplierId ? String(supplierId) : '';
  let foundPrice = 0;

  // 【Step 1】 item_prices (単価履歴データ) から指定仕入先 ＋ 品目IDで検索
  if (supplierIdStr && itemPrices.value.length > 0) {
    const matched = itemPrices.value.filter(
      p => String(p.supplier_id || p.SupplierID) === supplierIdStr && 
           String(p.item_id || p.ItemID) === itemIdStr
    );
    if (matched.length > 0) {
      sortPricesByLatest(matched);
      foundPrice = Number(matched[0].purchase_price ?? matched[0].PurchasePrice ?? 0);
    }
  }

  // 【Step 2】 指定仕入先で単価履歴がない場合、他仕入先の item_prices から検索
  if (foundPrice === 0 && itemPrices.value.length > 0) {
    const anyMatched = itemPrices.value.filter(p => String(p.item_id || p.ItemID) === itemIdStr);
    if (anyMatched.length > 0) {
      sortPricesByLatest(anyMatched);
      foundPrice = Number(anyMatched[0].purchase_price ?? anyMatched[0].PurchasePrice ?? 0);
    }
  }

  // 【Step 3】 item_prices に登録がない場合、supplier_items (取扱マスタ) から補完
  if (foundPrice === 0 && supplierIdStr && supplierItems.value.length > 0) {
    const target = supplierItems.value.find(
      si => String(si.supplier_id) === supplierIdStr && String(si.item_id) === itemIdStr
    );
    if (target) {
      foundPrice = Number(target.latest_purchase_price ?? target.purchase_price ?? 0);
    }
  }

  // 【Step 4】 メモリにない場合、APIからピンポイントで最新単価を直接取得 (フォールバック)
  if (foundPrice === 0 && supplierIdStr) {
    try {
      const res = await fetch(`/api/supplier-items/prices?supplier_id=${supplierIdStr}&item_id=${itemIdStr}`);
      if (res.ok) {
        const prices = await res.json();
        if (prices && prices.length > 0) {
          sortPricesByLatest(prices);
          foundPrice = Number(prices[0].purchase_price ?? prices[0].PurchasePrice ?? 0);
        }
      }
    } catch (err) {
      console.error('ピンポイント単価取得エラー:', err);
    }
  }

  // 単価入力欄および改定判定用の初期値にセット
  item.unit_price = foundPrice;
  item.initial_unit_price = foundPrice;
};

// 3段階目（型式/品番）選択時のイベントハンドラ
const onItemNumberChange = (supplierId, item) => {
  if (item.item_id && item.item_id !== '__NEW__') {
    setPriceForSelectedItem(supplierId, item);
  } else {
    item.unit_price = 0;
    item.initial_unit_price = null;
  }
};

const isPriceChanged = (supplierId, item) => {
  return (
    item.item_id !== '__NEW__' &&
    item.selected_maker !== '__NEW__' &&
    item.selected_item_name !== '__NEW__' &&
    supplierId &&
    item.item_id &&
    item.initial_unit_price !== null &&
    Number(item.unit_price) !== Number(item.initial_unit_price)
  );
};

// 現場＆明細操作
const addSupplierSite = () => supplierForm.sites.push(createEmptySite());
const removeSupplierSite = (siteIdx) => {
  if (supplierForm.sites.length > 1) supplierForm.sites.splice(siteIdx, 1);
};

const addSupplierSiteItem = (siteIdx) => {
  const newItem = createEmptyItem();
  newItem.supplier_id = supplierForm.supplier_id;
  supplierForm.sites[siteIdx].items.push(newItem);
};
const removeSupplierSiteItem = (siteIdx, itemIdx) => {
  if (supplierForm.sites[siteIdx].items.length > 1) {
    supplierForm.sites[siteIdx].items.splice(itemIdx, 1);
  }
};

const addSiteFormItem = () => {
  const lastIndex = siteForm.items.length - 1;
  if (lastIndex >= 0) {
    const last = siteForm.items[lastIndex];
    siteForm.items.push({ ...createEmptyItem(), supplier_id: last.supplier_id });
  } else {
    siteForm.items.push(createEmptyItem());
  }
};
const removeSiteFormItem = (idx) => {
  if (siteForm.items.length > 1) siteForm.items.splice(idx, 1);
};

// 合計計算
const calcTotalAmount = (itemList) => itemList.reduce((s, i) => s + (Number(i.quantity || 0) * Number(i.unit_price || 0)), 0);
const calcTotalShipping = (itemList) => itemList.reduce((s, i) => s + Number(i.shipping_fee || 0), 0);

const calcAllSupplierAmount = () => {
  let total = 0;
  supplierForm.sites.forEach(site => { total += calcTotalAmount(site.items); });
  return total;
};
const calcAllSupplierShipping = () => {
  let total = 0;
  supplierForm.sites.forEach(site => { total += calcTotalShipping(site.items); });
  return total;
};

const registerCustomSupplierIfNeeded = async (supId, customName) => {
  if (supId === '__NEW__' && customName && customName.trim()) {
    const newId = 'SUP-' + Date.now().toString().slice(-4);
    const res = await fetch('/api/suppliers', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify({ supplier_id: newId, supplier_name: customName.trim() })
    });
    if (!res.ok) throw new Error('新規仕入先登録失敗: ' + (await res.text()));
    await loadMasterData();
    return newId;
  }
  return supId;
};

// 新規項目作成＆単価改定先行処理
const processCustomAndPriceUpdates = async (defaultSupplierId, itemList, orderDate) => {
  for (const item of itemList) {
    const targetSupplierId = defaultSupplierId || item.supplier_id;
    const isNewMaker = item.selected_maker === '__NEW__';
    const isNewName = item.selected_item_name === '__NEW__';
    const isNewNumber = item.item_id === '__NEW__';

    // メーカー・品名・型式のいずれかで新規入力が選択されている場合
    if (isNewMaker || isNewName || isNewNumber) {
      const finalMaker = isNewMaker ? item.custom_maker : item.selected_maker;
      const finalItemName = (isNewMaker || isNewName) ? item.custom_item_name : item.selected_item_name;
      const finalItemNumber = item.custom_item_number;

      const resItem = await fetch('/api/items', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({
          maker: finalMaker,
          item_name: finalItemName,
          item_number: finalItemNumber,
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
          supplier_id: targetSupplierId,
          item_id: createdItem.item_id,
          latest_purchase_price: item.unit_price
        })
      });
      if (!resSI.ok) throw new Error('仕入先取扱設定失敗: ' + (await resSI.text()));

      item.item_id = createdItem.item_id;
    }
  }

  const priceUpdates = itemList.filter(item => isPriceChanged(defaultSupplierId || item.supplier_id, item));
  for (const item of priceUpdates) {
    await fetch('/api/supplier-items/prices', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify({
        supplier_id: defaultSupplierId || item.supplier_id,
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
    const finalSupplierId = await registerCustomSupplierIfNeeded(supplierForm.supplier_id, supplierForm.custom_supplier_name);
    const allItems = supplierForm.sites.flatMap(s => s.items);
    await processCustomAndPriceUpdates(finalSupplierId, allItems, supplierForm.order_date);

    const payload = {
      order_date: supplierForm.order_date,
      supplier_id: finalSupplierId,
      employee_id: supplierForm.employee_id,
      notes: supplierForm.notes,
      shipping_fee: calcAllSupplierShipping(),
      sites: supplierForm.sites.map(s => ({
        site_name: s.site_name,
        assigned_employee_id: s.assigned_employee_id,
        items: s.items.map(i => ({
          item_id: i.item_id,
          quantity: i.quantity,
          unit_price: i.unit_price,
          shipping_fee: i.shipping_fee,
          item_notes: i.item_notes
        }))
      }))
    };

    const res = await fetch('/api/purchase-orders', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify(payload)
    });

    if (res.ok) {
      alert('三層構造での発注登録が完了しました。');
      supplierForm.supplier_id = '';
      supplierForm.custom_supplier_name = '';
      supplierSearchQuery.value = '';
      supplierForm.notes = '';
      supplierForm.sites = [createEmptySite()];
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
      siteForm.assigned_employee_query = '';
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
    if (res.ok) currentOrderDetails.value = await res.json();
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
      toggleOrderDetails(orderId);
      fetchOrderHistory();
    } else {
      alert('入荷処理エラー: ' + (await res.text()));
    }
  } catch (err) {
    alert('通信エラー: ' + err.message);
  }
};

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

const formatDate = (dateStr) => (dateStr ? dateStr.substring(0, 10) : '');
</script>

<style scoped>
.purchase-manager { display: flex; flex-direction: column; gap: 20px; }
.description { font-size: 0.88rem; color: #64748b; margin-bottom: 12px; }

.sub-tabs { display: flex; gap: 8px; border-bottom: 2px solid #cbd5e1; margin-bottom: 10px; }
.sub-tabs button {
  padding: 8px 16px; border: none; background: #e2e8f0; color: #475569;
  font-weight: 600; font-size: 0.9rem; cursor: pointer; border-radius: 6px 6px 0 0; transition: all 0.2s;
}
.sub-tabs button.active { background: #2563eb; color: #ffffff; }

.form-container { display: flex; flex-direction: column; gap: 16px; margin-top: 10px; }
.form-row { display: flex; gap: 15px; flex-wrap: wrap; }
.form-group { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; flex: 1; min-width: 180px; }
.field-label { font-weight: 500; color: #334155; }
.form-row input, .form-row select { padding: 6px 10px; border: 1px solid #ccc; border-radius: 4px; }
.full-width { width: 100%; flex: 100%; }

/* 検索付きドロップダウン用のスタイル */
.searchable-select-container { position: relative; }
.searchable-select-box { position: relative; width: 100%; }
.input-search { width: 100%; padding: 6px 10px; border: 1px solid #ccc; border-radius: 4px; background: #fff; box-sizing: border-box; }
.dropdown-list {
  position: absolute; top: 100%; left: 0; right: 0; background: #fff;
  border: 1px solid #cbd5e1; border-radius: 4px; max-height: 200px;
  overflow-y: auto; z-index: 100; list-style: none; margin: 2px 0 0 0; padding: 0;
  box-shadow: 0 4px 6px rgba(0,0,0,0.1);
}
.dropdown-item { padding: 8px 12px; font-size: 0.9rem; cursor: pointer; border-bottom: 1px solid #f1f5f9; }
.dropdown-item:hover { background: #e0f2fe; }
.sub-text { color: #64748b; font-size: 0.82rem; }

.site-card { background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 6px; padding: 12px 15px; margin-bottom: 12px; }
.site-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; }
.site-title { font-weight: bold; color: #3b82f6; font-size: 0.95rem; }

.table-section h4 { font-size: 0.95rem; color: #374151; margin-bottom: 8px; }

.option-new { font-weight: bold; color: #2563eb; }
.price-notice { font-size: 0.72rem; color: #d97706; font-weight: bold; margin-top: 2px; }

.data-table input, .data-table select { width: 100%; padding: 4px 6px; border: 1px solid #ccc; border-radius: 4px; box-sizing: border-box; }
.table-actions { margin-top: 8px; }
.btn-secondary { background: #e5e7eb; color: #374151; border: none; padding: 6px 12px; border-radius: 4px; cursor: pointer; font-size: 0.85rem; }
.btn-secondary-sm { background: #64748b; color: white; border: none; padding: 4px 10px; border-radius: 4px; cursor: pointer; font-size: 0.8rem; }
.btn-danger-sm { background: #ef4444; color: white; border: none; padding: 3px 8px; border-radius: 4px; cursor: pointer; font-size: 0.8rem; }

.summary-footer { display: flex; justify-content: space-between; align-items: center; border-top: 2px solid #e5e7eb; padding-top: 16px; margin-top: 10px; }
.total-display { display: flex; gap: 20px; font-size: 0.95rem; }
.grand-total { color: #2563eb; font-size: 1.1rem; }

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
.btn-primary.btn-sm { background: #2563eb; color: white; border: none; cursor: pointer; }
.ml-10 { margin-left: 10px; }
.mt-4 { margin-top: 4px; }
.mt-10 { margin-top: 10px; }
.text-center { text-align: center; }
.p-20 { padding: 20px; }
.p-10 { padding: 10px; }
</style>