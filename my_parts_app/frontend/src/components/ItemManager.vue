<template>
  <div class="item-manager">
    <h2>品目（パーツ）管理</h2>

    <!-- 新規品目登録カード (トグル展開式) -->
    <div class="card">
      <div class="card-header-flex">
        <h3>新規品目登録</h3>
        <button @click="toggleShowRegister" class="btn-secondary btn-sm">
          {{ showRegisterForm ? '▲ フォームを閉じる' : '＋ 新規品目登録を開く' }}
        </button>
      </div>

      <form v-if="showRegisterForm" @submit.prevent="registerItem" class="form-container">
        <!-- ★ 既存品目をベースにする検索・予測変換エリア -->
        <div class="autocomplete-box">
          <label class="autocomplete-label">
            🔍 既存品目をベースにしてコピー作成 (オプション):
            <input
              type="text"
              v-model="baseSearchQuery"
              @input="onBaseSearchInput"
              placeholder="品名や型式を入力して過去の品目を候補表示..."
              class="input-text"
              autocomplete="off"
            />
          </label>
          <!-- 予測変換風の候補リスト -->
          <ul v-if="showSuggestions && filteredSuggestions.length > 0" class="suggestions-list">
            <li
              v-for="item in filteredSuggestions"
              :key="item.item_id"
              @click="selectBaseItem(item)"
              class="suggestion-item"
            >
              <span class="sugg-id">[{{ item.item_id }}]</span>
              <span class="sugg-name"><strong>{{ item.item_name }}</strong></span>
              <span class="sugg-sub">({{ item.maker || 'メーカー不明' }} / {{ item.item_number || '型式なし' }})</span>
            </li>
          </ul>
        </div>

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
          
          <!-- ★ 品目タイプ プルダウン化 -->
          <label>
            品目タイプ:
            <select v-model="newItem.item_type" required>
              <option value="パーツ">パーツ</option>
              <option value="サービス">サービス</option>
            </select>
          </label>

          <!-- ★ メーカー選択 ＆ 新規登録対応 -->
          <label>
            メーカー:
            <select v-model="newItem.maker" required>
              <option value="">選択してください</option>
              <option v-for="m in makers" :key="m.maker_id" :value="m.maker_name">
                {{ m.maker_name }}
              </option>
              <option value="__NEW__" class="option-new">+ 新規メーカーを登録する</option>
            </select>
            <input
              v-if="newItem.maker === '__NEW__'"
              type="text"
              v-model="customMakerName"
              placeholder="新規メーカー名を入力"
              class="mt-1"
              required
            />
          </label>
        </div>

        <div class="form-row">
          <label>
            型式 / メーカー品番:
            <input type="text" v-model="newItem.item_number" placeholder="例: MOT-22" />
          </label>
          
          <!-- ★ 単位 プルダウン化 -->
          <label>
            単位:
            <select v-model="newItem.unit" required>
              <option value="個">個</option>
              <option value="ケース">ケース</option>
              <option value="式">式</option>
            </select>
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
            個体管理（社内資産・シリアル管理）対象にする
          </label>
        </div>

        <div class="form-row">
          <label class="full-width">
            補足・備考:
            <textarea v-model="newItem.notes" rows="2"></textarea>
          </label>
        </div>

        <!-- 重複エラーメッセージ表示（赤字） -->
        <div v-if="duplicateErrorMsg" class="error-msg-red">
          {{ duplicateErrorMsg }}
        </div>

        <button type="submit" class="btn-primary" :disabled="!newItem.small_category_id">登録実行</button>
      </form>
    </div>

    <!-- 検索・ソート・CSV出力 コントロールパネル -->
    <div class="card control-panel">
      <div class="search-filter-box">
        <!-- 類似検索 -->
        <div class="form-group search-group">
          <label>類似検索 (コード/品名/メーカー/型式/備考/小分類):</label>
          <input
            type="text"
            v-model="searchQuery"
            placeholder="キーワードを入力して絞り込み..."
            class="input-text"
          />
        </div>

        <!-- メーカーフィルター -->
        <div class="form-group">
          <label>メーカー絞り込み:</label>
          <select v-model="selectedMaker" class="input-select">
            <option value="">すべてのメーカー</option>
            <option v-for="m in uniqueMakers" :key="m" :value="m">{{ m }}</option>
          </select>
        </div>

        <!-- 並び替え順 -->
        <div class="form-group">
          <label>並び替え順:</label>
          <select v-model="sortKey" class="input-select">
            <option value="item_id_asc">品目コード (昇順)</option>
            <option value="item_id_desc">品目コード (降順)</option>
            <option value="item_name_asc">品名 (昇順)</option>
            <option value="maker_asc">メーカー (昇順)</option>
            <option value="small_category_asc">小分類名 (昇順)</option>
            <option value="selling_price_desc">売価 (高い順)</option>
            <option value="selling_price_asc">売価 (安い順)</option>
            <option value="updated_at_desc">更新日時 (新しい順)</option>
          </select>
        </div>
      </div>

      <div class="action-bar">
        <span class="count-badge">該当件数: {{ displayItems.length }} / {{ items.length }} 件</span>
        <button @click="exportCurrentListToCSV" class="btn-success">
          📥 表示中のリストをCSV出力
        </button>
      </div>
    </div>

    <!-- 登録済み品目一覧テーブル -->
    <div class="card">
      <h3>登録済み品目一覧</h3>
      <div class="table-responsive">
        <table class="data-table">
          <thead>
            <tr>
              <th>ID (品目コード)</th>
              <th>小分類名</th>
              <th>メーカー</th>
              <th>品名</th>
              <th>品番/型式</th>
              <th>備考</th>
              <th>単位</th>
              <th>売価</th>
              <th>売価更新日</th>
              <th>更新日時</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in displayItems" :key="item.item_id">
              <td><strong>{{ item.item_id }}</strong></td>
              <td>{{ item.small_category_name || item.small_category_id }}</td>
              <td>{{ item.maker || '-' }}</td>
              <td>{{ item.item_name }}</td>
              <td>{{ item.item_number || '-' }}</td>
              <td>{{ item.notes ? (item.notes.length > 20 ? item.notes.slice(0, 20) + '...' : item.notes) : '-' }}</td>
              <td>{{ item.unit || '個' }}</td>
              <td>¥{{ (item.selling_price || 0).toLocaleString() }}</td>
              <td>{{ formatDate(item.selling_price_updated_at) }}</td>
              <td v-html="formatDateTimeMultiline(item.updated_at)"></td>
              <td>
                <button @click="openDetailModal(item)" class="btn-sm btn-info">
                  👁 詳細
                </button>
              </td>
            </tr>
            <tr v-if="displayItems.length === 0">
              <td colspan="11" class="text-center">該当する品目がありません。</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 品目詳細・編集モーダル -->
    <div v-if="selectedItem" class="modal-overlay" @click.self="closeDetailModal">
      <div class="modal-card">
        <div class="modal-header">
          <h3>品目詳細情報 ({{ selectedItem.item_id }})</h3>
          <button @click="closeDetailModal" class="btn-close">×</button>
        </div>

        <div class="modal-body">
          <form @submit.prevent="saveItemChanges">
            <div class="form-grid">
              <div class="modal-field">
                <label>品目コード (ID):</label>
                <input type="text" :value="editForm.item_id" disabled class="input-disabled" />
              </div>

              <div class="modal-field">
                <label>小分類名:</label>
                <input type="text" :value="editForm.small_category_name || editForm.small_category_id" disabled class="input-disabled" />
              </div>

              <div class="modal-field">
                <label>品名:</label>
                <input type="text" v-model="editForm.item_name" :disabled="!isEditing" required />
              </div>

              <!-- ★ 編集モーダル: メーカー選択 (makers.maker_name) -->
              <div class="modal-field">
                <label>メーカー:</label>
                <select v-model="editForm.maker" :disabled="!isEditing" required>
                  <option value="">選択してください</option>
                  <option v-for="m in makers" :key="m.maker_id" :value="m.maker_name">
                    {{ m.maker_name }}
                  </option>
                </select>
              </div>

              <div class="modal-field">
                <label>品番 / 型式:</label>
                <input type="text" v-model="editForm.item_number" :disabled="!isEditing" />
              </div>

              <!-- ★ 編集モーダル: 品目タイプ プルダウン -->
              <div class="modal-field">
                <label>品目タイプ:</label>
                <select v-model="editForm.item_type" :disabled="!isEditing" required>
                  <option value="パーツ">パーツ</option>
                  <option value="サービス">サービス</option>
                </select>
              </div>

              <!-- ★ 編集モーダル: 単位 プルダウン -->
              <div class="modal-field">
                <label>単位:</label>
                <select v-model="editForm.unit" :disabled="!isEditing" required>
                  <option value="個">個</option>
                  <option value="ケース">ケース</option>
                  <option value="式">式</option>
                </select>
              </div>

              <div class="modal-field">
                <label>売価 (円):</label>
                <input type="number" v-model.number="editForm.selling_price" :disabled="!isEditing" min="0" />
              </div>

              <div class="modal-field">
                <label>売価更新日:</label>
                <input type="text" :value="formatDate(editForm.selling_price_updated_at)" disabled class="input-disabled" />
              </div>

              <div class="modal-field">
                <label>安全発注点:</label>
                <input type="number" v-model.number="editForm.reorder_point" :disabled="!isEditing" min="0" />
              </div>

              <div class="modal-field">
                <label>個体管理対象:</label>
                <select v-model="editForm.is_asset_managed" :disabled="!isEditing">
                  <option :value="false">対象外 (通常消耗品)</option>
                  <option :value="true">対象 (シリアル管理)</option>
                </select>
              </div>

              <div class="modal-field">
                <label>更新日時:</label>
                <input type="text" :value="formatDateTime(editForm.updated_at)" disabled class="input-disabled" />
              </div>

              <div class="modal-field full-width">
                <label>備考 / 補足:</label>
                <textarea v-model="editForm.notes" :disabled="!isEditing" rows="3"></textarea>
              </div>
            </div>

            <!-- モーダルフッターアクション -->
            <div class="modal-footer">
              <template v-if="!isEditing">
                <button type="button" @click="isEditing = true" class="btn-primary">
                  ✏️ 編集する
                </button>
                <button type="button" @click="closeDetailModal" class="btn-secondary">
                  閉じる
                </button>
              </template>
              <template v-else>
                <button type="submit" class="btn-success">
                  💾 保存・更新
                </button>
                <button type="button" @click="cancelEditing" class="btn-secondary">
                  キャンセル
                </button>
              </template>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue';
