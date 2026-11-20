import { ref, reactive, computed } from 'vue';
import { fetchEmployees, fetchSuppliers, fetchItems } from '../api.js';
import { useSimilarItemSearch } from './useSimilarItemSearch.js';

export function usePurchase() {
  const activeMode = ref('supplier_based');

  const employees = ref([]);
  const suppliers = ref([]);
  const items = ref([]);
  const supplierItems = ref([]);
  const itemPrices = ref([]);
  const orderHistory = ref([]);
  const isSubmitting = ref(false);

  // 検索付きドロップダウン用ステート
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

  const loadMasterData = async () => {
    try {
      employees.value = await fetchEmployees();
      suppliers.value = await fetchSuppliers();
      items.value = await fetchItems();

      const resSI = await fetch('/api/supplier-items');
      if (resSI.ok) supplierItems.value = await resSI.json();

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

  const switchHistoryTab = async () => {
    activeMode.value = 'history';
    if (suppliers.value.length === 0 || employees.value.length === 0) {
      await loadMasterData();
    }
    await fetchOrderHistory();
  };

  // あいまい検索フィルター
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

  // 選択ハンドラ
  const selectEmployee = (formType, emp) => {
    if (formType === 'supplierForm') supplierForm.employee_id = emp.employee_id;
    if (formType === 'siteForm') siteForm.employee_id = emp.employee_id;
    employeeSearchQuery.value = emp.employee_name;
    showEmployeeDropdown.value = false;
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

  // 【差し替え】新規仕入先登録時、既存レコードと重複していれば新規作成せず既存IDを返す
  const registerCustomSupplierIfNeeded = async (supId, customName) => {
    const trimmedName = (customName || '').trim();
    if (supId === '__NEW__' && trimmedName) {
      const existing = findExistingSupplierByName(trimmedName);
      if (existing) {
        return existing.supplier_id;
      }

      const newId = 'SUP-' + Date.now().toString().slice(-4);
      const res = await fetch('/api/suppliers', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({ supplier_id: newId, supplier_name: trimmedName })
      });
      if (!res.ok) throw new Error('新規仕入先登録失敗: ' + (await res.text()));
      await loadMasterData();
      return newId;
    }
    return supId;
  };

  const processCustomAndPriceUpdates = async (defaultSupplierId, itemList, orderDate) => {
    for (const item of itemList) {
      const targetSupplierId = defaultSupplierId || item.supplier_id;
      const isNewMaker = item.selected_maker === '__NEW__';
      const isNewName = item.selected_item_name === '__NEW__';
      const isNewNumber = item.item_id === '__NEW__';

      if (isNewMaker || isNewName || isNewNumber) {
        const rawMaker = isNewMaker ? item.custom_maker : item.selected_maker;
        // メーカーは既存マスタにあれば既存メーカー名を採用（重複レコードとして処理）
        const finalMaker = isNewMaker
          ? (findExistingMakerByName(rawMaker) || rawMaker.trim())
          : rawMaker;
        const finalItemName = ((isNewMaker || isNewName) ? item.custom_item_name : item.selected_item_name || '').trim();
        const finalItemNumber = (isNewNumber
          ? (item.custom_item_number || '')
          : (items.value.find((i) => String(i.item_id) === String(item.item_id))?.item_number || '')
        ).trim();

        // 品名 と 型式/メーカー品番 の両方が一致する既存品目をチェック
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

  const submitSiteBulkOrder = async () => {
    isSubmitting.value = true;
    try {
      // 明細行に新規仕入先指定がある場合は先に登録・既存紐付けを行う
      for (const item of siteForm.items) {
        if (item.supplier_id === '__NEW__') {
          item.supplier_id = await registerCustomSupplierIfNeeded(
            item.supplier_id,
            item.custom_supplier_name
          );
        }
      }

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

  const fetchOrderDetails = async (orderId) => {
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

  const toggleOrderDetails = async (orderId) => {
    if (expandedOrderId.value === orderId) {
      expandedOrderId.value = null;
      currentOrderDetails.value = null;
      return;
    }
    expandedOrderId.value = orderId;
    await fetchOrderDetails(orderId);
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

  const similarSearch = useSimilarItemSearch(items, {
    createRow: (matchedItem) => ({
      ...createEmptyItem(),
      supplier_id: matchedItem.supplier_id || supplierForm.supplier_id || '',
      selected_maker: matchedItem.maker || '',
      selected_item_name: matchedItem.item_name || '',
      item_id: matchedItem.item_id || '',
      quantity: 1,
      unit_price: 0,
      initial_unit_price: null,
      shipping_fee: 0,
      item_notes: ''
    })
  });

  // 仕入先起点フォーム：指定現場の明細末尾に類似検索品目を新規行として追加
  const addSimilarItemToSupplierSite = (siteIdx, matchedItem) => {
    const site = supplierForm.sites[siteIdx];
    if (!site || !matchedItem) return;

    const newItem = {
      ...createEmptyItem(),
      supplier_id: supplierForm.supplier_id || matchedItem.supplier_id || '',
      selected_maker: matchedItem.maker || '',
      selected_item_name: matchedItem.item_name || '',
      item_id: matchedItem.item_id || ''
    };
    site.items.push(newItem);
    setPriceForSelectedItem(supplierForm.supplier_id || matchedItem.supplier_id, newItem);
  };

  // 現場起点フォーム：明細末尾に類似検索品目を新規行として追加
  const addSimilarItemToSiteForm = (matchedItem) => {
    if (!matchedItem) return;

    const matchedSI = supplierItems.value.find(
      (si) => String(si.item_id) === String(matchedItem.item_id)
    );
    const resolvedSupplierId = matchedSI?.supplier_id || matchedItem.supplier_id || '';

    const newItem = {
      ...createEmptyItem(),
      supplier_id: resolvedSupplierId,
      selected_maker: matchedItem.maker || '',
      selected_item_name: matchedItem.item_name || '',
      item_id: matchedItem.item_id || ''
    };
    siteForm.items.push(newItem);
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
    orderHistory,
    fetchOrderHistory,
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
    getFilteredSimilarItems: similarSearch.getFilteredSimilarItems,
    addSimilarItemToSupplierSite,
    addSimilarItemToSiteForm,
    getSupplierNameById,
    getEmployeeNameById
  };
}