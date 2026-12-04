<template>
  <div v-if="isOpen && item" class="modal-overlay" @click.self="close">
    <div class="modal-card">
      <div class="modal-header">
        <h3>品目詳細情報 ({{ form.item_id }})</h3>
        <button @click="close" class="btn-close">×</button>
      </div>

      <div class="modal-body">
        <form @submit.prevent="save">
          <div class="form-grid">
            <div class="modal-field">
              <label>品目コード (ID):</label>
              <input type="text" :value="form.item_id" disabled class="input-disabled" />
            </div>

            <div class="modal-field">
              <label>小分類名:</label>
              <input type="text" :value="form.small_category_name || form.small_category_id" disabled class="input-disabled" />
            </div>

            <div class="modal-field">
              <label>品名:</label>
              <input type="text" v-model="form.item_name" :disabled="!isEditing" required />
            </div>

            <div class="modal-field">
              <label>メーカー:</label>
              <div>
                <select v-model="form.maker" :disabled="!isEditing" required>
                  <option value="">選択してください</option>
                  <option v-for="m in availableMakers" :key="m.maker_id" :value="m.maker_name">
                    {{ m.maker_name }}
                  </option>
                  <option value="__NEW__" class="option-new">+ 新規メーカーを登録する</option>
                </select>
                <input
                  v-if="isEditing && form.maker === '__NEW__'"
                  type="text"
                  v-model="customMakerName"
                  placeholder="新規メーカー名を入力"
                  class="mt-1"
                  required
                />
              </div>
            </div>

            <div class="modal-field">
              <label>品番 / 型式:</label>
              <input type="text" v-model="form.item_number" :disabled="!isEditing" />
            </div>

            <div class="modal-field">
              <label>品目タイプ:</label>
              <select v-model="form.item_type" :disabled="!isEditing" required>
                <option v-for="t in availableItemTypes" :key="t" :value="t">{{ t }}</option>
              </select>
            </div>

            <div class="modal-field">
              <label>単位:</label>
              <select v-model="form.unit" :disabled="!isEditing" required>
                <option v-for="u in availableUnits" :key="u" :value="u">{{ u }}</option>
              </select>
            </div>

            <div class="modal-field">
              <label>売価 (円):</label>
              <input type="number" v-model.number="form.selling_price" :disabled="!isEditing" min="0" />
            </div>

            <div class="modal-field">
              <label>売価更新日:</label>
              <input type="text" :value="formatDate(form.selling_price_updated_at)" disabled class="input-disabled" />
            </div>

            <div class="modal-field">
              <label>安全発注点:</label>
              <input type="number" v-model.number="form.reorder_point" :disabled="!isEditing" min="0" />
            </div>

            <div class="modal-field">
              <label>個体管理対象:</label>
              <select v-model="form.is_asset_managed" :disabled="!isEditing">
                <option :value="false">対象外 (通常消耗品)</option>
                <option :value="true">対象 (シリアル管理)</option>
              </select>
            </div>

            <div class="modal-field">
              <label>更新日時:</label>
              <input type="text" :value="formatDateTime(form.updated_at)" disabled class="input-disabled" />
            </div>

            <div class="modal-field full-width">
              <label>備考 / 補足:</label>
              <textarea v-model="form.notes" :disabled="!isEditing" rows="3"></textarea>
            </div>
          </div>

          <div v-if="errorMsg" class="error-msg-red">
            {{ errorMsg }}
          </div>

          <!-- モーダルフッターアクション -->
          <div class="modal-footer">
            <template v-if="!isEditing">
              <button type="button" @click="isEditing = true" class="btn-primary">
                ✏️ 編集する
              </button>
              <button type="button" @click="close" class="btn-secondary">
                閉じる
              </button>
            </template>
            <template v-else>
              <button type="submit" class="btn-success">
                💾 保存・更新
              </button>
              <button type="button" @click="cancel" class="btn-secondary">
                キャンセル
              </button>
            </template>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue';

const props = defineProps({
  isOpen: { type: Boolean, required: true },
  item: { type: Object, default: null },
  makers: { type: Array, default: () => [] }
});

const emit = defineEmits(['close', 'save']);

const DEFAULT_ITEM_TYPES = ['PARTS', 'SERVICE'];
const DEFAULT_UNITS = ['個', 'ケース', '式'];

const isEditing = ref(false);
const form = ref({});
const customMakerName = ref('');
const errorMsg = ref('');

const availableMakers = computed(() => {
  if (!form.value.maker || form.value.maker === '__NEW__') {
    return props.makers;
  }
  const exists = props.makers.some((m) => m.maker_name === form.value.maker);
  if (exists) return props.makers;
  return [{ maker_id: '__EXISTING__', maker_name: form.value.maker }, ...props.makers];
});

const availableItemTypes = computed(() => {
  if (form.value.item_type && !DEFAULT_ITEM_TYPES.includes(form.value.item_type)) {
    return [form.value.item_type, ...DEFAULT_ITEM_TYPES];
  }
  return DEFAULT_ITEM_TYPES;
});

const availableUnits = computed(() => {
  if (form.value.unit && !DEFAULT_UNITS.includes(form.value.unit)) {
    return [form.value.unit, ...DEFAULT_UNITS];
  }
  return DEFAULT_UNITS;
});

// 親から渡された item が変更されたら、ローカルの編集用フォームにディープコピーする
watch(() => props.item, (newItem) => {
  if (newItem) {
    form.value = JSON.parse(JSON.stringify(newItem));
    customMakerName.value = '';
    errorMsg.value = '';
    isEditing.value = false;
  }
}, { immediate: true });

const close = () => {
  isEditing.value = false;
  errorMsg.value = '';
  emit('close');
};

const cancel = () => {
  if (props.item) {
    form.value = JSON.parse(JSON.stringify(props.item));
  }
  customMakerName.value = '';
  errorMsg.value = '';
  isEditing.value = false;
};

const save = () => {
  errorMsg.value = '';
  emit('save', {
    formValue: form.value,
    customMakerName: customMakerName.value,
    onSuccess: () => {
      isEditing.value = false;
      customMakerName.value = '';
      errorMsg.value = '';
    },
    onError: (msg) => {
      errorMsg.value = msg;
    }
  });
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
</script>

<style scoped>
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

.btn-primary { background: #2563eb; color: #fff; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer; font-weight: 500; }
.btn-success { background: #16a34a; color: #fff; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer; font-weight: 500; }
.btn-secondary { background: #64748b; color: #fff; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer; font-weight: 500; }
.option-new { font-weight: bold; color: #2563eb; }
.mt-1 { margin-top: 4px; }
.error-msg-red { color: #dc2626; background-color: #fef2f2; border: 1px solid #fca5a5; padding: 10px 14px; border-radius: 4px; font-size: 0.9rem; font-weight: bold; margin-top: 14px; }
</style>