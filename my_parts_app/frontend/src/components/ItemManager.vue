<template>
  <div class="item-manager">
    <h2>品目（パーツ）管理</h2>

    <!-- 新規品目登録カード -->
    <div class="card">
      <h3>新規品目登録</h3>
      <form @submit.prevent="registerItem" class="form-container">
        <!-- 分類選択エリア -->
        <div class="form-row">
          <label>
            大分類:
            <select v-model="selectedCategory" @change="onCategoryChange" required>
              <option value="">選択してください</option>
              <option v-for="c in categories" :key="c.category_id" :value="c.category_id">
                {{ c.category_id }} - {{ c.category_name }}
              </option>
            </select>
          </label>

          <label>
            中分類:
            <select v-model="selectedSubCategory" @change="onSubCategoryChange" :disabled="!subCategories.length" required>
              <option value="">選択してください</option>
              <option v-for="sc in subCategories" :key="sc.sub_category_id" :value="sc.sub_category_id">
                {{ sc.sub_category_id }} - {{ sc.sub_category_name }}
              </option>
            </select>
          </label>

          <label>
            小分類:
            <select v-model="newItem.small_category_id" @change="fetchNextID" :disabled="!smallCategories.length" required>
              <option value="">選択してください</option>
              <option v-for="sm in smallCategories" :key="sm.small_category_id" :value="sm.small_category_id">
                {{ sm.small_category_id }} - {{ sm.small_category_name }}
              </option>
            </select>
          </label>
        </div>

        <!-- 自動採番プレビュー -->
        <div class="form-row preview-row">
          <span>採番予定品目ID: <strong>{{ nextItemID || '小分類を選択してください' }}</strong></span>
        </div>

        <!-- 基本情報入力 -->
        <div class="form-row">
          <label>
            品名:
            <input type="text" v-model="newItem.item_name" placeholder="例: 三相誘導モータ 2.2kW" required />
          </label>
          <label>
            品目タイプ:
            <input type="text" v-model="newItem.item_type" placeholder="例: パーツ / 消耗品" />
          </label>
          <label>
            メーカー:
            <input type="text" v-model="newItem.maker" placeholder="例: ACME" />
          </label>
        </div>

        <div class="form-row">
          <label>
            型式 / メーカー品番:
            <input type="text" v-model="newItem.item_number" placeholder="例: MOT-22" />
          </label>
          <label>
            単位:
            <input type="text" v-model="newItem.unit" placeholder="個" required />
          </label>
          <label>
            売価 (円):
            <input type="number" v-model.number="newItem.selling_price" min="0" />
          </label>
          <label>
            発注点:
            <input type="number" v-model.number="newItem.reorder_point" min="0" />
          </label>
        </div>

        <div class="form-row checkbox-row">
          <label class="inline-label">
            <input type="checkbox" v-model="newItem.is_asset_managed" />
            個体管理（社内資産・シリアル管理）対象にする[cite: 4]
          </label>
        </div>

        <div class="form-row">
          <label class="full-width">
            補足・備考:
            <textarea v-model="newItem.notes" rows="2"></textarea>
          </label>
        </div>

        <button type="submit" class="btn-primary" :disabled="!newItem.small_category_id">登録実行</button>
      </form>
    </div>

    <!-- 品目一覧テーブル -->
    <div class="card">
      <h3>登録済み品目一覧</h3>
      <table class="data-table">
        <thead>
          <tr>
            <th>品目コード</th>
            <th>品名</th>
            <th>メーカー</th>
            <th>型式</th>
            <th>単位</th>
            <th>売価</th>
            <th>発注点</th>
            <th>個体管理</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.item_id">
            <td><strong>{{ item.item_id }}</strong></td>
            <td>{{ item.item_name }}</td>
            <td>{{ item.maker || '-' }}</td>
            <td>{{ item.item_number || '-' }}</td>
            <td>{{ item.unit }}</td>
            <td>¥{{ item.selling_price?.toLocaleString() }}</td>
            <td>{{ item.reorder_point }}</td>
            <td>
              <span v-if="item.is_asset_managed" class="badge badge-info">対象</span>
              <span v-else class="text-muted">対象外</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';

const items = ref([]);
const categories = ref([]);
const subCategories = ref([]);
const smallCategories = ref([]);

const selectedCategory = ref('');
const selectedSubCategory = ref('');
const nextItemID = ref('');

const newItem = ref({
  small_category_id: '',
  item_type: 'パーツ',
  maker: '',
  item_name: '',
  item_number: '',
  notes: '',
  unit: '個',
  selling_price: 0,
  reorder_point: 0,
  is_asset_managed: false
});

const fetchItems = async () => {
  const res = await fetch('/api/items');
  items.value = await res.json();
};

const fetchCategories = async () => {
  const res = await fetch('/api/categories');
  categories.value = await res.json();
};

const onCategoryChange = async () => {
  subCategories.value = [];
  smallCategories.value = [];
  selectedSubCategory.value = '';
  newItem.value.small_category_id = '';
  nextItemID.value = '';

  if (!selectedCategory.value) return;
  const res = await fetch(`/api/categories/sub?category_id=${selectedCategory.value}`);
  subCategories.value = await res.json();
};

const onSubCategoryChange = async () => {
  smallCategories.value = [];
  newItem.value.small_category_id = '';
  nextItemID.value = '';

  if (!selectedSubCategory.value) return;
  const res = await fetch(`/api/categories/small?sub_category_id=${selectedSubCategory.value}`);
  smallCategories.value = await res.json();
};

const fetchNextID = async () => {
  if (!newItem.value.small_category_id) {
    nextItemID.value = '';
    return;
  }
  const res = await fetch(`/api/items/next-id?small_category_id=${newItem.value.small_category_id}`);
  const data = await res.json();
  nextItemID.value = data.next_id;
};

const registerItem = async () => {
  const res = await fetch('/api/items', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json; charset=utf-8' },
    body: JSON.stringify(newItem.value)
  });

  if (res.ok) {
    alert('品目を登録しました');
    newItem.value = {
      small_category_id: newItem.value.small_category_id,
      item_type: 'パーツ',
      maker: '',
      item_name: '',
      item_number: '',
      notes: '',
      unit: '個',
      selling_price: 0,
      reorder_point: 0,
      is_asset_managed: false
    };
    fetchNextID();
    fetchItems();
  } else {
    const err = await res.text();
    alert('登録エラー: ' + err);
  }
};

onMounted(() => {
  fetchItems();
  fetchCategories();
});
</script>

<style scoped>
.item-manager { display: flex; flex-direction: column; gap: 20px; }
.form-container { display: flex; flex-direction: column; gap: 12px; margin-top: 10px; }
.form-row { display: flex; gap: 15px; flex-wrap: wrap; }
.form-row label { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; flex: 1; min-width: 180px; }
.form-row input[type="text"],
.form-row input[type="number"],
.form-row select,
.form-row textarea { padding: 6px 10px; border: 1px solid #ccc; border-radius: 4px; }
.preview-row { background: #e0f2fe; padding: 10px; border-radius: 4px; color: #0369a1; }
.checkbox-row { align-items: center; }
.inline-label { flex-direction: row !important; align-items: center; gap: 8px; cursor: pointer; }
.full-width { width: 100%; }
.badge-info { background: #dbeafe; color: #1e40af; padding: 2px 6px; border-radius: 4px; font-size: 0.8rem; }
.text-muted { color: #9ca3af; font-size: 0.85rem; }
</style>