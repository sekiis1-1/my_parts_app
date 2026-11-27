import { onBeforeUnmount, ref } from 'vue';

const LOADING_DELAY_MS = 300;

export function useCsvManager() {
  const targetType = ref('');
  const selectedFile = ref(null);
  const fileInputRef = ref(null);
  const importResultMessage = ref('');
  const importResultType = ref('success'); // 'success' | 'warning' | 'error'
  const isUploading = ref(false);
  const showLoadingIndicator = ref(false);
  const elapsedSeconds = ref(0);
  const isExportExpanded = ref(false);

  let delayTimerId = null;
  let elapsedTimerId = null;

  const clearLoadingTimers = () => {
    if (delayTimerId !== null) {
      clearTimeout(delayTimerId);
      delayTimerId = null;
    }
    if (elapsedTimerId !== null) {
      clearInterval(elapsedTimerId);
      elapsedTimerId = null;
    }
  };

  const stopLoadingState = () => {
    clearLoadingTimers();
    isUploading.value = false;
    showLoadingIndicator.value = false;
    elapsedSeconds.value = 0;
  };

  const startLoadingState = () => {
    stopLoadingState();
    isUploading.value = true;

    delayTimerId = setTimeout(() => {
      if (!isUploading.value) return;
      showLoadingIndicator.value = true;
      elapsedSeconds.value = 0;

      elapsedTimerId = setInterval(() => {
        elapsedSeconds.value += 1;
      }, 1000);
    }, LOADING_DELAY_MS);
  };

  onBeforeUnmount(() => {
    stopLoadingState();
  });

  const handleFileChange = (event) => {
    const files = event?.target?.files;
    if (files && files.length > 0) {
      selectedFile.value = files[0];
    } else {
      selectedFile.value = null;
    }
  };

  const toggleExportExpanded = () => {
    isExportExpanded.value = !isExportExpanded.value;
  };

  const downloadCsv = (type) => {
    if (!type) return;
    window.location.href = `/api/csv/export?type=${encodeURIComponent(type)}`;
  };

  const resetForm = () => {
    selectedFile.value = null;
    targetType.value = '';
    if (fileInputRef.value) {
      fileInputRef.value.value = '';
    }
  };

  const uploadCsv = async () => {
    if (!selectedFile.value || !targetType.value || isUploading.value) return;

    importResultMessage.value = '';
    startLoadingState();

    const formData = new FormData();
    formData.append('file', selectedFile.value);
    formData.append('type', targetType.value);

    try {
      const res = await fetch('/api/csv/import', {
        method: 'POST',
        body: formData
      });

      const resText = await res.text();
      const message =
        resText.trim() || (res.ok ? 'CSVのインポートが完了しました' : 'インポートに失敗しました');

      if (res.ok) {
        importResultType.value = 'success';
        importResultMessage.value = message;
        resetForm();
      } else {
        const hasPartialSuccess =
          message.includes('登録完了:') && !message.includes('登録完了: 0 件');
        importResultType.value = hasPartialSuccess ? 'warning' : 'error';
        importResultMessage.value = message;
        if (hasPartialSuccess) {
          resetForm();
        }
      }
    } catch (err) {
      importResultType.value = 'error';
      importResultMessage.value = '通信エラーが発生しました: ' + err.message;
    } finally {
      stopLoadingState();
    }
  };

  return {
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
    resetForm,
    uploadCsv
  };
}