import { fetchMakers, createMaker } from '../api.js';

const items = ref([]);
const categories = ref([]);
const subCategories = ref([]);
const smallCategories = ref([]);
const makers = ref([]);

const selectedCategory = ref('');
const selectedSubCategory = ref('');
const nextItemID = ref('');
const customMakerName = ref('');

// 検索・ソート用ステート
const searchQuery = ref('');
const selectedMaker = ref('');
const sortKey = ref('item_id_asc');

// 詳細・編集モーダル用ステート
const selectedItem = ref(null);
const isEditing = ref(false);
const editForm = ref({});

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

// ベース検索（予測変換用）ステート
const baseSearchQuery = ref('');
const showSuggestions = ref(false);
const filteredSuggestions = ref([]);
// エラーメッセージ用ステート
const duplicateErrorMsg = ref('');
const showRegisterForm = ref(false);
// テキストの正規化ヘルパー（全角スペースを半角にし、前後の空白を削除）
const normalizeText = (str) => {
  if (!str) return '';
  return str.replace(/ /g, ' ').trim();
};
// 入力時の予測変換絞り込み
const onBaseSearchInput = () => {
  const q = baseSearchQuery.value.trim().toLowerCase();
  if (q === '') {
    filteredSuggestions.value = [];
    showSuggestions.value = false;
    return;
  }

  filteredSuggestions.value = items.value.filter(item => 
    (item.item_id && item.item_id.toLowerCase().includes(q)) ||
    (item.item_name && item.item_name.toLowerCase().includes(q)) ||
    (item.maker && item.maker.toLowerCase().includes(q)) ||
    (item.item_number && item.item_number.toLowerCase().includes(q))
  ).slice(0, 10); // 上位10件まで表示

  showSuggestions.value = true;
};

