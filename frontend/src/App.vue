<template>
  <div style="padding: 20px; max-width: 800px; margin: 0 auto; font-family: sans-serif; color: #333;">
    <h1>社内パーツ管理システム - 品目一覧</h1>

    <!-- 1. 新規登録フォーム -->
    <section style="background: #f8f9fa; border: 1px solid #ddd; padding: 20px; border-radius: 8px; margin-bottom: 24px;">
      <h2 style="margin-top: 0; font-size: 1.2rem;">新規品目登録</h2>
      <form @submit.prevent="createItem" style="display: grid; grid-template-columns: 1fr 1fr 1fr auto; gap: 12px; align-items: end;">
        <div>
          <label style="display: block; font-size: 0.85rem; font-weight: bold; margin-bottom: 4px;">品名 *</label>
          <input v-model="newItem.item_name" placeholder="例: リレーモジュール" required style="width: 100%; padding: 8px; box-sizing: border-box;" />
        </div>
        <div>
          <label style="display: block; font-size: 0.85rem; font-weight: bold; margin-bottom: 4px;">単位 *</label>
          <input v-model="newItem.unit" placeholder="例: 個" required style="width: 100%; padding: 8px; box-sizing: border-box;" />
        </div>
        <div>
          <label style="display: block; font-size: 0.85rem; font-weight: bold; margin-bottom: 4px;">売価 (円)</label>
          <input v-model.number="newItem.selling_price" type="number" min="0" placeholder="0" style="width: 100%; padding: 8px; box-sizing: border-box;" />
        </div>
        <div>
          <button type="submit" style="padding: 8px 16px; background: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer; font-weight: bold;">
            登録
          </button>
        </div>
      </form>
    </section>

    <!-- 2. 品目一覧テーブル -->
    <section>
      <table style="width: 100%; border-collapse: collapse; text-align: left; border: 1px solid #ddd;">
        <thead>
          <tr style="background: #e9ecef;">
            <th style="padding: 10px; border-bottom: 2px solid #ddd;">品目コード</th>
            <th style="padding: 10px; border-bottom: 2px solid #ddd;">品名</th>
            <th style="padding: 10px; border-bottom: 2px solid #ddd;">単位</th>
            <th style="padding: 10px; border-bottom: 2px solid #ddd;">売価</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.item_id" style="border-bottom: 1px solid #eee;">
            <td style="padding: 10px;">{{ item.item_id }}</td>
            <td style="padding: 10px; font-weight: bold;">{{ item.item_name }}</td>
            <td style="padding: 10px;">{{ item.unit }}</td>
            <td style="padding: 10px;">¥{{ item.selling_price ? item.selling_price.toLocaleString() : 0 }}</td>
          </tr>
          <tr v-if="items.length === 0">
            <td colspan="4" style="padding: 20px; text-align: center; color: #888;">登録されている品目がありません</td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
  <div id="app">
    <!-- 既存のエラー通知バーやヘッダーなどはそのまま残す -->

    <!-- 既存のコンポーネント（品目登録画面など）があればそのまま -->

    <main>
      <!-- ★ ここを追加（在庫管理・入出庫画面の埋め込み） -->
      <StockManager />
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import StockManager from './components/StockManager.vue'

interface Item {
  item_id: string
  item_name: string
  unit: string
  selling_price: number
}

const items = ref<Item[]>([])
const newItem = ref({
  item_name: '',
  unit: '個',
  selling_price: 0
})

const fetchItems = async () => {
  try {
    const res = await fetch('/api/items')
    if (res.ok) {
      items.value = await res.json()
    } else {
      console.error('取得失敗:', await res.text())
    }
  } catch (err) {
    console.error('通信エラー:', err)
  }
}

const createItem = async () => {
  try {
    const res = await fetch('/api/items', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(newItem.value)
    })

    if (res.ok) {
      // フォームの初期化
      newItem.value.item_name = ''
      newItem.value.selling_price = 0
      // 一覧を再取得
      await fetchItems()
    } else {
      const errorMsg = await res.text()
      alert('登録に失敗しました: ' + errorMsg)
    }
  } catch (err) {
    alert('通信エラーが発生しました')
  }
}

onMounted(() => {
  fetchItems()
})
</script>