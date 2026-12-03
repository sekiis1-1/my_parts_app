import { onBeforeUnmount, ref } from 'vue';

const LOADING_DELAY_MS = 300;

export function useCsvManager() {
  const targetType = ref('');
  const selectedFile = ref(null);
  const importCardRef = ref(null);
  const importResultMessage = ref('');
  const importResultType = ref('success'); // 'success' | 'warning' | 'error'
  const isUploading = ref(false);
  const isExporting = ref(false);
  const exportErrorMessage = ref('');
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

  const extractDownloadFileName = (contentDisposition, fallbackName) => {
    if (!contentDisposition) return fallbackName;
    const utf8Match = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i);
    if (utf8Match && utf8Match[1]) {
      try {
        return decodeURIComponent(utf8Match[1].trim());
      } catch {
        // デコード失敗時は通常パターンへフォールバック
      }
    }
    const plainMatch = contentDisposition.match(/filename="?([^";]+)"?/i);
    if (plainMatch && plainMatch[1]) {
      return plainMatch[1].trim();
    }
    return fallbackName;
  };

  const downloadCsv = async (type) => {
    if (!type || isExporting.value) return;

    isExporting.value = true;
    exportErrorMessage.value = '';

    try {
      const res = await fetch(`/api/csv/export?type=${encodeURIComponent(type)}`);
      if (!res.ok) {
        const errText = (await res.text()).trim();
        exportErrorMessage.value = errText || `エクスポートに失敗しました (HTTP ${res.status})`;
        return;
      }

      const blob = await res.blob();
      const fallbackName = type === 'all' ? 'all_tables_export.zip' : `${type}_export.csv`;
      const fileName = extractDownloadFileName(res.headers.get('Content-Disposition'), fallbackName);

      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', fileName);
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      URL.revokeObjectURL(url);
    } catch (err) {
      exportErrorMessage.value = 'エクスポート通信エラー: ' + err.message;
    } finally {
      isExporting.value = false;
    }
  };

  const resetForm = () => {
    selectedFile.value = null;
    targetType.value = '';
    importCardRef.value?.resetFileInput?.();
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

      const contentType = res.headers.get('content-type') || '';

      if (res.ok && contentType.includes('application/json')) {
        const data = await res.json();
        importResultType.value = data.status === 'warning' ? 'warning' : 'success';
        importResultMessage.value = data.message || 'CSVのインポートが完了しました';
        resetForm();
      } else {
        const resText = await res.text();
        const message =
          resText.trim() || (res.ok ? 'CSVのインポートが完了しました' : 'インポートに失敗しました');

        if (res.ok) {
          importResultType.value = 'success';
          importResultMessage.value = message;
          resetForm();
        } else {
          importResultType.value = 'error';
          importResultMessage.value = message;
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
    importCardRef,
    importResultMessage,
    importResultType,
    isUploading,
    isExporting,
    exportErrorMessage,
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