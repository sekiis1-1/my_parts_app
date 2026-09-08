// 在庫一覧の取得
export async function fetchStock() {
    const res = await fetch('/api/stock');
    if (!res.ok) throw new Error('在庫データの取得に失敗しました');
    return res.json();
}

// 倉庫一覧の取得
export async function fetchWarehouses() {
    const res = await fetch('/api/warehouses');
    if (!res.ok) throw new Error('倉庫データ取得に失敗しました');
    return res.json();
}

export async function createTransaction(transactionData) {
    const res = await fetch('/api/stock/transactions', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(transactionData),
    });
    if (!res.ok) {
        const errorText = await res.text();
        throw new Error(errorText || '処理に失敗しました');
    }
    return res.json();
}