// 予測変換候補を選択したとき、各情報を newItem に反映する
const selectBaseItem = async (item) => {
  baseSearchQuery.value = `${item.item_id} - ${item.item_name}`;
  showSuggestions.value = false;

  // 品名に「（コピー）」を付与せず、そのままコピー
  newItem.value.item_name = item.item_name || '';
  newItem.value.maker = item.maker || '';
  newItem.value.item_number = item.item_number || '';
  newItem.value.item_type = item.item_type || 'パーツ';
  newItem.value.unit = item.unit || '個';
  newItem.value.selling_price = item.selling_price || 0;
  newItem.value.reorder_point = item.reorder_point || 0;
  newItem.value.is_asset_managed = item.is_asset_managed || false;
  newItem.value.notes = item.notes || '';

  // 小分類・中分類・大分類の連動を逆引きして選択状態にする
  if (item.small_category_id) {
    newItem.value.small_category_id = item.small_category_id;

    for (const c of categories.value) {
      const subRes = await fetch(`/api/categories/sub?category_id=${c.category_id}`);
      const subs = await subRes.json();
      for (const sc of subs) {
        const smallRes = await fetch(`/api/categories/small?sub_category_id=${sc.sub_category_id}`);
        const smalls = await smallRes.json();
        const found = smalls.find(sm => sm.small_category_id === item.small_category_id);
        if (found) {
          selectedCategory.value = c.category_id;
          subCategories.value = subs;
          selectedSubCategory.value = sc.sub_category_id;
          smallCategories.value = smalls;
          newItem.value.small_category_id = item.small_category_id;
          fetchNextID();
          return;
        }
      }
    }
  }
};

