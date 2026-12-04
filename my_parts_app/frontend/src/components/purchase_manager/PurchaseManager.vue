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
      v-model:showEmployeeDropdown="showSupplierEmployeeDropdown"
      v-model:showSupplierDropdown="showSupplierDropdown"
      v-model:employeeSearchQuery="supplierEmployeeSearchQuery"
      v-model:supplierSearchQuery="supplierSearchQuery"
      :filteredEmployees="filteredSupplierEmployees"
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
      @employeeSearchInput="(val) => onEmployeeSearchInput('supplierForm', val)"
      @supplierSearchInput="onSupplierSearchInput"
      @siteEmployeeSearchInput="onSiteEmployeeSearchInput"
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
      v-model:showEmployeeDropdown="showSiteEmployeeDropdown"
      v-model:employeeSearchQuery="siteEmployeeSearchQuery"
      v-model:similarSearchQuery="siteSimilarSearchQuery"
      v-model:showSimilarDropdown="showSiteSimilarDropdown"
      :filteredEmployees="filteredSiteEmployees"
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
      @employeeSearchInput="(val) => onEmployeeSearchInput('siteForm', val)"
      @assignedEmployeeInput="onSiteFormAssignedEmployeeInput"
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
      :editingOrderId="editingOrderId"
      :editOrderForm="editOrderForm"
      :items="items"
      :isSubmitting="isSubmitting"
      :getStatusText="getStatusText"
      :getStatusClass="getStatusClass"
      :formatDate="formatDate"
      :getSupplierNameById="getSupplierNameById"
      :getEmployeeNameById="getEmployeeNameById"
      @toggleDetails="toggleOrderDetails"
      @receiveItem="receiveItem"
      @cancelOrder="cancelOrder"
      @startEditOrder="startEditOrder"
      @cancelEditOrder="cancelEditOrder"
      @addEditSiteItem="addEditSiteItem"
      @removeEditSiteItem="removeEditSiteItem"
      @editItemSelect="onEditItemSelect"
      @saveEditedOrder="saveEditedOrder"
    />
  </div>
</template>

<script setup>
import { onMounted, onUnmounted } from 'vue';
import { usePurchase } from '@/composables/usePurchase.js';
import SupplierOrderForm from './SupplierOrderForm.vue';
import SiteBulkOrderForm from './SiteBulkOrderForm.vue';
import PurchaseHistory from './PurchaseHistory.vue';

const {
  activeMode,
  suppliers,
  orderHistory,
  isSubmitting,
  supplierEmployeeSearchQuery,
  showSupplierEmployeeDropdown,
  siteEmployeeSearchQuery,
  showSiteEmployeeDropdown,
  supplierSearchQuery,
  showSupplierDropdown,
  siteSimilarSearchQuery,
  showSiteSimilarDropdown,
  expandedOrderId,
  currentOrderDetails,
  loadingDetails,
  editingOrderId,
  editOrderForm,
  supplierForm,
  siteForm,
  loadMasterData,
  fetchOrderHistory,
  switchHistoryTab,
  filteredSupplierEmployees,
  filteredSiteEmployees,
  getFilteredEmployees,
  filteredSuppliers,
  onEmployeeSearchInput,
  onSupplierSearchInput,
  onSiteEmployeeSearchInput,
  onSiteFormAssignedEmployeeInput,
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
  cancelOrder,
  startEditOrder,
  cancelEditOrder,
  addEditSiteItem,
  removeEditSiteItem,
  onEditItemSelect,
  saveEditedOrder,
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

const closeAllDropdowns = () => {
  showSupplierEmployeeDropdown.value = false;
  showSiteEmployeeDropdown.value = false;
  showSupplierDropdown.value = false;
  showSiteSimilarDropdown.value = false;
  siteForm.show_assigned_dropdown = false;
  supplierForm.sites.forEach((s) => {
    s.show_dropdown = false;
    s.show_similar_dropdown = false;
  });
};

onMounted(async () => {
  window.addEventListener('click', closeAllDropdowns);
  await loadMasterData();
  await fetchOrderHistory();
});

onUnmounted(() => {
  window.removeEventListener('click', closeAllDropdowns);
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