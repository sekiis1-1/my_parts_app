<template>
  <div class="card">
    <h3>現場起点 一括発注登録</h3>
    <p class="description">複数仕入先の資材を一度に入力し、仕入先ごとに自動分割して発注を発行します。</p>

    <form @submit.prevent="$emit('submit')" class="form-container">
      <div class="form-row">
        <div class="form-group">
          <span class="field-label">発注日 *</span>
          <input type="date" v-model="form.order_date" required />
        </div>

        <div class="form-group searchable-select-container">
          <span class="field-label">発注登録者 (自社) *</span>
          <div class="searchable-select-box" @click.stop>
            <input
              type="text"
              :value="employeeSearchQuery"
              @input="(e) => $emit('employeeSearchInput', e.target.value)"
              @focus="$emit('update:showEmployeeDropdown', true)"
              placeholder="クリックして選択/検索..."
              class="input-search"
              autocomplete="off"
              required
            />
            <ul v-if="showEmployeeDropdown && filteredEmployees.length > 0" class="dropdown-list">
              <li
                v-for="e in filteredEmployees"
                :key="e.employee_id"
                @click.stop="$emit('selectEmployee', 'siteForm', e)"
                class="dropdown-item"
              >
                {{ e.employee_name }} <span class="sub-text">({{ e.employee_id }})</span>
              </li>
            </ul>
          </div>
        </div>

        <div class="form-group">
          <span class="field-label">現場名 *</span>
          <input type="text" v-model="form.site_name" placeholder="例: ○○ビル改修工事現場" required />
        </div>

        <div class="form-group searchable-select-container">
          <span class="field-label">現場担当者</span>
          <div class="searchable-select-box" @click.stop>
            <input
              type="text"
              :value="form.assigned_employee_query"
              @focus="form.show_assigned_dropdown = true"
              @input="(e) => $emit('assignedEmployeeInput', e.target.value)"
              placeholder="クリックして選択/検索..."
              class="input-search"
              autocomplete="off"
            />
            <ul v-if="form.show_assigned_dropdown && getFilteredEmployees(form.assigned_employee_query).length > 0" class="dropdown-list">
              <li
                v-for="e in getFilteredEmployees(form.assigned_employee_query)"
                :key="e.employee_id"
                @click.stop="$emit('selectAssignedEmployee', e)"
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
          <textarea
            v-model="form.notes"
            v-auto-resize
            rows="1"
            placeholder="現場全体に関する申し送り事項"
            class="input-textarea"
          ></textarea>
        </div>
      </div>

      <div class="table-section">
        <h4>発注明細（仕入先・メーカー・品名・型式指定）</h4>
        <div class="similar-search-box mb-10" @click.stop>
          <input
            type="text"
            :value="similarSearchQuery"
            @focus="$emit('update:showSimilarDropdown', true)"
            @input="(e) => { $emit('update:similarSearchQuery', e.target.value); $emit('update:showSimilarDropdown', true); }"
            placeholder="🔍 品名・型式・メーカーで類似検索して明細行を追加..."
            class="input-search"
            autocomplete="off"
          />
          <ul
            v-if="showSimilarDropdown && getFilteredSimilarItems(similarSearchQuery).length > 0"
            class="dropdown-list"
          >
            <li
              v-for="matched in getFilteredSimilarItems(similarSearchQuery)"
              :key="matched.item_id"
              @click.stop="$emit('addSimilarItem', matched)"
              class="dropdown-item"
            >
              <strong>{{ matched.item_name }}</strong>
              <span class="sub-text">（メーカー: {{ matched.maker || '-' }} / 型式: {{ matched.item_number || '-' }}）</span>
            </li>
          </ul>
        </div>
        <table class="data-table">
          <thead>
            <tr>
              <th style="width: 15%;">仕入先 *</th>
              <th style="width: 15%;">メーカー *</th>
              <th style="width: 18%;">品名 *</th>
              <th style="width: 18%;">型式 / メーカー品番 *</th>
              <th style="width: 7%;">数量 *</th>
              <th style="width: 10%;">単価 (円) *</th>
              <th style="width: 7%;">送料 (円)</th>
              <th style="width: 6%;">明細備考</th>
              <th style="width: 4%;">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(item, index) in form.items" :key="index">
              <td>
                <select v-model="item.supplier_id" @change="$emit('supplierChange', item)" required>
                  <option value="">仕入先を選択</option>
                  <option v-for="s in suppliers" :key="s.supplier_id" :value="s.supplier_id">{{ s.supplier_name }}</option>
                </select>
              </td>

              <td>
                <select v-model="item.selected_maker" @change="$emit('makerChange', item)" :disabled="!item.supplier_id" required>
                  <option value="">メーカー選択</option>
                  <option value="__NEW__" class="option-new">+ 新規メーカー入力</option>
                  <option
                    v-if="item.selected_maker && item.selected_maker !== '__NEW__' && !getFilteredMakers(item.supplier_id).includes(item.selected_maker)"
                    :value="item.selected_maker"
                  >
                    {{ item.selected_maker }}
                  </option>
                  <option v-for="m in getFilteredMakers(item.supplier_id)" :key="m" :value="m">{{ m }}</option>
                </select>
                <input v-if="item.selected_maker === '__NEW__'" type="text" v-model="item.custom_maker" placeholder="メーカー名" class="mt-4" v-focus="item.selected_maker === '__NEW__'" required />
              </td>

              <td>
                <select v-if="item.selected_maker !== '__NEW__'" v-model="item.selected_item_name" @change="$emit('itemNameChange', item.supplier_id, item)" :disabled="!item.selected_maker" required>
                  <option value="">品名選択</option>
                  <option value="__NEW__" class="option-new">+ 新規品名入力</option>
                  <option
                    v-if="item.selected_item_name && item.selected_item_name !== '__NEW__' && !getFilteredItemNames(item.supplier_id, item.selected_maker).includes(item.selected_item_name)"
                    :value="item.selected_item_name"
                  >
                    {{ item.selected_item_name }}
                  </option>
                  <option v-for="name in getFilteredItemNames(item.supplier_id, item.selected_maker)" :key="name" :value="name">{{ name }}</option>
                </select>
                <input v-if="item.selected_maker === '__NEW__' || item.selected_item_name === '__NEW__'" type="text" v-model="item.custom_item_name" placeholder="品名" class="mt-4" v-focus="item.selected_maker !== '__NEW__' && item.selected_item_name === '__NEW__'" required />
              </td>

              <td>
                <select v-if="item.selected_maker !== '__NEW__' && item.selected_item_name !== '__NEW__'" v-model="item.item_id" @change="$emit('itemNumberChange', item.supplier_id, item)" :disabled="!item.selected_item_name" required>
                  <option value="">型式/品番選択</option>
                  <option value="__NEW__" class="option-new">+ 新規型式入力</option>
                  <option
                    v-if="item.item_id && item.item_id !== '__NEW__' && !getFilteredItemNumbers(item.supplier_id, item.selected_maker, item.selected_item_name).some(itm => String(itm.item_id) === String(item.item_id))"
                    :value="item.item_id"
                  >
                    {{ items.find(i => String(i.item_id) === String(item.item_id))?.item_number || item.item_id }}
                  </option>
                  <option v-for="itm in getFilteredItemNumbers(item.supplier_id, item.selected_maker, item.selected_item_name)" :key="itm.item_id" :value="itm.item_id">
                    {{ itm.item_number || '（型式指定なし）' }}
                  </option>
                </select>
                <input v-if="item.selected_maker === '__NEW__' || item.selected_item_name === '__NEW__' || item.item_id === '__NEW__'" type="text" v-model="item.custom_item_number" placeholder="型式/品番" class="mt-4" v-focus="item.selected_maker !== '__NEW__' && item.selected_item_name !== '__NEW__' && item.item_id === '__NEW__'" required />
              </td>

              <td><input type="number" min="1" v-model.number="item.quantity" required /></td>
              <td>
                <input type="number" min="0" step="any" v-model.number="item.unit_price" />
                <div v-if="isPriceChanged(item.supplier_id, item)" class="price-notice">改定登録対象</div>
              </td>
              <td><input type="number" min="0" step="any" v-model.number="item.shipping_fee" /></td>
              <td>
                <textarea
                  v-model="item.item_notes"
                  v-auto-resize
                  rows="1"
                  placeholder="備考"
                  class="input-textarea-sm"
                ></textarea>
              </td>
              <td>
                <button type="button" class="btn-sm btn-danger" @click="$emit('removeItem', index)" :disabled="form.items.length === 1">削除</button>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="table-actions">
          <button type="button" class="btn-secondary" @click="$emit('addItem')">+ 明細行を追加</button>
        </div>
      </div>

      <div class="summary-footer">
        <div class="total-display">
          <span>品目小計: <strong>¥{{ calcAmount(form.items).toLocaleString() }}</strong></span>
          <span>送料合計: <strong>¥{{ calcShipping(form.items).toLocaleString() }}</strong></span>
          <span class="grand-total">総合計: <strong>¥{{ (calcAmount(form.items) + calcShipping(form.items)).toLocaleString() }}</strong></span>
        </div>
        <button type="submit" class="btn-primary" :disabled="isSubmitting">
          {{ isSubmitting ? '登録中...' : '一括発注を発行' }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup>
import { vFocus } from '@/composables/useFocus.js';
import { vAutoResize } from '@/composables/useAutoResize.js';
defineProps({
  form: { type: Object, required: true },
  suppliers: { type: Array, default: () => [] },
  items: { type: Array, default: () => [] },
  employeeSearchQuery: { type: String, default: '' },
  showEmployeeDropdown: { type: Boolean, default: false },
  similarSearchQuery: { type: String, default: '' },
  showSimilarDropdown: { type: Boolean, default: false },
  filteredEmployees: { type: Array, default: () => [] },
  isSubmitting: { type: Boolean, default: false },
  getFilteredEmployees: { type: Function, required: true },
  getFilteredMakers: { type: Function, required: true },
  getFilteredItemNames: { type: Function, required: true },
  getFilteredItemNumbers: { type: Function, required: true },
  isPriceChanged: { type: Function, required: true },
  calcAmount: { type: Function, required: true },
  calcShipping: { type: Function, required: true },
  getFilteredSimilarItems: { type: Function, required: true }
});

defineEmits([
  'update:showEmployeeDropdown',
  'update:employeeSearchQuery',
  'update:similarSearchQuery',
  'update:showSimilarDropdown',
  'employeeSearchInput',
  'assignedEmployeeInput',
  'submit',
  'selectEmployee',
  'selectAssignedEmployee',
  'supplierChange',
  'addItem',
  'removeItem',
  'makerChange',
  'itemNameChange',
  'itemNumberChange',
  'addSimilarItem'
]);
</script>

<style scoped>
.description { font-size: 0.88rem; color: #64748b; margin-bottom: 12px; }
.form-container { display: flex; flex-direction: column; gap: 16px; margin-top: 10px; }
.form-row { display: flex; gap: 15px; flex-wrap: wrap; }
.form-group { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; flex: 1; min-width: 180px; }
.field-label { font-weight: 500; color: #334155; }
.form-row input, .form-row select { padding: 6px 10px; border: 1px solid #ccc; border-radius: 4px; }
.full-width { width: 100%; flex: 100%; }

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
.mt-4 { margin-top: 4px; }

.similar-search-box {
  position: relative;
  width: 100%;
  box-sizing: border-box;
}

.similar-search-box .input-search {
  width: 100%;
  box-sizing: border-box;
}

.similar-search-box .dropdown-list {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
  z-index: 100;
}

.similar-search-box .dropdown-item {
  white-space: normal;
  word-break: break-word;
  overflow-wrap: anywhere;
}
.input-textarea,
.input-textarea-sm {
  width: 100%;
  border: 1px solid #ccc;
  border-radius: 4px;
  font-family: inherit;
  line-height: 1.4;
  resize: none;
  overflow-y: hidden;
  box-sizing: border-box;
}

.input-textarea {
  padding: 6px 10px;
  min-height: 34px;
}

.input-textarea-sm {
  padding: 4px 6px;
  min-height: 28px;
  font-size: 0.85rem;
}
</style>