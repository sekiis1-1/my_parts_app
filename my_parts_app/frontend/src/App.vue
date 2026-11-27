<template>
  <div id="app" class="app-container">
    <header class="app-header">
      <div class="header-inner">
        <h1>社内パーツ・在庫管理</h1>
        <nav class="nav-tabs">
          <button
            :class="{ active: currentTab === 'purchase' }"
            @click="currentTab = 'purchase'"
          >
            発注管理
          </button>
          <button
            :class="{ active: currentTab === 'item' }"
            @click="currentTab = 'item'"
          >
            品目管理
          </button>
          <button
            :class="{ active: currentTab === 'csv' }"
            @click="currentTab = 'csv'"
          >
            CSV管理
          </button>
          <!-- <button
            :class="{ active: currentTab === 'stock' }"
            @click="currentTab = 'stock'"
          >
            在庫管理
          </button>
          <button
            :class="{ active: currentTab === 'asset' }"
            @click="currentTab = 'asset'"
          >
            社内資産管理
          </button> -->
        </nav>
      </div>
    </header>

    <main class="app-content">
      <ItemManager v-if="currentTab === 'item'" />
      <PurchaseManager v-if="currentTab === 'purchase'" />
      <StockManager v-if="currentTab === 'stock'" />
      <AssetManager v-if="currentTab === 'asset'" />
      <CsvManager v-if="currentTab === 'csv'" />
    </main>
  </div>
</template>

<script setup>
import { ref } from 'vue';
import ItemManager from './components/item_manager/ItemManager.vue';
import PurchaseManager from './components/purchase_manager/PurchaseManager.vue';
import StockManager from './components/StockManager.vue';
import AssetManager from './components/AssetManager.vue';
import CsvManager from './components/csv_manager/CsvManager.vue';

const currentTab = ref('item');
</script>

<style>
/* 全体共通のリセット・ベーススタイル */
* {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

body {
  font-family: 'Helvetica Neue', Arial, 'Hiragino Kaku Gothic ProN', 'Hiragino Sans', Meiryo, sans-serif;
  background-color: #f3f4f6;
  color: #1f2937;
  line-height: 1.5;
}

.app-container {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

/* ヘッダーデザイン */
.app-header {
  background-color: #1e293b;
  color: #ffffff;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  position: sticky;
  top: 0;
  z-index: 100;
}

.header-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 16px 24px 0 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.header-inner h1 {
  font-size: 1.25rem;
  font-weight: 600;
  letter-spacing: 0.05em;
}

/* ナビゲーションタブデザイン */
.nav-tabs {
  display: flex;
  gap: 8px;
  border-bottom: 1px solid #334155;
}

.nav-tabs button {
  background: transparent;
  border: none;
  color: #94a3b8;
  padding: 10px 20px;
  font-size: 0.95rem;
  font-weight: 500;
  cursor: pointer;
  border-bottom: 3px solid transparent;
  transition: all 0.2s ease;
}

.nav-tabs button:hover {
  color: #f8fafc;
  background-color: rgba(255, 255, 255, 0.05);
  border-top-left-radius: 4px;
  border-top-right-radius: 4px;
}

.nav-tabs button.active {
  color: #38bdf8;
  border-bottom-color: #38bdf8;
  font-weight: 600;
}

/* コンテンツ表示エリア */
.app-content {
  max-width: 1200px;
  width: 100%;
  margin: 24px auto;
  padding: 0 24px;
  flex: 1;
}

/* 下位コンポーネント用の共通ユーティリティクラス */
.card {
  background: #ffffff;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 12px;
}

.data-table th,
.data-table td {
  border: 1px solid #e5e7eb;
  padding: 10px 12px;
  font-size: 0.9rem;
  text-align: left;
}

.data-table th {
  background-color: #f8fafc;
  font-weight: 600;
  color: #475569;
}

.btn-primary {
  background-color: #2563eb;
  color: #ffffff;
  border: none;
  padding: 8px 16px;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
}

.btn-primary:hover {
  background-color: #1d4ed8;
}
</style>