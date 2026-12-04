// Общие взаимодействия макетов. Авторизации, API и расчётов здесь нет.
const dialog = document.getElementById('error-dialog');
function openMessage(title, message, context) {
  document.getElementById('error-title').textContent = title;
  document.getElementById('error-message').textContent = message;
  document.getElementById('error-context').textContent = context;
  dialog.showModal();
}
document.getElementById('error-preview')?.addEventListener('click', () => {
  openMessage('Не удалось загрузить файл',
    'В файле обнаружена ошибка формата JSON. Проверьте его содержимое и попробуйте загрузить снова.',
    'Пример сообщения, не реальная ошибка. Рабочие данные не изменены.');
});
dialog?.querySelectorAll('[data-close-dialog]').forEach(button => {
  button.addEventListener('click', () => dialog.close());
});
const fileInput = document.getElementById('dataset-file');
const selectedFile = document.getElementById('selected-file');
const uploadStatus = document.getElementById('upload-status');
function previewFile(file) {
  if (!file.name.toLowerCase().endsWith('.json')) {
    openMessage('Нужен файл JSON', 'Выберите файл с расширением .json. Проверка содержимого появится после подключения обработки.', 'Предыдущий выбор файла сохранён. Данные не изменены.');
    return;
  }
  document.getElementById('selected-name').textContent = file.name;
  document.getElementById('selected-size').textContent = new Intl.NumberFormat('ru-RU').format(file.size) + ' байт';
  selectedFile.hidden = false;
  uploadStatus.textContent = 'Содержимое не проверено. Данные не импортированы.';
}
document.getElementById('choose-file')?.addEventListener('click', () => fileInput.click());
fileInput?.addEventListener('change', () => {
  if (fileInput.files[0]) previewFile(fileInput.files[0]);
  fileInput.value = '';
});
document.getElementById('remove-file')?.addEventListener('click', () => {
  fileInput.value = '';
  selectedFile.hidden = true;
  document.getElementById('selected-name').textContent = '';
  document.getElementById('selected-size').textContent = '';
  uploadStatus.textContent = 'Файл ещё не выбран.';
  document.getElementById('choose-file').focus();
});
const dropZone = document.getElementById('drop-zone');
if (dropZone) {
  // Prevent a dropped file from replacing the prototype page in the browser.
  for (const type of ['dragover', 'drop']) {
    window.addEventListener(type, event => {
      if (event.dataTransfer?.types.includes('Files')) event.preventDefault();
    });
  }
  for (const type of ['dragenter', 'dragover']) {
    dropZone.addEventListener(type, event => {
      event.preventDefault();
      dropZone.classList.add('is-dragging');
    });
  }
  dropZone.addEventListener('dragleave', () => dropZone.classList.remove('is-dragging'));
  dropZone.addEventListener('drop', event => {
    event.preventDefault();
    dropZone.classList.remove('is-dragging');
    const files = event.dataTransfer?.files;
    if (!files?.length) return;
    if (files.length !== 1) {
      openMessage('Выберите один файл', 'Для предварительного просмотра нужен один файл JSON.', 'Предыдущий выбор файла сохранён.');
      return;
    }
    previewFile(files[0]);
  });
}