// フォームリセット時にもエラーをクリア
const resetNewItemForm = () => {
  newItem.value = {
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
  };
  baseSearchQuery.value = '';
  showSuggestions.value = false;
  duplicateErrorMsg.value = '';
  selectedCategory.value = '';
  selectedSubCategory.value = '';
  smallCategories.value = [];
  subCategories.value = [];
  nextItemID.value = '';
  customMakerName.value = '';
};

// 新規登録フォームの開閉トグル
const toggleShowRegister = () => {
  showRegisterForm.value = !showRegisterForm.value;
  if (!showRegisterForm.value) {
    resetNewItemForm();
  }
};
// 日付フォーマットヘルパー
const formatDate = (dateStr) => {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return '-';
  return d.toLocaleDateString('ja-JP');
};

const formatDateTime = (dateStr) => {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return '-';
  return d.toLocaleString('ja-JP');
};

// 年月日と時間の間で改行するフォーマット関数
const formatDateTimeMultiline = (dateStr) => {
  if (!dateStr) return '-';
  const d = new Date(dateStr);
  if (isNaN(d.getTime())) return '-';
  const datePart = d.toLocaleDateString('ja-JP');
  const timePart = d.toLocaleTimeString('ja-JP', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
  return `${datePart}<br>${timePart}`;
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

// ユニークなメーカーリスト
const uniqueMakers = computed(() => {
  const list = items.value.map(i => i.maker).filter(m => m && m.trim() !== '');
  return [...new Set(list)].sort();
});

// ★ 検索・ソートを適用した表示用リスト
const displayItems = computed(() => {
  let result = [...items.value];

  // 1. 類似検索 (あいまい検索)
  if (searchQuery.value.trim() !== '') {
    const q = searchQuery.value.toLowerCase().trim();
    result = result.filter(item => 
      (item.item_id && item.item_id.toLowerCase().includes(q)) ||
      (item.item_name && item.item_name.toLowerCase().includes(q)) ||
      (item.maker && item.maker.toLowerCase().includes(q)) ||
      (item.item_number && item.item_number.toLowerCase().includes(q)) ||
      (item.notes && item.notes.toLowerCase().includes(q)) ||
      (item.small_category_name && item.small_category_name.toLowerCase().includes(q))
    );
  }

  // 2. メーカー絞り込み
  if (selectedMaker.value !== '') {
    result = result.filter(item => item.maker === selectedMaker.value);
  }

  // 3. ソート順適用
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

// ★ 現在表示中のリストをCSVエクスポート
const exportCurrentListToCSV = () => {
  if (displayItems.value.length === 0) {
    alert('出力対象のデータがありません。');
    return;
  }

  const headers = ['品目コード', '小分類名', 'メーカー', '品名', '品番/型式', '単位', '標準売価', '売価更新日', '安全発注点', '個体管理対象', '備考', '更新日時'];
  
  const csvRows = displayItems.value.map(item => [
    `"${(item.item_id || '').replace(/"/g, '""')}"`,
    `"${(item.small_category_name || item.small_category_id || '').replace(/"/g, '""')}"`,
    `"${(item.maker || '').replace(/"/g, '""')}"`,
    `"${(item.item_name || '').replace(/"/g, '""')}"`,
    `"${(item.item_number || '').replace(/"/g, '""')}"`,
    `"${(item.unit || '個').replace(/"/g, '""')}"`,
    item.selling_price || 0,
    `"${formatDate(item.selling_price_updated_at)}"`,
    item.reorder_point || 0,
    item.is_asset_managed ? '対象' : '対象外',
    `"${(item.notes || '').replace(/"/g, '""')}"`,
    `"${formatDateTime(item.updated_at)}"`
  ].join(','));

  const bom = '\uFEFF';
  const csvContent = bom + [headers.join(','), ...csvRows].join('\r\n');

  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.setAttribute('download', `items_list_${new Date().toISOString().slice(0,10)}.csv`);
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
};

// 詳細モーダル操作
const openDetailModal = (item) => {
  selectedItem.value = item;
  editForm.value = JSON.parse(JSON.stringify(item));
  isEditing.value = false;
};

const closeDetailModal = () => {
  selectedItem.value = null;
  isEditing.value = false;
};

const cancelEditing = () => {
  editForm.value = JSON.parse(JSON.stringify(selectedItem.value));
  isEditing.value = false;
};

// 編集保存処理
const saveItemChanges = async () => {
  try {
    // 売価が変更されている場合、フロント側でも更新日をセット
    if (selectedItem.value && selectedItem.value.selling_price !== editForm.value.selling_price) {
      editForm.value.selling_price_updated_at = new Date().toISOString();
    }

    const res = await fetch('/api/items', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: JSON.stringify(editForm.value)
    });

    if (res.ok) {
      alert('品目情報を更新しました。');
      selectedItem.value = JSON.parse(JSON.stringify(editForm.value));
      isEditing.value = false;
      fetchItems();
    } else {
      const errText = await res.text();
      alert('更新エラー: ' + errText);
    }
  } catch (err) {
    alert('通信エラーが発生しました: ' + err.message);
  }
};

const registerItem = async () => {
  duplicateErrorMsg.value = ''; // エラー初期化

  const trimmedName = normalizeText(newItem.value.item_name);
  const trimmedNumber = normalizeText(newItem.value.item_number);

  if (!trimmedName) {
    alert('品名は必須です。');
    return;
  }

  // ★ [品名] と [型式 / メーカー品番] の重複チェック (全角半角スペースの揺れを考慮)
  const isDuplicate = items.value.some(existing => {
    const existingName = normalizeText(existing.item_name);
    const existingNumber = normalizeText(existing.item_number);
    return existingName === trimmedName && existingNumber === trimmedNumber;
  });

  if (isDuplicate) {
    duplicateErrorMsg.value = `[品名: ${trimmedName}] と [型式 / メーカー品番: ${trimmedNumber || 'なし'}] が同一の品目がすでに登録されています。`;
    return; // 登録処理に進まず中断
  }

  // 新規メーカー（__NEW__）の登録処理
  if (newItem.value.maker === '__NEW__') {
    if (!customMakerName.value.trim()) {
      alert('新規メーカー名を入力してください');
      return;
    }
    try {
      const created = await createMaker({ maker_name: customMakerName.value.trim() });
      newItem.value.maker = created.maker_name;
      await loadMakers();
    } catch (err) {
      alert('メーカー登録に失敗しました: ' + err.message);
      return;
    }
  }

  // 正規化された値をセットして送信
  newItem.value.item_name = trimmedName;
  newItem.value.item_number = trimmedNumber;

  const res = await fetch('/api/items', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json; charset=utf-8' },
    body: JSON.stringify(newItem.value)
  });

  if (res.ok) {
    alert('品目を登録しました');
    resetNewItemForm();
    fetchItems();
  } else {
    const errText = await res.text();
    duplicateErrorMsg.value = errText;
  }
};

onMounted(() => {
  fetchItems();
  fetchCategories();
  loadMakers();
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
.option-new { font-weight: bold; color: #2563eb; }
.mt-1 { margin-top: 4px; }

/* コントロールパネル・検索ソート */
.control-panel { padding: 16px; display: flex; flex-direction: column; gap: 12px; background: #f8fafc; border: 1px solid #e2e8f0; }
.search-filter-box { display: flex; gap: 15px; flex-wrap: wrap; }
.search-group { flex: 2; min-width: 280px; }
.input-text, .input-select { width: 100%; padding: 6px 10px; border: 1px solid #cbd5e1; border-radius: 4px; }
.action-bar { display: flex; justify-content: space-between; align-items: center; border-top: 1px solid #e2e8f0; padding-top: 12px; }
.count-badge { font-weight: 600; color: #475569; font-size: 0.9rem; }

/* 画面縮小時は横スクロールで綺麗に保護するレスポンシブ対応 */
.table-responsive { width: 100%; overflow-x: auto; -webkit-overflow-scrolling: touch; border: 1px solid #e2e8f0; border-radius: 6px; }
.data-table { width: 100%; min-width: 980px; border-collapse: collapse; table-layout: auto; }
.data-table th, .data-table td {
  font-size: 0.78rem;
  padding: 8px 6px;
  vertical-align: middle;
  white-space: normal;
  word-break: break-all;
}

/* 赤字エラーメッセージ用スタイル */
.error-msg-red {
  color: #dc2626;
  background-color: #fef2f2;
  border: 1px solid #fca5a5;
  padding: 10px 14px;
  border-radius: 4px;
  font-size: 0.9rem;
  font-weight: bold;
  margin-bottom: 10px;
}

/* 改行禁止を指定する列 (ID, メーカー, 売価, 売価更新日, 操作) */
.data-table th:nth-child(1), .data-table td:nth-child(1), /* ID */
.data-table th:nth-child(3), .data-table td:nth-child(3), /* メーカー */
.data-table th:nth-child(8), .data-table td:nth-child(8), /* 売価 */
.data-table th:nth-child(9), .data-table td:nth-child(9), /* 売価更新日 */
.data-table th:nth-child(11), .data-table td:nth-child(11) /* 操作 */ {
  white-space: nowrap;
}

/* 更新日時は改行を許可するため nowrap を外す */
.data-table th:nth-child(10), .data-table td:nth-child(10) {
  white-space: normal;
  text-align: center;
}

/* 各列の幅割り当て */
.data-table th:nth-child(1), .data-table td:nth-child(1) { width: 100px; }   /* ID */
.data-table th:nth-child(2), .data-table td:nth-child(2) { width: 90px; }    /* 小分類名 */
.data-table th:nth-child(3), .data-table td:nth-child(3) { width: 90px; }    /* メーカー */
.data-table th:nth-child(4), .data-table td:nth-child(4) { width: 120px; }   /* 品名 */
.data-table th:nth-child(5), .data-table td:nth-child(5) { width: 90px; }    /* 品番/型式 */
.data-table th:nth-child(6), .data-table td:nth-child(6) { width: 100px; }   /* 備考 */
.data-table th:nth-child(7), .data-table td:nth-child(7) { width: 50px; text-align: center; } /* 単位 */
.data-table th:nth-child(8), .data-table td:nth-child(8) { width: 80px; text-align: right; }  /* 売価 */
.data-table th:nth-child(9), .data-table td:nth-child(9) { width: 80px; text-align: center; } /* 売価更新日 */
.data-table th:nth-child(10), .data-table td:nth-child(10) { width: 95px; }  /* 更新日時 */
.data-table th:nth-child(11), .data-table td:nth-child(11) { width: 70px; text-align: center; }/* 操作 */

.text-center { text-align: center; color: #64748b; padding: 20px !important; }

/* モーダルレイアウト（ラベル左固定 ＆ テキストボックスを右端まで綺麗に配置） */
.modal-overlay { position: fixed; top: 0; left: 0; width: 100vw; height: 100vh; background: rgba(0,0,0,0.5); display: flex; justify-content: center; align-items: center; z-index: 1000; }
.modal-card { background: #fff; border-radius: 8px; width: 750px; max-width: 95%; max-height: 90vh; overflow-y: auto; padding: 24px; box-shadow: 0 10px 25px rgba(0,0,0,0.2); }
.modal-header { display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid #e2e8f0; padding-bottom: 12px; margin-bottom: 16px; }
.modal-header h3 { margin: 0; font-size: 1.1rem; }
.btn-close { background: none; border: none; font-size: 1.5rem; cursor: pointer; color: #64748b; }

.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px 20px; }
.modal-field { display: grid; grid-template-columns: 105px 1fr; align-items: center; gap: 8px; }
.modal-field.full-width { grid-column: span 2; grid-template-columns: 105px 1fr; }
.modal-field label { font-size: 0.85rem; font-weight: 500; color: #334155; white-space: nowrap; }
.modal-field input, .modal-field select, .modal-field textarea { width: 100%; padding: 6px 10px; border: 1px solid #cbd5e1; border-radius: 4px; font-size: 0.9rem; }

.input-disabled { background-color: #f1f5f9; color: #64748b; cursor: not-allowed; }
.modal-footer { display: flex; justify-content: flex-end; gap: 12px; margin-top: 20px; border-top: 1px solid #e2e8f0; padding-top: 16px; }

.btn-sm { padding: 4px 8px; font-size: 0.78rem; border-radius: 4px; cursor: pointer; border: none; }
.btn-info { background: #0284c7; color: #fff; }
.btn-success { background: #16a34a; color: #fff; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer; font-weight: 500; }
.btn-secondary { background: #64748b; color: #fff; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer; font-weight: 500; }
.card-header-flex { display: flex; justify-content: space-between; align-items: center; }
.btn-sm { padding: 4px 10px; font-size: 0.85rem; border-radius: 4px; cursor: pointer; border: none; }

/* 予測変換オートコンプリート用スタイル */
.autocomplete-box { position: relative; background: #f0f9ff; padding: 12px; border-radius: 6px; border: 1px solid #bae6fd; margin-bottom: 10px; }
.autocomplete-label { display: flex; flex-direction: column; gap: 4px; font-size: 0.9rem; font-weight: 600; color: #0369a1; }
.suggestions-list { position: absolute; top: 100%; left: 0; right: 0; background: #fff; border: 1px solid #cbd5e1; border-radius: 4px; max-height: 200px; overflow-y: auto; z-index: 50; list-style: none; margin: 2px 0 0 0; padding: 0; box-shadow: 0 4px 6px rgba(0,0,0,0.1); }
.suggestion-item { padding: 8px 12px; font-size: 0.85rem; cursor: pointer; border-bottom: 1px solid #f1f5f9; display: flex; gap: 8px; align-items: center; }
.suggestion-item:hover { background: #e0f2fe; }
.sugg-id { color: #2563eb; font-weight: bold; }
.sugg-name { color: #1e293b; }
.sugg-sub { color: #64748b; font-size: 0.8rem; margin-left: auto; }
</style>