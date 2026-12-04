import { ref, reactive, computed } from 'vue';
import { fetchEmployees, fetchSuppliers, fetchItems } from '../api.js';
import { useSimilarItemSearch } from './useSimilarItemSearch.js';

const getTodayLocalDate = () => {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, '0');
  const day = String(now.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
};

export function usePurchase() {
  const activeMode = ref('supplier_based');

  const employees = ref([]);
  const suppliers = ref([]);
  const items = ref([]);
  const supplierItems = ref([]);
  const itemPrices = ref([]);
  const orderHistory = ref([]);
  const isSubmitting = ref(false);

  // 検索付きドロップダウン用ステート（フォーム別に分離して混線を防止）
  const supplierEmployeeSearchQuery = ref('');
  const showSupplierEmployeeDropdown = ref(false);
  const siteEmployeeSearchQuery = ref('');
  const showSiteEmployeeDropdown = ref(false);
  const supplierSearchQuery = ref('');
  const showSupplierDropdown = ref(false);
  const siteSimilarSearchQuery = ref('');
  const showSiteSimilarDropdown = ref(false);

  const expandedOrderId = ref(null);
  const currentOrderDetails = ref(null);
  const loadingDetails = ref(false);
  const editingOrderId = ref(null);
  const editOrderForm = ref(null);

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
    similar_search_query: '',
    show_similar_dropdown: false,
    items: [createEmptyItem()]
  });

  // 1. 仕入先起点フォーム
  const supplierForm = reactive({
    order_date: getTodayLocalDate(),
    employee_id: '',
    supplier_id: '',
    custom_supplier_name: '',
    notes: '',
    sites: [createEmptySite()]
  });

  // 2. 現場起点フォーム
  const siteForm = reactive({
    order_date: getTodayLocalDate(),
    employee_id: '',
    site_name: '',
    assigned_employee_id: '',
    assigned_employee_query: '',
    show_assigned_dropdown: false,
    notes: '',
    items: [createEmptyItem()]
  });

  const loadMasterData = async () => {
    try {
      const [empList, supList, itemList] = await Promise.all([
        fetchEmployees(),
        fetchSuppliers(),
        fetchItems()
      ]);
      employees.value = Array.isArray(empList) ? empList : [];
      suppliers.value = Array.isArray(supList) ? supList : [];
      items.value = Array.isArray(itemList) ? itemList : [];

      const resSI = await fetch('/api/supplier-items');
      if (resSI.ok) {
        const dataSI = await resSI.json();
        supplierItems.value = Array.isArray(dataSI) ? dataSI : [];
      }

      const resIP = await fetch('/api/supplier-items/prices');
      if (resIP.ok) {
        const dataIP = await resIP.json();
        itemPrices.value = Array.isArray(dataIP) ? dataIP : [];
      }
    } catch (err) {
      console.error('マスタデータ取得エラー:', err);
    }
  };

  const fetchOrderHistory = async () => {
    try {
      const res = await fetch('/api/purchase-orders');
      if (res.ok) {
        const data = await res.json();
        orderHistory.value = Array.isArray(data) ? data : [];
      }
    } catch (err) {
      console.error('発注履歴取得エラー:', err);
    }
  };

  const switchHistoryTab = async () => {
    activeMode.value = 'history';
    if (suppliers.value.length === 0 || employees.value.length === 0) {
      await loadMasterData();
    }
    await fetchOrderHistory();
  };

  // あいまい検索フィルター
  const getFilteredEmployees = (query) => {
    const q = (query || '').trim().toLowerCase();
    if (!q) return employees.value;
    return employees.value.filter(
      e => (e.employee_name || '').toLowerCase().includes(q) || (e.employee_id || '').toLowerCase().includes(q)
    );
  };

  const filteredSupplierEmployees = computed(() => getFilteredEmployees(supplierEmployeeSearchQuery.value));
  const filteredSiteEmployees = computed(() => getFilteredEmployees(siteEmployeeSearchQuery.value));

  const filteredSuppliers = computed(() => {
    const q = supplierSearchQuery.value.trim().toLowerCase();
    if (!q) return suppliers.value;
    return suppliers.value.filter(s => (s.supplier_name || '').toLowerCase().includes(q));
  });

  // 入力編集時ハンドラ（未選択状態の手入力による古いID残留を防止）
  const onEmployeeSearchInput = (formType, value) => {
    if (formType === 'supplierForm') {
      supplierEmployeeSearchQuery.value = value;
      supplierForm.employee_id = '';
      showSupplierEmployeeDropdown.value = true;
    } else if (formType === 'siteForm') {
      siteEmployeeSearchQuery.value = value;
      siteForm.employee_id = '';
      showSiteEmployeeDropdown.value = true;
    }
  };

  const onSupplierSearchInput = (value) => {
    supplierSearchQuery.value = value;
    if (supplierForm.supplier_id) {
      supplierForm.supplier_id = '';
      supplierForm.custom_supplier_name = '';
    }
    showSupplierDropdown.value = true;
  };

  const onSiteEmployeeSearchInput = (site, value) => {
    site.employee_search_query = value;
    site.assigned_employee_id = '';
    site.show_dropdown = true;
  };

  const onSiteFormAssignedEmployeeInput = (value) => {
    siteForm.assigned_employee_query = value;
    siteForm.assigned_employee_id = '';
    siteForm.show_assigned_dropdown = true;
  };

  // 選択ハンドラ
  const selectEmployee = (formType, emp) => {
    if (formType === 'supplierForm') {
      supplierForm.employee_id = emp.employee_id;
      supplierEmployeeSearchQuery.value = emp.employee_name;
      showSupplierEmployeeDropdown.value = false;
    }
    if (formType === 'siteForm') {
      siteForm.employee_id = emp.employee_id;
      siteEmployeeSearchQuery.value = emp.employee_name;
      showSiteEmployeeDropdown.value = false;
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
    onMainSupplierChange();
  };

  // 連動バリデーション・抽出ロジック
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

  const getFilteredMakers = (supplierId) => {
    const validItems = getFilteredItems(supplierId);
    const makers = validItems.map(i => i.maker).filter(m => m && m.trim() !== '');
    return [...new Set(makers)].sort((a, b) => a.localeCompare(b, 'ja'));
  };

  const getFilteredItemNames = (supplierId, maker) => {
    if (!maker || maker === '__NEW__') return [];
    const validItems = getFilteredItems(supplierId);
    const names = validItems
      .filter(i => String(i.maker) === String(maker))
      .map(i => i.item_name)
      .filter(n => n && n.trim() !== '');
    return [...new Set(names)].sort((a, b) => a.localeCompare(b, 'ja'));
  };

  const getFilteredItemNumbers = (supplierId, maker, itemName) => {
    if (!maker || maker === '__NEW__' || !itemName || itemName === '__NEW__') return [];
    const validItems = getFilteredItems(supplierId);
    return validItems.filter(
      i => String(i.maker) === String(maker) && String(i.item_name) === String(itemName)
    );
  };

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

  const onItemNameChange = (supplierId, item) => {
    item.item_id = '';
    item.unit_price = 0;
    item.initial_unit_price = null;

    if (!item.selected_maker || !item.selected_item_name || item.selected_item_name === '__NEW__') {
      return;
    }

    const candidates = getFilteredItemNumbers(supplierId, item.selected_maker, item.selected_item_name);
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

  const sortPricesByLatest = (priceList) => {
    return priceList.sort((a, b) => {
      const dateA = new Date(a.start_date || a.StartDate || 0).getTime();
      const dateB = new Date(b.start_date || b.StartDate || 0).getTime();
      if (dateB !== dateA) return dateB - dateA;
      const idA = Number(a.price_id || a.PriceID || 0);
      const idB = Number(b.price_id || b.PriceID || 0);
      if (idB !== idA) return idB - idA;
      const timeA = new Date(a.updated_at || a.created_at || 0).getTime();
      const timeB = new Date(b.updated_at || b.created_at || 0).getTime();
      return timeB - timeA;
    });
  };

  const setPriceForSelectedItem = async (supplierId, item) => {
    if (!item.item_id || item.item_id === '__NEW__') {
      item.unit_price = 0;
      item.initial_unit_price = null;
      return;
    }

    const itemIdStr = String(item.item_id);
    const supplierIdStr = supplierId ? String(supplierId) : '';
    let foundPrice = 0;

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

    if (foundPrice === 0 && itemPrices.value.length > 0) {
      const anyMatched = itemPrices.value.filter(p => String(p.item_id || p.ItemID) === itemIdStr);
      if (anyMatched.length > 0) {
        sortPricesByLatest(anyMatched);
        foundPrice = Number(anyMatched[0].purchase_price ?? anyMatched[0].PurchasePrice ?? 0);
      }
    }

    if (foundPrice === 0 && supplierIdStr && supplierItems.value.length > 0) {
      const target = supplierItems.value.find(
        si => String(si.supplier_id) === supplierIdStr && String(si.item_id) === itemIdStr
      );
      if (target) {
        foundPrice = Number(target.latest_purchase_price ?? target.purchase_price ?? 0);
      }
    }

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

    item.unit_price = foundPrice;
    item.initial_unit_price = foundPrice;
  };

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

  // 行操作・合計計算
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

  // 名称ゆれ（前後空白・全角/半角スペース・法人格など）を吸収する正規化ヘルパー
  const normalizeForMatch = (str) => {
    if (!str) return '';
    return String(str)
      .trim()
      .replace(/[\u3000\s]+/g, '')
      .replace(/[Ａ-Ｚａ-ｚ０-９]/g, (ch) => String.fromCharCode(ch.charCodeAt(0) - 0xfee0))
      .replace(/(株式会社|有限会社|合同会社|\(株\)|（株\)|\(有\)|（有\)|\(合\)|（合\))/g, '')
      .toLowerCase();
  };

  // 既存仕入先と一致するか検索（一致すれば既存 supplier_id を返す）
  const findExistingSupplierByName = (name) => {
    const target = normalizeForMatch(name);
    if (!target) return null;
    return suppliers.value.find((s) => normalizeForMatch(s.supplier_name) === target) || null;
  };

  // 既存メーカーと一致するか検索（一致すればマスタ上の正式 maker 名を返す）
  const findExistingMakerByName = (name) => {
    const target = normalizeForMatch(name);
    if (!target) return null;
    const matchedItem = items.value.find((i) => normalizeForMatch(i.maker) === target);
    return matchedItem ? matchedItem.maker : null;
  };

  const validateOrderItemsBeforeSubmit = (itemList, requireRowSupplier) => {
    for (let idx = 0; idx < itemList.length; idx++) {
      const item = itemList[idx];
      const rowNo = idx + 1;
      if (requireRowSupplier) {
        if (!item.supplier_id) {
          throw new Error(`${rowNo}行目の仕入先を選択してください。`);
        }
        if (item.supplier_id === '__NEW__' && !(item.custom_supplier_name || '').trim()) {
          throw new Error(`${rowNo}行目の新しい仕入先名を入力してください。`);
        }
      }
      const isNewMaker = item.selected_maker === '__NEW__';
      const isNewName = item.selected_item_name === '__NEW__';
      const isNewNumber = item.item_id === '__NEW__';

      if (isNewMaker || isNewName || isNewNumber) {
        const rawMaker = isNewMaker ? item.custom_maker : item.selected_maker;
        const rawName = (isNewMaker || isNewName) ? item.custom_item_name : item.selected_item_name;
        const rawNumber = item.custom_item_number;
        if (!(rawMaker || '').trim()) {
          throw new Error(`${rowNo}行目のメーカー名を入力してください。`);
        }
        if (!(rawName || '').trim()) {
          throw new Error(`${rowNo}行目の品名を入力してください。`);
        }
        if (!(rawNumber || '').trim()) {
          throw new Error(`${rowNo}行目の型式/品番を入力してください。`);
        }
      } else if (!item.item_id) {
        throw new Error(`${rowNo}行目の品目（型式/品番）を選択してください。`);
      }

      const qty = Number(item.quantity);
      if (!Number.isFinite(qty) || qty < 1) {
        throw new Error(`${rowNo}行目の数量は1以上で入力してください。`);
      }
      const unitPrice = Number(item.unit_price || 0);
      if (!Number.isFinite(unitPrice) || unitPrice <= 0) {
        throw new Error(`${rowNo}行目の単価が未入力です（0より大きい値を入力してください）。`);
      }
      const shippingFee = Number(item.shipping_fee || 0);
      if (!Number.isFinite(shippingFee) || shippingFee < 0) {
        throw new Error(`${rowNo}行目の送料は0以上で入力してください。`);
      }
    }
  };

  const buildIntegratedItemPayload = (item, includeSupplier) => {
    const isNewMaker = item.selected_maker === '__NEW__';
    const isNewName = item.selected_item_name === '__NEW__';
    const isNewNumber = item.item_id === '__NEW__';

    const basePayload = {
      quantity: Number(item.quantity),
      unit_price: Number(item.unit_price),
      shipping_fee: Number(item.shipping_fee || 0),
      item_notes: item.item_notes || ''
    };

    if (includeSupplier) {
      if (item.supplier_id === '__NEW__') {
        basePayload.supplier_id = '__NEW__';
        basePayload.new_supplier_name = (item.custom_supplier_name || '').trim();
      } else {
        basePayload.supplier_id = item.supplier_id;
      }
    }

    if (isNewMaker || isNewName || isNewNumber) {
      const rawMaker = isNewMaker ? item.custom_maker : item.selected_maker;
      const finalMaker = isNewMaker
        ? (findExistingMakerByName(rawMaker) || (rawMaker || '').trim())
        : (rawMaker || '').trim();
      const finalItemName = ((isNewMaker || isNewName) ? item.custom_item_name : item.selected_item_name || '').trim();
      const finalItemNumber = (item.custom_item_number || '').trim();

      const normName = normalizeForMatch(finalItemName);
      const normNumber = normalizeForMatch(finalItemNumber);
      const duplicateItem = items.value.find(
        (i) =>
          normalizeForMatch(i.item_name) === normName &&
          normalizeForMatch(i.item_number) === normNumber
      );
      if (duplicateItem) {
        throw new Error(
          `品名「${finalItemName}」と型式/メーカー品番「${finalItemNumber || '（なし）'}」が両方一致する品目がすでに登録されています（品目ID: ${duplicateItem.item_id}）。既存品目を選択してください。`
        );
      }

      return {
        ...basePayload,
        item_id: '',
        new_item: {
          maker: finalMaker,
          is_new_maker: isNewMaker,
          item_name: finalItemName,
          item_number: finalItemNumber,
          unit: '個'
        }
      };
    }

    return {
      ...basePayload,
      item_id: item.item_id
    };
  };

  const submitSupplierOrder = async () => {
    if (!supplierForm.order_date) {
      alert('発注日を入力してください。');
      return;
    }
    if (!supplierForm.employee_id) {
      alert('発注登録者（自社）を候補から選択してください。');
      return;
    }
    if (!supplierForm.supplier_id) {
      alert('仕入先を候補から選択してください。');
      return;
    }
    if (supplierForm.supplier_id === '__NEW__' && !(supplierForm.custom_supplier_name || '').trim()) {
      alert('新しい仕入先名を入力してください。');
      return;
    }

    const allItems = supplierForm.sites.flatMap(s => s.items);
    isSubmitting.value = true;
    try {
      validateOrderItemsBeforeSubmit(allItems, false);

      const payload = {
        order_date: supplierForm.order_date,
        supplier_id: supplierForm.supplier_id,
        new_supplier_name: supplierForm.supplier_id === '__NEW__' ? supplierForm.custom_supplier_name.trim() : '',
        employee_id: supplierForm.employee_id,
        notes: supplierForm.notes,
        sites: supplierForm.sites.map(s => ({
          site_name: s.site_name,
          assigned_employee_id: s.assigned_employee_id,
          items: s.items.map(i => buildIntegratedItemPayload(i, false))
        }))
      };

      const res = await fetch('/api/purchase-orders/integrated', {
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
        await loadMasterData();
      } else {
        alert('発注登録エラー: ' + (await res.text()));
      }
    } catch (err) {
      alert('エラーが発生しました: ' + err.message);
    } finally {
      isSubmitting.value = false;
    }
  };

  const submitSiteBulkOrder = async () => {
    if (!siteForm.order_date) {
      alert('発注日を入力してください。');
      return;
    }
    if (!siteForm.employee_id) {
      alert('発注登録者（自社）を候補から選択してください。');
      return;
    }
    if (!(siteForm.site_name || '').trim()) {
      alert('現場名を入力してください。');
      return;
    }

    isSubmitting.value = true;
    try {
      validateOrderItemsBeforeSubmit(siteForm.items, true);

      const payload = {
        order_date: siteForm.order_date,
        employee_id: siteForm.employee_id,
        site_name: siteForm.site_name,
        assigned_employee_id: siteForm.assigned_employee_id,
        notes: siteForm.notes,
        items: siteForm.items.map(i => buildIntegratedItemPayload(i, true))
      };

      const res = await fetch('/api/purchase-orders/bulk-integrated', {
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
        await loadMasterData();
      } else {
        alert('発注登録エラー: ' + (await res.text()));
      }
    } catch (err) {
      alert('エラーが発生しました: ' + err.message);
    } finally {
      isSubmitting.value = false;
    }
  };

  const fetchOrderDetails = async (orderId) => {
    loadingDetails.value = true;
    try {
      const res = await fetch(`/api/purchase-orders/${orderId}`);
      if (!res.ok) {
        throw new Error(await res.text());
      }
      currentOrderDetails.value = await res.json();
    } catch (err) {
      currentOrderDetails.value = null;
      alert('明細取得エラー: ' + err.message);
    } finally {
      loadingDetails.value = false;
    }
  };

  const toggleOrderDetails = async (orderId) => {
    if (expandedOrderId.value === orderId) {
      expandedOrderId.value = null;
      currentOrderDetails.value = null;
      editingOrderId.value = null;
      editOrderForm.value = null;
      return;
    }
    editingOrderId.value = null;
    editOrderForm.value = null;
    expandedOrderId.value = orderId;
    await fetchOrderDetails(orderId);
  };

  const cancelOrder = async (orderId) => {
    if (!confirm(`発注 #${orderId} をキャンセルしますか？\n（キャンセル後は入荷処理や編集ができなくなります）`)) return;
    try {
      const res = await fetch(`/api/purchase-orders/${orderId}/cancel`, {
        method: 'POST'
      });
      if (res.ok) {
        alert('発注をキャンセルしました');
        if (editingOrderId.value === orderId) {
          editingOrderId.value = null;
          editOrderForm.value = null;
        }
        if (expandedOrderId.value === orderId) {
          await fetchOrderDetails(orderId);
        }
        await fetchOrderHistory();
      } else {
        alert('キャンセルエラー: ' + (await res.text()));
      }
    } catch (err) {
      alert('通信エラー: ' + err.message);
    }
  };

  const startEditOrder = (orderDetails) => {
    if (!orderDetails) return;
    editingOrderId.value = orderDetails.order_id;
    editOrderForm.value = {
      order_id: orderDetails.order_id,
      supplier_id: orderDetails.supplier_id,
      order_date: formatDate(orderDetails.order_date),
      notes: orderDetails.notes || '',
      sites: (orderDetails.sites || []).map((site) => ({
        order_site_id: site.order_site_id || 0,
        site_name: site.order_site_id ? (site.site_name || '') : '',
        assigned_employee_id: site.assigned_employee_id || '',
        assigned_employee_name: site.assigned_employee_name || '',
        items: (site.items || []).map((it) => ({
          order_item_id: it.order_item_id || 0,
          item_id: it.item_id || '',
          maker: it.maker || '',
          item_name: it.item_name || '',
          item_number: it.item_number || '',
          unit: it.unit || '個',
          quantity: Number(it.quantity || 1),
          unit_price: Number(it.unit_price || 0),
          shipping_fee: Number(it.shipping_fee || 0),
          item_notes: it.item_notes || '',
          received_at: it.received_at || null
        }))
      }))
    };
  };

  const cancelEditOrder = () => {
    editingOrderId.value = null;
    editOrderForm.value = null;
  };

  const addEditSiteItem = (siteIdx) => {
    if (!editOrderForm.value || !editOrderForm.value.sites[siteIdx]) return;
    editOrderForm.value.sites[siteIdx].items.push({
      order_item_id: 0,
      item_id: '',
      maker: '',
      item_name: '',
      item_number: '',
      unit: '個',
      quantity: 1,
      unit_price: 0,
      shipping_fee: 0,
      item_notes: '',
      received_at: null
    });
  };

  const removeEditSiteItem = (siteIdx, itemIdx) => {
    if (!editOrderForm.value) return;
    const totalCount = editOrderForm.value.sites.reduce((sum, s) => sum + s.items.length, 0);
    if (totalCount <= 1) {
      alert('発注明細は最低1件必要です。発注を取り消す場合はキャンセルを実行してください。');
      return;
    }
    const target = editOrderForm.value.sites[siteIdx]?.items[itemIdx];
    if (!target || target.received_at) {
      alert('入荷済みの明細は削除できません。');
      return;
    }
    editOrderForm.value.sites[siteIdx].items.splice(itemIdx, 1);
  };

  const onEditItemSelect = async (editItem) => {
    if (!editOrderForm.value || !editItem.item_id) return;
    const found = items.value.find((i) => String(i.item_id) === String(editItem.item_id));
    if (found) {
      editItem.maker = found.maker || '';
      editItem.item_name = found.item_name || '';
      editItem.item_number = found.item_number || '';
      editItem.unit = found.unit || '個';
    }
    await setPriceForSelectedItem(editOrderForm.value.supplier_id, editItem);
  };

  const saveEditedOrder = async () => {
    if (!editOrderForm.value) return;
    const formVal = editOrderForm.value;
    if (!formVal.order_date) {
      alert('発注日を入力してください。');
      return;
    }

    let totalItems = 0;
    for (const site of formVal.sites) {
      for (let idx = 0; idx < site.items.length; idx++) {
        const it = site.items[idx];
        totalItems++;
        if (it.received_at) continue;
        if (!it.item_id) {
          alert('品目が未選択の明細があります。');
          return;
        }
        const qty = Number(it.quantity);
        if (!Number.isFinite(qty) || qty < 1) {
          alert('数量は1以上で入力してください。');
          return;
        }
        const price = Number(it.unit_price || 0);
        if (!Number.isFinite(price) || price <= 0) {
          alert('単価が未入力の明細があります（0より大きい値を入力してください）。');
          return;
        }
        const ship = Number(it.shipping_fee || 0);
        if (!Number.isFinite(ship) || ship < 0) {
          alert('送料は0以上で入力してください。');
          return;
        }
      }
    }
    if (totalItems === 0) {
      alert('発注明細は1件以上必要です。');
      return;
    }

    isSubmitting.value = true;
    try {
      const payload = {
        order_date: formVal.order_date,
        notes: formVal.notes || '',
        sites: formVal.sites
          .filter((s) => s.items.length > 0)
          .map((s) => ({
            order_site_id: s.order_site_id || 0,
            site_name: s.site_name || '',
            assigned_employee_id: s.assigned_employee_id || '',
            items: s.items.map((it) => ({
              order_item_id: it.order_item_id || 0,
              item_id: it.item_id,
              quantity: Number(it.quantity),
              unit_price: Number(it.unit_price),
              shipping_fee: Number(it.shipping_fee || 0),
              item_notes: it.item_notes || ''
            }))
          }))
      };

      const res = await fetch(`/api/purchase-orders/${formVal.order_id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify(payload)
      });
      if (!res.ok) {
        throw new Error(await res.text());
      }
      const updated = await res.json();
      currentOrderDetails.value = updated;
      editingOrderId.value = null;
      editOrderForm.value = null;
      alert('発注明細を更新しました。');
      await fetchOrderHistory();
      await loadMasterData();
    } catch (err) {
      alert('更新エラー: ' + err.message);
    } finally {
      isSubmitting.value = false;
    }
  };

  const receiveItem = async (orderId, orderItemId) => {
    if (!confirm('この品目が入荷されたことを確定しますか？')) return;
    try {
      const res = await fetch(`/api/purchase-orders/${orderId}/items/${orderItemId}/receive`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({ warehouse_id: 'WH-001', employee_id: 'EMP-001' })
      });
      if (res.ok) {
        alert('入荷処理が完了しました');
        if (expandedOrderId.value === orderId) {
          await fetchOrderDetails(orderId);
        }
        await fetchOrderHistory();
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
      case 'CANCELLED': return 'キャンセル';
      default: return status || '未処理';
    }
  };

  const getStatusClass = (status) => {
    switch (status) {
      case 'ORDERED': return 'status-ordered';
      case 'PARTIAL': return 'status-partial';
      case 'RECEIVED': return 'status-received';
      case 'CANCELLED': return 'status-cancelled';
      default: return '';
    }
  };

  const formatDate = (dateStr) => (dateStr ? dateStr.substring(0, 10) : '');

  const similarSearch = useSimilarItemSearch(items);

  // 仕入先起点フォーム：指定現場の明細末尾に類似検索品目を新規行として追加
  const addSimilarItemToSupplierSite = (siteIdx, matchedItem) => {
    const site = supplierForm.sites[siteIdx];
    if (!site || !matchedItem) return;

    if (!supplierForm.supplier_id) {
      alert('先に仕入先を選択してください。');
      return;
    }

    const newItem = {
      ...createEmptyItem(),
      supplier_id: supplierForm.supplier_id || matchedItem.supplier_id || '',
      selected_maker: matchedItem.maker || '',
      selected_item_name: matchedItem.item_name || '',
      item_id: matchedItem.item_id || ''
    };
    site.items.push(newItem);
    site.similar_search_query = '';
    site.show_similar_dropdown = false;
    setPriceForSelectedItem(supplierForm.supplier_id || matchedItem.supplier_id, newItem);
  };

  // 現場起点フォーム：明細末尾に類似検索品目を新規行として追加
  const addSimilarItemToSiteForm = (matchedItem) => {
    if (!matchedItem) return;

    const itemMatches = supplierItems.value.filter(
      (si) => String(si.item_id) === String(matchedItem.item_id)
    );
    const matchedSI = itemMatches.find((si) => Boolean(si.is_primary)) || itemMatches[0];
    const resolvedSupplierId = matchedSI?.supplier_id || matchedItem.supplier_id || '';

    const newItem = {
      ...createEmptyItem(),
      supplier_id: resolvedSupplierId,
      selected_maker: matchedItem.maker || '',
      selected_item_name: matchedItem.item_name || '',
      item_id: matchedItem.item_id || ''
    };
    siteForm.items.push(newItem);
    siteSimilarSearchQuery.value = '';
    showSiteSimilarDropdown.value = false;
    setPriceForSelectedItem(resolvedSupplierId, newItem);
  };

  const getSupplierNameById = (supplierId) => {
    if (!supplierId) return '-';
    const found = suppliers.value.find(
      (s) => String(s.supplier_id) === String(supplierId)
    );
    return found?.supplier_name || `ID: ${supplierId}`;
  };

  const getEmployeeNameById = (employeeId) => {
    if (!employeeId) return '-';
    const found = employees.value.find(
      (e) => String(e.employee_id) === String(employeeId)
    );
    return found?.employee_name || `ID: ${employeeId}`;
  };

  return {
    activeMode,
    employees,
    suppliers,
    items,
    orderHistory,
    fetchOrderHistory,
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
    getFilteredSimilarItems: similarSearch.getFilteredSimilarItems,
    addSimilarItemToSupplierSite,
    addSimilarItemToSiteForm,
    getSupplierNameById,
    getEmployeeNameById
  };
}