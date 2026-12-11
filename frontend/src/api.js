// API呼び出し共通モジュール

// マスタデータ取得API
export async function fetchSuppliers() {
  const res = await fetch('/api/suppliers');
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

export async function fetchEmployees() {
  const res = await fetch('/api/employees');
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

export async function fetchItems() {
  const res = await fetch('/api/items');
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

export async function fetchWarehouses() {
  const res = await fetch('/api/warehouses');
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

// ★追加: メーカー一覧取得
export async function fetchMakers() {
  const res = await fetch('/api/makers');
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

// ★追加: 新規メーカー登録
export async function createMaker(makerData) {
  const res = await fetch('/api/makers', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json; charset=utf-8' },
    body: JSON.stringify(makerData)
  });
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

// 品目登録・更新
export async function saveItem(itemData) {
  const res = await fetch('/api/items', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json; charset=utf-8' },
    body: JSON.stringify(itemData)
  });
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

// 採番予定品目ID取得
export async function fetchNextItemID(smallCategoryId) {
  const query = encodeURIComponent(smallCategoryId);
  const res = await fetch(`/api/items/next-id?small_category_id=${query}`);
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

// カテゴリマスタ取得
export async function fetchCategories() {
  const res = await fetch('/api/categories');
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

export async function fetchSubCategories(categoryId = '') {
  const url = categoryId
    ? `/api/categories/sub?category_id=${encodeURIComponent(categoryId)}`
    : '/api/categories/sub';
  const res = await fetch(url);
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

export async function fetchSmallCategories(subCategoryId = '') {
  const url = subCategoryId
    ? `/api/categories/small?sub_category_id=${encodeURIComponent(subCategoryId)}`
    : '/api/categories/small';
  const res = await fetch(url);
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}
