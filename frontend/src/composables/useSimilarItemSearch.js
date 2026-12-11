// src/composables/useSimilarItemSearch.js
import { ref } from 'vue';

/**
 * 品目マスタに対する類似検索と、選択時の明細行追加を汎化する composable
 * @param {import('vue').Ref<Array>} itemsRef - 全品目マスタのリアクティブ配列
 * @param {Object} options
 * @param {Function} [options.createRow] - 選択品目から新規行オブジェクトを生成する関数
 * @param {number} [options.limit=10] - 最大表示件数
 */
export function useSimilarItemSearch(itemsRef, options = {}) {
  const { createRow, limit = 10 } = options;

  const searchQuery = ref('');
  const showDropdown = ref(false);

  // 全角英数字・長音/ハイフン類を半角へ正規化し、小文字・トリムを行う
  const normalizeText = (v) => {
    if (!v) return '';
    return String(v)
      .replace(/[Ａ-Ｚａ-ｚ０-９]/g, (ch) =>
        String.fromCharCode(ch.charCodeAt(0) - 0xfee0)
      )
      .replace(/[－―‐ー]/g, '-')
      .replace(/\u3000/g, ' ')
      .trim()
      .toLowerCase();
  };

  const getFilteredSimilarItems = (query = searchQuery.value) => {
    const q = normalizeText(query);
    if (!q) return [];

    const source = Array.isArray(itemsRef?.value) ? itemsRef.value : [];
    return source
      .filter((item) => {
        const name = normalizeText(item.item_name);
        const number = normalizeText(item.item_number);
        const maker = normalizeText(item.maker);
        return name.includes(q) || number.includes(q) || maker.includes(q);
      })
      .slice(0, limit);
  };

  const resetSearch = () => {
    searchQuery.value = '';
    showDropdown.value = false;
  };

  /**
   * 選択した品目を対象配列（targetRowsRef または targetRows）へ新規行として追加
   * @param {Object} selectedItem - 選択された品目マスタレコード
   * @param {Array|import('vue').Ref<Array>} targetRows - 追加先の明細配列
   * @param {Function} [onAfterAdd] - 追加後の後処理（単価自動セットなど）
   */
  const addItemAsNewRow = (selectedItem, targetRows, onAfterAdd) => {
    const rows = Array.isArray(targetRows) ? targetRows : targetRows?.value;
    if (!selectedItem || !Array.isArray(rows)) return;

    const newRow = typeof createRow === 'function'
      ? createRow(selectedItem)
      : {
          item_id: selectedItem.item_id || '',
          selected_maker: selectedItem.maker || '',
          selected_item_name: selectedItem.item_name || '',
          quantity: 1,
          unit_price: selectedItem.latest_purchase_price ?? selectedItem.selling_price ?? 0,
          shipping_fee: 0,
          item_notes: ''
        };

    rows.push(newRow);
    resetSearch();

    if (typeof onAfterAdd === 'function') {
      onAfterAdd(newRow, selectedItem);
    }
  };

  return {
    searchQuery,
    showDropdown,
    getFilteredSimilarItems,
    addItemAsNewRow,
    resetSearch
  };
}