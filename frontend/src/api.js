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
