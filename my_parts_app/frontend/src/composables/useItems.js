// src/composables/useItems.js
import { ref, computed, onMounted } from 'vue';
import { fetchMakers, createMaker } from '../api.js'; // パスはプロジェクト構成に合わせて調整してください

export function useItems() {
  const items = ref([]);
  const categories = ref([]);
  const makers = ref([]);
  const nextItemID = ref('');

  // 検索・ソート・モーダル用ステート
  const searchQuery = ref('');
  const selectedMaker = ref('');
  const sortKey = ref('item_id_asc');
  const selectedItem = ref(null);
  const showRegisterForm = ref(false);

  // 全角英数を半角に変換し、小文字化・前後の空白削除を行う正規化ヘルパー
  const normalizeText = (str) => {
    if (!str) return '';
    return str
      .replace(/[Ａ-Ｚａ-ｚ０-９]/g, s => String.fromCharCode(s.charCodeAt(0) - 0xFEE0))
      .toLowerCase()
      .trim();
  };

  const toggleShowRegister = () => {
    showRegisterForm.value = !showRegisterForm.value;
  };

  const loadMakers = async () => {
    try {
      makers.value = await fetchMakers();
    } catch (err) {
      console.error('メーカー取得失敗:', err);
    }
  };

  const fetchItems = async () => {
    try {
      const res = await fetch('/api/items');
      if (res.ok) {
        items.value = await res.json();
      }
    } catch (err) {
      console.error('品目取得失敗:', err);
    }
  };

  const fetchCategories = async () => {
    const res = await fetch('/api/categories');
    categories.value = await res.json();
  };

  const fetchNextID = async (smallCatId) => {
    if (!smallCatId) {
      nextItemID.value = '';
      return;
    }
    const res = await fetch(`/api/items/next-id?small_category_id=${smallCatId}`);
    const data = await res.json();
    nextItemID.value = data.next_id;
  };

  // ユニークなメーカーリスト
  const uniqueMakers = computed(() => {
    const list = items.value.map(i => i.maker).filter(m => m && m.trim() !== '');
    return [...new Set(list)].sort();
  });

  // 全角・半角を考慮した類似検索＆ソートを適用した表示用リスト
  const displayItems = computed(() => {
    let result = [...items.value];

    if (searchQuery.value.trim() !== '') {
      const q = normalizeText(searchQuery.value);
      result = result.filter(item => {
        const id = normalizeText(item.item_id);
        const name = normalizeText(item.item_name);
        const maker = normalizeText(item.maker);
        const number = normalizeText(item.item_number);
        const notes = normalizeText(item.notes);
        const smallCat = normalizeText(item.small_category_name || item.small_category_id);

        return id.includes(q) || name.includes(q) || maker.includes(q) || number.includes(q) || notes.includes(q) || smallCat.includes(q);
      });
    }

    if (selectedMaker.value !== '') {
      result = result.filter(item => item.maker === selectedMaker.value);
    }

    result.sort((a, b) => {
      switch (sortKey.value) {
        case 'item_id_asc':
          return (a.item_id || '').localeCompare(b.item_id || '');
        case 'item_id_desc':
          return (b.item_id || '').localeCompare(a.item_id || '');
        case 'item_name_asc':
          return (a.item_name || '').localeCompare(b.item_name || '', 'ja');
        case 'maker_asc':
          return (a.maker || '').localeCompare(b.maker || '', 'ja');
        case 'small_category_asc':
          return (a.small_category_name || '').localeCompare(b.small_category_name || '', 'ja');
        case 'selling_price_desc':
          return (b.selling_price || 0) - (a.selling_price || 0);
        case 'selling_price_asc':
          return (a.selling_price || 0) - (b.selling_price || 0);
        case 'updated_at_desc':
          return new Date(b.updated_at || 0) - new Date(a.updated_at || 0);
        default:
          return 0;
      }
    });

    return result;
  });

  // 編集保存処理（新規メーカー登録対応）
  const saveItemChanges = async ({ formValue, customMakerName }) => {
    try {
      if (formValue.maker === '__NEW__') {
        if (!customMakerName || !customMakerName.trim()) {
          alert('新規メーカー名を入力してください');
          return;
        }
        try {
          const created = await createMaker({ maker_name: customMakerName.trim() });
          formValue.maker = created.maker_name;
          await loadMakers();
        } catch (err) {
          alert('メーカー登録に失敗しました: ' + err.message);
          return;
        }
      }

      if (selectedItem.value && selectedItem.value.selling_price !== formValue.selling_price) {
        formValue.selling_price_updated_at = new Date().toISOString();
      }

      const res = await fetch('/api/items', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify(formValue)
      });

      if (res.ok) {
        alert('品目情報を更新しました。');
        selectedItem.value = JSON.parse(JSON.stringify(formValue));
        fetchItems();
      } else {
        const errText = await res.text();
        alert('更新エラー: ' + errText);
      }
    } catch (err) {
      alert('通信エラーが発生しました: ' + err.message);
    }
  };

  // 新規登録処理
  const handleRegisterItem = async ({ formValue, customMakerName, onError, resetForm }) => {
    if (formValue.maker === '__NEW__') {
      if (!customMakerName.trim()) {
        alert('新規メーカー名を入力してください');
        return;
      }
      try {
        const created = await createMaker({ maker_name: customMakerName.trim() });
        formValue.maker = created.maker_name;
        await loadMakers();
      } catch (err) {
        onError('メーカー登録に失敗しました: ' + err.message);
        return;
      }
    }

    const res = await fetch('/api/items', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify(formValue)
    });

    if (res.ok) {
      alert('品目を登録しました');
      resetForm();
      fetchItems();
      nextItemID.value = '';
    } else {
      const errText = await res.text();
      onError(errText);
    }
  };

  onMounted(() => {
    fetchItems();
    fetchCategories();
    loadMakers();
  });

  return {
    items,
    categories,
    makers,
    nextItemID,
    searchQuery,
    selectedMaker,
    sortKey,
    selectedItem,
    showRegisterForm,
    uniqueMakers,
    displayItems,
    toggleShowRegister,
    fetchNextID,
    openDetailModal: (item) => { selectedItem.value = item; },
    closeDetailModal: () => { selectedItem.value = null; },
    saveItemChanges,
    handleRegisterItem
  };
}