// Этот экран не выполняет авторизацию и не сохраняет учётные данные.
const form = document.getElementById('login-form');
form.addEventListener('submit', (event) => {
  event.preventDefault();
  document.getElementById('status').textContent =
    'Авторизация пока не подключена. Это только форма входа.';
});
