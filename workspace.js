// Это просмотр интерфейса, без импорта и расчётного ядра.
const dialog = document.getElementById('error-dialog');
function openMessage(title, message, context) {
  document.getElementById('error-title').textContent = title;
  document.getElementById('error-message').textContent = message;
  document.getElementById('error-context').textContent = context;
  dialog.showModal();
}
document.getElementById('error-preview').addEventListener('click', () => {
  openMessage('Не удалось загрузить файл',
    'В файле обнаружена ошибка формата JSON. Проверьте его содержимое и попробуйте загрузить снова.',
    'Пример сообщения, не реальная ошибка. Рабочие данные не изменены.');
});
document.getElementById('import-button').addEventListener('click', () => {
  openMessage('Импорт пока не подключён',
    'Сейчас доступен только макет рабочего экрана. Загрузка файлов, проверка данных и распределение материалов появятся на следующем этапе.',
    'Файл не загружался. Данные не изменены.');
});
dialog.querySelectorAll('[data-close-dialog]').forEach(button => {
  button.addEventListener('click', () => dialog.close());
});
