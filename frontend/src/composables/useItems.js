// src/composables/useItems.js
import { ref, computed, onMounted } from 'vue';
import {
  fetchItems as apiFetchItems,
  fetchCategories as apiFetchCategories,
  fetchNextItemID as apiFetchNextItemID,
  fetchMakers,
  createMaker,
  saveItem
} from '../api.js';

/**
 * 検索・重複比較用に文字列を正規化するヘルパー（全角英数・記号・ハイフン/長音を統一して小文字化）
 * 注意: DB保存用ではなく検索・比較専用の正規化
 */
export function normalizeForSearch(str) {
  if (!str) return '';
  return String(str)
    .replace(/[Ａ-Ｚａ-ｚ０-９]/g, (s) => String.fromCharCode(s.charCodeAt(0) - 0xFEE0))
    .replace(/\u3000/g, ' ')
    .replace(/（/g, '(')
    .replace(/）/g, ')')
    .replace(/、/g, ',')
    .replace(/[・／]/g, '/')
    .replace(/[。．]/g, '.')
    .replace(/[－―‐ー]/g, '-')
    .trim()
    .toLowerCase();
}

export function useItems() {
  const items = ref([]);
  const categories = ref([]);
  const makers = ref([]);
  const nextItemID = ref('');
  let nextIDRequestSeq = 0;

  // 検索・ソート・モーダル用ステート
  const searchQuery = ref('');
  const selectedMaker = ref('');
  const sortKey = ref('item_id_asc');
  const selectedItem = ref(null);
  const showRegisterForm = ref(false);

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
      items.value = await apiFetchItems();
    } catch (err) {
      console.error('品目取得失敗:', err);
    }
  };

  const fetchCategories = async () => {
    try {
      categories.value = await apiFetchCategories();
    } catch (err) {
      console.error('カテゴリ取得失敗:', err);
    }
  };

  const fetchNextID = async (smallCatId) => {
    const seq = ++nextIDRequestSeq;
    if (!smallCatId) {
      nextItemID.value = '';
      return;
    }
    try {
      const data = await apiFetchNextItemID(smallCatId);
      // 古い非同期レスポンスによる上書きを防止
      if (seq === nextIDRequestSeq) {
        nextItemID.value = data.next_item_id || '';
      }
    } catch (err) {
      console.error('採番予定ID取得失敗:', err);
      if (seq === nextIDRequestSeq) {
        nextItemID.value = '';
      }
    }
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
      const q = normalizeForSearch(searchQuery.value);
      result = result.filter(item => {
        const id = normalizeForSearch(item.item_id);
        const name = normalizeForSearch(item.item_name);
        const maker = normalizeForSearch(item.maker);
        const number = normalizeForSearch(item.item_number);
        const notes = normalizeForSearch(item.notes);
        const smallCat = normalizeForSearch(item.small_category_name || item.small_category_id);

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
        case 'small_category_asc': {
          const catA = a.small_category_name || a.small_category_id || '';
          const catB = b.small_category_name || b.small_category_id || '';
          return catA.localeCompare(catB, 'ja');
        }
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
  const saveItemChanges = async ({ formValue, customMakerName, onSuccess, onError }) => {
    const reportError = (msg) => {
      if (typeof onError === 'function') {
        onError(msg);
      } else {
        alert(msg);
      }
    };

    try {
      const payload = JSON.parse(JSON.stringify(formValue));
      const trimmedName = (payload.item_name || '').trim();
      const trimmedNumber = (payload.item_number || '').trim();

      if (!trimmedName) {
        reportError('品名は必須です。');
        return;
      }

      // 自身以外の既存レコードとの品名・型式重複チェック
      const normName = normalizeForSearch(trimmedName);
      const normNumber = normalizeForSearch(trimmedNumber);
      const dup = items.value.find((existing) => {
        if (existing.item_id === payload.item_id) return false;
        return (
          normalizeForSearch(existing.item_name) === normName &&
          normalizeForSearch(existing.item_number) === normNumber
        );
      });
      if (dup) {
        reportError(`品名[${dup.item_name}]と型式[${dup.item_number || 'なし'}]が同一の品目がすでに存在します (既存ID: ${dup.item_id})`);
        return;
      }

      if (payload.maker === '__NEW__') {
        if (!customMakerName || !customMakerName.trim()) {
          reportError('新規メーカー名を入力してください');
          return;
        }
        try {
          const created = await createMaker({ maker_name: customMakerName.trim() });
          payload.maker = created.maker_name;
          await loadMakers();
        } catch (err) {
          reportError('メーカー登録に失敗しました: ' + err.message);
          return;
        }
      }

      payload.item_name = trimmedName;
      payload.item_number = trimmedNumber;

      const resData = await saveItem(payload);
      alert('品目情報を更新しました。');
      selectedItem.value = resData.item ? resData.item : payload;
      await fetchItems();
      if (typeof onSuccess === 'function') {
        onSuccess();
      }
    } catch (err) {
      reportError('更新エラー: ' + err.message);
    }
  };

  // 新規登録処理
  const handleRegisterItem = async ({ formValue, customMakerName, onError, resetForm }) => {
    const reportError = (msg) => {
      if (typeof onError === 'function') {
        onError(msg);
      } else {
        alert(msg);
      }
    };

    try {
      const payload = JSON.parse(JSON.stringify(formValue));

      if (payload.maker === '__NEW__') {
        if (!customMakerName || !customMakerName.trim()) {
          reportError('新規メーカー名を入力してください');
          return;
        }
        try {
          const created = await createMaker({ maker_name: customMakerName.trim() });
          payload.maker = created.maker_name;
          await loadMakers();
        } catch (err) {
          reportError('メーカー登録に失敗しました: ' + err.message);
          return;
        }
      }

      await saveItem(payload);
      alert('品目を登録しました');
      resetForm();
      await fetchItems();
      nextItemID.value = '';
    } catch (err) {
      reportError(err.message || '通信エラーが発生しました');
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