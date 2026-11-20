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

    <!-- 1. 仕入先起点で発注フォーム -->
    <SupplierOrderForm
      v-if="activeMode === 'supplier_based'"
      :form="supplierForm"
      :suppliers="suppliers"
      :items="items"
      v-model:showEmployeeDropdown="showEmployeeDropdown"
      v-model:showSupplierDropdown="showSupplierDropdown"
      v-model:employeeSearchQuery="employeeSearchQuery"
      v-model:supplierSearchQuery="supplierSearchQuery"
      :filteredEmployees="filteredEmployees"
      :filteredSuppliers="filteredSuppliers"
      :isSubmitting="isSubmitting"
      :getFilteredEmployees="getFilteredEmployees"
      :getFilteredMakers="getFilteredMakers"
      :getFilteredItemNames="getFilteredItemNames"
      :getFilteredItemNumbers="getFilteredItemNumbers"
      :getFilteredSimilarItems="getFilteredSimilarItems"
      :isPriceChanged="isPriceChanged"
      :calcAmount="calcAllSupplierAmount"
      :calcShipping="calcAllSupplierShipping"
      @submit="submitSupplierOrder"
      @selectEmployee="selectEmployee"
      @selectSiteEmployee="selectSiteEmployee"
      @selectSupplier="selectSupplier"
      @selectNewSupplier="selectNewSupplier"
      @addSite="addSupplierSite"
      @removeSite="removeSupplierSite"
      @addSiteItem="addSupplierSiteItem"
      @removeSiteItem="removeSupplierSiteItem"
      @makerChange="onMakerChange"
      @itemNameChange="onItemNameChange"
      @itemNumberChange="onItemNumberChange"
      @addSimilarItem="(siteIdx, matchedItem) => addSimilarItemToSupplierSite(siteIdx, matchedItem)"
    />

    <!-- 2. 現場起点一括発注フォーム -->
    <SiteBulkOrderForm
      v-if="activeMode === 'site_based'"
      :form="siteForm"
      :suppliers="suppliers"
      :items="items"
      v-model:showEmployeeDropdown="showEmployeeDropdown"
      v-model:employeeSearchQuery="employeeSearchQuery"
      :filteredEmployees="filteredEmployees"
      :isSubmitting="isSubmitting"
      :getFilteredEmployees="getFilteredEmployees"
      :getFilteredMakers="getFilteredMakers"
      :getFilteredItemNames="getFilteredItemNames"
      :getFilteredItemNumbers="getFilteredItemNumbers"
      :getFilteredSimilarItems="getFilteredSimilarItems"
      :isPriceChanged="isPriceChanged"
      :calcAmount="calcTotalAmount"
      :calcShipping="calcTotalShipping"
      @submit="submitSiteBulkOrder"
      @selectEmployee="selectEmployee"
      @selectAssignedEmployee="selectAssignedEmployeeForSiteForm"
      @supplierChange="onSiteFormSupplierChange"
      @addItem="addSiteFormItem"
      @removeItem="removeSiteFormItem"
      @makerChange="onMakerChange"
      @itemNameChange="onItemNameChange"
      @itemNumberChange="onItemNumberChange"
      @addSimilarItem="(matchedItem) => addSimilarItemToSiteForm(matchedItem)"
    />

    <!-- 3. 発注履歴・入荷確認 -->
    <PurchaseHistory
      v-if="activeMode === 'history'"
      :orderHistory="orderHistory"
      :expandedOrderId="expandedOrderId"
      :currentOrderDetails="currentOrderDetails"
      :loadingDetails="loadingDetails"
      :getStatusText="getStatusText"
      :getStatusClass="getStatusClass"
      :formatDate="formatDate"
      :getSupplierNameById="getSupplierNameById"
      :getEmployeeNameById="getEmployeeNameById"
      @toggleDetails="toggleOrderDetails"
      @receiveItem="receiveItem"
    />
  </div>
</template>

<script setup>
import { onMounted } from 'vue';
import { usePurchase } from '@/composables/usePurchase.js';
import SupplierOrderForm from './SupplierOrderForm.vue';
import SiteBulkOrderForm from './SiteBulkOrderForm.vue';
import PurchaseHistory from './PurchaseHistory.vue';

const {
  activeMode,
  suppliers,
  orderHistory,
  isSubmitting,
  employeeSearchQuery,
  showEmployeeDropdown,
  supplierSearchQuery,
  showSupplierDropdown,
  expandedOrderId,
  currentOrderDetails,
  loadingDetails,
  supplierForm,
  siteForm,
  loadMasterData,
  fetchOrderHistory,
  switchHistoryTab,
  filteredEmployees,
  getFilteredEmployees,
  filteredSuppliers,
  selectEmployee,
  selectSiteEmployee,
  selectAssignedEmployeeForSiteForm,
  selectSupplier,
  selectNewSupplier,
  getFilteredMakers,
  getFilteredItemNames,
  getFilteredItemNumbers,
  onMakerChange,
  onItemNameChange,
  onSiteFormSupplierChange,
  onItemNumberChange,
  isPriceChanged,
  addSupplierSite,
  removeSupplierSite,
  addSupplierSiteItem,
  removeSupplierSiteItem,
  addSiteFormItem,
  removeSiteFormItem,
  calcTotalAmount,
  calcTotalShipping,
  calcAllSupplierAmount,
  calcAllSupplierShipping,
  submitSupplierOrder,
  submitSiteBulkOrder,
  toggleOrderDetails,
  receiveItem,
  getStatusText,
  getStatusClass,
  formatDate,
  items,
  getFilteredSimilarItems,
  addSimilarItemToSupplierSite,
  addSimilarItemToSiteForm,
  getSupplierNameById,
  getEmployeeNameById
} = usePurchase();

onMounted(async () => {
  await loadMasterData();
  await fetchOrderHistory();
  window.addEventListener('click', () => {
    showEmployeeDropdown.value = false;
    showSupplierDropdown.value = false;
    siteForm.show_assigned_dropdown = false;
    supplierForm.sites.forEach(s => s.show_dropdown = false);
  });
});

</script>

<style scoped>
.purchase-manager { display: flex; flex-direction: column; gap: 20px; }
.sub-tabs { display: flex; gap: 8px; border-bottom: 2px solid #cbd5e1; margin-bottom: 10px; }
.sub-tabs button {
  padding: 8px 16px; border: none; background: #e2e8f0; color: #475569;
  font-weight: 600; font-size: 0.9rem; cursor: pointer; border-radius: 6px 6px 0 0; transition: all 0.2s;
}
.sub-tabs button.active { background: #2563eb; color: #ffffff; }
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