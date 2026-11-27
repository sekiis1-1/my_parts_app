<script setup>
import { useCsvManager } from '@/composables/useCsvManager';
import CsvExportCard from './CsvExportCard.vue';
import CsvImportCard from './CsvImportCard.vue';

const {
  targetType,
  selectedFile,
  fileInputRef,
  importResultMessage,
  importResultType,
  isUploading,
  showLoadingIndicator,
  elapsedSeconds,
  isExportExpanded,
  handleFileChange,
  toggleExportExpanded,
  downloadCsv,
  uploadCsv
} = useCsvManager();
</script>

<template>
  <div class="csv-manager">
    <h2>CSV一括データ管理</h2>

    <CsvExportCard
      :is-expanded="isExportExpanded"
      @toggle="toggleExportExpanded"
      @export="downloadCsv"
    />

    <CsvImportCard
      v-model:target-type="targetType"
      v-model:file-input-ref="fileInputRef"
      :selected-file="selectedFile"
      :is-uploading="isUploading"
      :show-loading-indicator="showLoadingIndicator"
      :elapsed-seconds="elapsedSeconds"
      :import-result-message="importResultMessage"
      :import-result-type="importResultType"
      @file-change="handleFileChange"
      @submit="uploadCsv"
    />
  </div>
</template>

<style scoped>
.csv-manager {
  display: flex;
  flex-direction: column;
  gap: 20px;
}
</style>