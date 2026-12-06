function createRequestSelection(body, signal) {
  if (!body) return () => {};
  const scroller = body.closest('.table-scroll');
  const table = body.closest('table');
  const marker = document.createElement('div');
  marker.className = 'request-selection';
  marker.setAttribute('aria-hidden', 'true');
  marker.hidden = true;
  scroller.prepend(marker);
  function update(animate = false) {
    const row = body.querySelector('.is-selected');
    marker.hidden = !row;
    if (!row) return;
    const bounds = row.getBoundingClientRect();
    const container = scroller.getBoundingClientRect();
    // Resize/filter updates snap to their new grid; user selection slides.
    marker.style.transition = animate ? '' : 'none';
    marker.style.width = table.getBoundingClientRect().width + 'px';
    marker.style.height = bounds.height + 'px';
    marker.style.transform = 'translateY(' + (bounds.top - container.top + scroller.scrollTop) + 'px)';
    if (!animate) {
      marker.getBoundingClientRect();
      marker.style.transition = '';
    }
  }
  const observer = new ResizeObserver(() => update());
  observer.observe(table);
  signal.addEventListener('abort', () => observer.disconnect(), {once:true});
  return update;
}

function initializeScreen(signal) {
const fetch = (url, options = {}) => window.fetch(url, { ...options, signal });
const dialog = document.getElementById('error-dialog');
const STATUS = { reserved: 'Резерв', waiting: 'Ожидает', cancelled: 'Отменена' };
const numberFormat = new Intl.NumberFormat('ru-RU');
let pendingFile = null;
let selectedId = '';
const moveRequestSelection = createRequestSelection(document.getElementById('requests-body'), signal);

function openMessage(title, message, context) {
  if (signal.aborted || !dialog) return;
  document.getElementById('error-title').textContent = title;
  document.getElementById('error-message').textContent = message;
  document.getElementById('error-context').textContent = context;
  if (!dialog.open) dialog.showModal();
}

dialog?.querySelectorAll('[data-close-dialog]').forEach(button => {
  button.addEventListener('click', () => dialog.close());
});

function cell(text) {
  const td = document.createElement('td');
  td.textContent = text;
  return td;
}

function sortedEntries(record) {
  return Object.entries(record || {}).sort((a, b) => a[0].localeCompare(b[0], 'ru'));
}

function formatItems(record) {
  const parts = sortedEntries(record).map(([code, qty]) => code + ' ' + numberFormat.format(qty));
  return parts.length ? parts.join(', ') : '—';
}

function line(code, qty) {
  const row = document.createElement('div');
  row.className = 'detail-line';
  const name = document.createElement('span');
  name.textContent = code;
  const value = document.createElement('strong');
  value.textContent = numberFormat.format(qty);
  row.append(name, value);
  return row;
}

async function fetchState() {
  try {
    const response = await fetch('/api/state');
    if (!response.ok) return null;
    const data = await response.json();
    if (!data || typeof data.loaded !== 'boolean') return null;
    return data;
  } catch {
    return null;
  }
}

function showRequestState(state) {
  const filters = document.getElementById('request-filters');
  const material = document.getElementById('material-filter');
  const previous = material.value;
  const codes = new Set((state.requests || []).flatMap(request => Object.keys(request.items)));
  material.replaceChildren(new Option('Все материалы', ''));
  for (const code of [...codes].sort((a, b) => a.localeCompare(b, 'ru'))) {
    material.add(new Option(code, code));
  }
  material.value = codes.has(previous) ? previous : '';
  filters.hidden = false;
  filters.onchange = () => renderRequests(state);
  document.getElementById('reset-filters').onclick = () => {
    document.getElementById('status-filter').value = '';
    material.value = '';
    renderRequests(state);
  };
  renderRequests(state);
}

function renderRequests(state) {
  const all = state.requests || [];
  const status = document.getElementById('status-filter').value;
  const material = document.getElementById('material-filter').value;
  const requests = all.filter(request =>
    (!status || request.status === status) && (!material || Object.hasOwn(request.items, material))
  );
  const count = document.getElementById('requests-count');
  const body = document.getElementById('requests-body');
  const caption = document.getElementById('requests-caption');
  const note = document.getElementById('session-note');
  const download = document.getElementById('download-json');
  const clear = document.getElementById('clear-requests');
  note.textContent = 'Набор загружен. Резерв посчитан на сервере.';
  download.disabled = false;
  if (clear) clear.disabled = false;
  document.getElementById('reset-filters').disabled = !status && !material;
  count.textContent = status || material
    ? 'Показано ' + requests.length + ' из ' + all.length
    : all.length + ' ' + requestWord(all.length);
  caption.textContent = 'Монтажные заявки и состояние резервов.';
  body.replaceChildren();
  if (!requests.length) {
    const row = document.createElement('tr');
    const holder = document.createElement('td');
    holder.colSpan = 4;
    holder.className = 'request-empty';
    const title = document.createElement('strong');
    title.textContent = all.length ? 'Нет заявок по выбранным фильтрам' : 'В наборе нет заявок';
    const hint = document.createElement('p');
    hint.textContent = all.length ? 'Выберите другой статус или материал.' : 'Загрузите файл с монтажными заявками.';
    holder.append(title, hint);
    row.append(holder);
    body.append(row);
    renderFreeStock(state.stock);
    renderDetails(null);
    moveRequestSelection();
    return;
  }
  if (!requests.some(request => request.id === selectedId)) {
    selectedId = (requests.find(request => request.status === 'waiting') || requests[0]).id;
  }
  for (const request of requests) {
    const row = document.createElement('tr');
    row.className = 'request-row' + (request.id === selectedId ? ' is-selected' : '');
    row.tabIndex = 0;
    row.setAttribute('aria-selected', request.id === selectedId ? 'true' : 'false');
    row.append(
      cell(request.id),
      cell(String(request.priority)),
      cell(STATUS[request.status] || request.status),
      cell(formatItems(request.items))
    );
    const badge = document.createElement('span');
    badge.className = 'row-status';
    badge.dataset.status = request.status;
    badge.textContent = row.cells[2].textContent;
    row.cells[2].replaceChildren(badge);
    const select = () => {
      if (selectedId === request.id) return;
      selectedId = request.id;
      for (const candidate of body.querySelectorAll('.request-row')) {
        const selected = candidate === row;
        candidate.classList.toggle('is-selected', selected);
        candidate.setAttribute('aria-selected', String(selected));
      }
      moveRequestSelection(true);
      renderDetails(request);
    };
    row.addEventListener('click', select);
    row.addEventListener('keydown', event => {
      if (event.key === 'Enter' || event.key === ' ') {
        event.preventDefault();
        select();
      }
    });
    body.append(row);
  }
  renderFreeStock(state.stock);
  renderDetails(requests.find(request => request.id === selectedId));
  moveRequestSelection();
}

function renderFreeStock(stock) {
  const host = document.getElementById('free-stock-body');
  host.replaceChildren();
  const entries = sortedEntries(stock);
  if (!entries.length) {
    host.append(emptyAside('Свободных остатков нет', 'В загруженном наборе нет кодов материалов.'));
    return;
  }
  for (const [code, row] of entries) {
    host.append(line(code, row.free));
  }
  const link = document.createElement('a');
  link.className = 'text-link';
  link.href = 'inventory.html';
  link.textContent = 'Все материалы';
  link.style.margin = '8px 24px 16px';
  host.append(link);
}

function renderDetails(request) {
  const host = document.getElementById('request-details-body');
  host.replaceChildren();
  if (!request) {
    host.append(emptyAside('Заявка не выбрана', 'Выберите строку в списке.'));
    return;
  }
  const header = document.createElement('div');
  header.className = 'request-summary';
  const title = document.createElement('h3');
  title.textContent = request.id;
  const facts = document.createElement('dl');
  const fields = [['Статус', STATUS[request.status] || request.status], ['Приоритет', request.priority]];
  if (request.warehouse) fields.push(['Склад выдачи', request.warehouse]);
  for (const [label, value] of fields) {
    const term = document.createElement('dt');
    const description = document.createElement('dd');
    term.textContent = label;
    if (label === 'Статус') {
      const badge = document.createElement('span');
      badge.className = 'row-status';
      badge.dataset.status = request.status;
      badge.textContent = value;
      description.append(badge);
    } else {
      description.textContent = value;
    }
    facts.append(term, description);
  }
  header.append(title, facts);
  host.append(header);

  const waiting = request.status === 'waiting';
  const items = sortedEntries(request.items).map(([code, qty]) => {
    const row = [code, numberFormat.format(qty)];
    if (waiting) row.push(numberFormat.format(request.deficit?.[code] || 0));
    return row;
  });
  host.append(detailTable('Потребность заявки', waiting ? ['Материал', 'Нужно', 'Не хватает'] : ['Материал', 'Нужно'], items));

  const sources = request.sources || [];
  const local = sources.filter(source => source.warehouse === request.warehouse);
  const transfers = sources.filter(source => source.warehouse !== request.warehouse);
  if (local.length) {
    host.append(detailTable('Резерв на складе выдачи', ['Материал', 'Кол-во'],
      local.map(source => [source.material, numberFormat.format(source.quantity)])));
  }
  if (transfers.length) {
    host.append(detailTable('Перевезти на склад «' + request.warehouse + '»', ['Откуда', 'Материал', 'Кол-во'],
      transfers.map(source => [source.warehouse, source.material, numberFormat.format(source.quantity)])));
  }
  if (request.status === 'reserved') {
    const actions = document.createElement('div');
    actions.className = 'detail-pad';
    const button = document.createElement('button');
    button.className = 'action';
    button.type = 'button';
    button.textContent = 'Отменить резерв';
    button.addEventListener('click', () => cancelReserve(request.id, button));
    actions.append(button);
    host.append(actions);
  }
}

function detailTable(caption, headings, rows) {
  const table = document.createElement('table');
  table.className = 'detail-table';
  table.createCaption().textContent = caption;
  const header = table.createTHead().insertRow();
  for (const heading of headings) {
    const th = document.createElement('th');
    th.scope = 'col';
    th.textContent = heading;
    header.append(th);
  }
  const body = table.createTBody();
  for (const values of rows) {
    const row = body.insertRow();
    row.append(...values.map(cell));
  }
  return table;
}

function emptyAside(title, text) {
  const wrap = document.createElement('div');
  wrap.className = 'compact-empty';
  const heading = document.createElement('p');
  heading.textContent = title;
  const note = document.createElement('span');
  note.textContent = text;
  wrap.append(heading, note);
  return wrap;
}

function inventoryRows(state) {
  if (!state.warehouses) {
    return sortedEntries(state.stock).map(([code, balance]) => ({ code, balance }));
  }
  const rows = [];
  const seen = new Set();
  for (const [warehouse, stock] of sortedEntries(state.warehouses)) {
    for (const [code, balance] of sortedEntries(stock)) {
      seen.add(code);
      rows.push({ warehouse, code, balance });
    }
  }
  for (const [code, balance] of sortedEntries(state.stock)) {
    if (!seen.has(code)) rows.push({ warehouse: 'Нет на складах', code, balance });
  }
  return rows;
}

function renderInventory(state) {
  const multi = Boolean(state.warehouses);
  const choose = document.getElementById('inventory-warehouse');
  const table = document.querySelector('[data-screen="inventory"] table');
  table.classList.toggle('has-warehouses', multi);
  const head = table.tHead.rows[0];
  head.replaceChildren();
  for (const label of multi
    ? ['Материал', 'Склад', 'Всего', 'В резерве', 'Свободно']
    : ['Материал', 'Всего', 'В резерве', 'Свободно']) {
    const th = document.createElement('th');
    th.scope = 'col';
    th.textContent = label;
    head.append(th);
  }
  const rows = inventoryRows(state);
  document.getElementById('inventory-filters').hidden = !multi;
  if (multi) {
    const previous = choose.value;
    choose.replaceChildren(new Option('Все склады', ''));
    for (const [id] of sortedEntries(state.warehouses)) choose.add(new Option(id, id));
    if ([...choose.options].some(option => option.value === previous)) choose.value = previous;
  }
  const show = () => renderInventoryStock(
    multi && choose.value ? rows.filter(row => row.warehouse === choose.value) : rows,
    multi
  );
  choose.onchange = show;
  show();
}

function renderInventoryStock(rows, multi) {
  document.getElementById('session-note').textContent = 'Набор загружен.';
  document.getElementById('materials-count').textContent = rows.length + ' ' + materialWord(rows.length);
  document.getElementById('materials-caption').textContent = 'Складские материалы: всего, в резерве и свободно.';
  const note = document.getElementById('inventory-note');
  if (note) note.textContent = 'В резерве — уже обещанное бригадам. Свободно можно выдать следующей заявке.';
  const body = document.getElementById('materials-body');
  body.replaceChildren();
  if (!rows.length) {
    const row = document.createElement('tr');
    const holder = document.createElement('td');
    holder.colSpan = multi ? 5 : 4;
    holder.textContent = 'Нет материалов для отображения.';
    row.append(holder);
    body.append(row);
    return;
  }
  for (const { warehouse, code, balance } of rows) {
    const tr = document.createElement('tr');
    tr.className = 'material-row';
    const values = [code];
    if (multi) values.push(warehouse);
    values.push(numberFormat.format(balance.total), numberFormat.format(balance.reserved), numberFormat.format(balance.free));
    tr.append(...values.map(cell));
    body.append(tr);
  }
}

function renderImportNote(state) {
  if (!state.loaded) return;
  document.getElementById('session-note').textContent = 'Уже есть рабочий набор. Ошибочный файл его не заменит.';
}

const operationKind = { import: 'Загрузка', cancel: 'Отмена резерва', clear: 'Очистка' };
const operationTime = new Intl.DateTimeFormat('ru-RU', {
  day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit'
});

async function renderHistory() {
  const list = document.getElementById('history-list');
  const count = document.getElementById('history-count');
  if (!list) return;
  let operations = [];
  try {
    const response = await fetch('/api/history');
    if (response.ok) {
      const data = await response.json();
      operations = data.operations || [];
    }
  } catch {
    operations = [];
  }
  if (signal.aborted) return;
  const historyStamp = JSON.stringify(operations);
  if (historyStamp === screenStamp) return;
  screenStamp = historyStamp;
  count.textContent = operations.length ? operations.length + ' ' + operationWord(operations.length) : 'Операций нет';
  list.replaceChildren();
  if (!operations.length) {
    const empty = document.createElement('div');
    empty.className = 'empty-state';
    const marker = document.createElement('span');
    marker.className = 'empty-marker';
    marker.textContent = '—';
    const title = document.createElement('h3');
    title.textContent = 'Операций пока нет';
    const text = document.createElement('p');
    text.textContent = 'После загрузки файла, отмены резерва или очистки здесь появится запись.';
    empty.append(marker, title, text);
    list.append(empty);
    return;
  }
  for (const operation of operations) {
    const row = document.createElement('article');
    row.className = 'operation';
    const time = document.createElement('time');
    time.dateTime = operation.at;
    time.textContent = operationTime.format(new Date(operation.at));
    const body = document.createElement('div');
    const title = document.createElement('strong');
    title.textContent = operationKind[operation.kind] || operation.kind;
    if (operation.requestId) title.textContent += ' · ' + operation.requestId;
    const result = document.createElement('p');
    result.textContent = operation.result;
    body.append(title, result);
    row.append(time, body);
    list.append(row);
  }
}

function operationWord(count) {
  const mod10 = count % 10;
  const mod100 = count % 100;
  if (mod10 === 1 && mod100 !== 11) return 'операция';
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 'операции';
  return 'операций';
}

let screenStamp = '';

function stable(value) {
  if (Array.isArray(value)) return value.map(stable);
  if (value && typeof value === 'object') {
    return Object.keys(value).sort().reduce((out, key) => {
      out[key] = stable(value[key]);
      return out;
    }, {});
  }
  return value;
}

function stateStamp(state) {
  if (!state?.loaded) return 'empty';
  return JSON.stringify(stable([state.requests, state.stock, state.warehouses || null]));
}

function emptyRow(colSpan, title, text, href, linkText) {
  const row = document.createElement('tr');
  const holder = document.createElement('td');
  holder.colSpan = colSpan;
  const wrap = document.createElement('div');
  wrap.className = 'empty-state';
  const marker = document.createElement('span');
  marker.className = 'empty-marker';
  marker.setAttribute('aria-hidden', 'true');
  marker.textContent = '—';
  const heading = document.createElement('h3');
  heading.textContent = title;
  const paragraph = document.createElement('p');
  paragraph.textContent = text;
  wrap.append(marker, heading, paragraph);
  if (href) {
    const link = document.createElement('a');
    link.className = 'text-link';
    link.href = href;
    link.textContent = linkText;
    wrap.append(link);
  }
  holder.append(wrap);
  row.append(holder);
  return row;
}

function showUnloaded() {
  selectedId = '';
  const screen = document.querySelector('[data-screen]')?.dataset.screen;
  const note = document.getElementById('session-note');
  if (screen === 'requests') {
    if (note) note.textContent = 'Набор не загружен.';
    const download = document.getElementById('download-json');
    const clear = document.getElementById('clear-requests');
    if (download) download.disabled = true;
    if (clear) clear.disabled = true;
    const filters = document.getElementById('request-filters');
    if (filters) filters.hidden = true;
    const count = document.getElementById('requests-count');
    if (count) count.textContent = 'Набор не загружен';
    const caption = document.getElementById('requests-caption');
    if (caption) caption.textContent = 'Монтажные заявки. Данные не загружены.';
    const body = document.getElementById('requests-body');
    if (body) {
      body.replaceChildren(emptyRow(4, 'Пока нет заявок',
        'После загрузки файла здесь появятся заявки, их приоритеты и состояние резервов.',
        'import.html', 'Перейти к загрузке файла'));
    }
    const stock = document.getElementById('free-stock-body');
    if (stock) {
      stock.replaceChildren();
      stock.append(emptyAside('Остатки ещё не загружены', 'Здесь будут коды материалов и доступные количества.'));
    }
    const details = document.getElementById('request-details-body');
    if (details) details.replaceChildren(emptyAside('Заявка не выбрана', 'Здесь появятся состав заявки, дефицит и действие отмены резерва.'));
  }
  if (screen === 'inventory') {
    if (note) note.textContent = 'Набор не загружен.';
    const filters = document.getElementById('inventory-filters');
    if (filters) filters.hidden = true;
    const count = document.getElementById('materials-count');
    if (count) count.textContent = 'Набор не загружен';
    const table = document.querySelector('[data-screen="inventory"] table');
    if (table) {
      table.classList.remove('has-warehouses');
      const head = table.tHead?.rows[0];
      if (head) {
        head.replaceChildren();
        for (const label of ['Материал', 'Всего', 'В резерве', 'Свободно']) {
          const th = document.createElement('th');
          th.scope = 'col';
          th.textContent = label;
          head.append(th);
        }
      }
    }
    const body = document.getElementById('materials-body');
    if (body) {
      body.replaceChildren(emptyRow(4, 'Материалы ещё не загружены',
        'Здесь будут общие остатки, действующие резервы и свободное количество по каждой позиции.',
        'import.html', 'Перейти к загрузке файла'));
    }
    const pageNote = document.getElementById('inventory-note');
    if (pageNote) pageNote.textContent = 'Пока набор не загружен, нули здесь не показываются: пустой экран не означает пустой склад.';
  }
  if (screen === 'import' && note) note.textContent = 'Выберите JSON и запустите обработку.';
}

async function refresh() {
  const screen = document.querySelector('[data-screen]')?.dataset.screen;
  if (!screen) return;
  if (screen === 'history') {
    await renderHistory();
    return;
  }
  const state = await fetchState();
  if (signal.aborted || !state) return;
  const stamp = stateStamp(state);
  if (stamp === screenStamp) return;
  screenStamp = stamp;
  if (!state.loaded) {
    showUnloaded();
    return;
  }
  if (screen === 'requests') showRequestState(state);
  if (screen === 'inventory') renderInventory(state);
  if (screen === 'import') renderImportNote(state);
}

async function cancelReserve(id, button) {
  button.disabled = true;
  try {
    const response = await fetch('/api/requests/' + encodeURIComponent(id) + '/cancel', { method: 'POST' });
    const data = await response.json().catch(() => ({}));
    if (signal.aborted) return;
    if (!response.ok) {
      const gone = response.status === 404;
      openMessage('Не удалось отменить резерв', data.error || 'Повторите действие.',
        gone ? 'Список на экране устарел и сейчас обновится.' : 'Другие резервы не изменены.');
      if (gone) {
        screenStamp = '';
        showUnloaded();
      } else {
        button.disabled = false;
        screenStamp = '';
        refresh();
      }
      return;
    }
    screenStamp = stateStamp(data);
    showRequestState(data);
  } catch {
    if (signal.aborted) return;
    openMessage('Нет связи с сервером', 'Не удалось отменить резерв. Проверьте, что приложение открыто через сервер.', 'Данные на экране не изменены.');
    button.disabled = false;
  }
}

const fileInput = document.getElementById('dataset-file');
const selectedFile = document.getElementById('selected-file');
const uploadStatus = document.getElementById('upload-status');
const startImport = document.getElementById('start-import');

function previewFile(file) {
  if (!file.name.toLowerCase().endsWith('.json')) {
    openMessage('Нужен файл JSON', 'Выберите файл с расширением .json.', 'Предыдущий выбор файла сохранён. Данные не изменены.');
    return;
  }
  pendingFile = file;
  document.getElementById('selected-name').textContent = file.name;
  document.getElementById('selected-size').textContent = numberFormat.format(file.size) + ' байт';
  selectedFile.hidden = false;
  uploadStatus.textContent = 'Файл выбран и ещё не загружен.';
  startImport.disabled = false;
}

fileInput?.addEventListener('change', () => {
  if (fileInput.files[0]) previewFile(fileInput.files[0]);
  fileInput.value = '';
});
document.getElementById('choose-file')?.addEventListener('click', () => fileInput.click());
document.getElementById('remove-file')?.addEventListener('click', () => {
  pendingFile = null;
  fileInput.value = '';
  selectedFile.hidden = true;
  document.getElementById('selected-name').textContent = '';
  document.getElementById('selected-size').textContent = '';
  uploadStatus.textContent = 'Файл ещё не выбран.';
  startImport.disabled = true;
  document.getElementById('choose-file').focus();
});
document.getElementById('download-json')?.addEventListener('click', async () => {
  const button = document.getElementById('download-json');
  button.disabled = true;
  try {
    const response = await fetch('/api/export');
    if (signal.aborted) return;
    if (!response.ok) {
      const data = await response.json().catch(() => ({}));
      openMessage('Не удалось скачать JSON', data.error || 'Повторите действие.', 'Файл не сохранён.');
      if (response.status === 404) {
        screenStamp = '';
        showUnloaded();
      } else button.disabled = false;
      return;
    }
    const blob = await response.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = 'result.json';
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
    button.disabled = false;
  } catch {
    if (signal.aborted) return;
    openMessage('Нет связи с сервером', 'Не удалось скачать JSON.', 'Файл не сохранён.');
    button.disabled = false;
  }
});
document.getElementById('clear-requests')?.addEventListener('click', async event => {
  const button = event.currentTarget;
  if (!window.confirm('Очистить список заявок? Текущий набор будет удалён из этой сессии.')) return;
  button.disabled = true;
  try {
    const response = await fetch('/api/clear', { method: 'POST' });
    if (signal.aborted) return;
    if (!response.ok) {
      const data = await response.json().catch(() => ({}));
      openMessage('Не удалось очистить заявки', data.error || 'Повторите действие.', 'Текущий набор не изменён.');
      button.disabled = false;
      return;
    }
    if (!signal.aborted) navigateTo(new URL('index.html', location.href));
  } catch {
    if (signal.aborted) return;
    openMessage('Нет связи с сервером', 'Не удалось очистить заявки.', 'Текущий набор не изменён.');
    button.disabled = false;
  }
});
startImport?.addEventListener('click', async () => {
  if (!pendingFile) return;
  startImport.disabled = true;
  uploadStatus.textContent = 'Проверяем файл и считаем резерв…';
  try {
    const response = await fetch('/api/import', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json; charset=utf-8' },
      body: await pendingFile.text()
    });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) {
      openMessage('Не удалось загрузить файл', data.error || 'Проверьте содержимое и попробуйте снова.', 'Предыдущий набор сохранён. Данные не изменены.');
      uploadStatus.textContent = 'Файл выбран и ещё не загружен.';
      startImport.disabled = false;
      return;
    }
    if (!signal.aborted) navigateTo(new URL('index.html', location.href));
  } catch {
    if (signal.aborted) return;
    openMessage('Нет связи с сервером', 'Запустите приложение через go run ./cmd/server и откройте его адрес.', 'Файл не отправлен. Данные не изменены.');
    uploadStatus.textContent = 'Файл выбран и ещё не загружен.';
    startImport.disabled = false;
  }
});

const dropZone = document.getElementById('drop-zone');
if (dropZone) {
  for (const type of ['dragover', 'drop']) {
    window.addEventListener(type, event => {
      if (event.dataTransfer?.types.includes('Files')) event.preventDefault();
    }, { signal });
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
      openMessage('Выберите один файл', 'Для загрузки нужен один файл JSON.', 'Предыдущий выбор файла сохранён.');
      return;
    }
    previewFile(files[0]);
  });
}

function requestWord(count) {
  const mod10 = count % 10;
  const mod100 = count % 100;
  if (mod10 === 1 && mod100 !== 11) return 'заявка';
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 'заявки';
  return 'заявок';
}

function materialWord(count) {
  const mod10 = count % 10;
  const mod100 = count % 100;
  if (mod10 === 1 && mod100 !== 11) return 'материал';
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 'материала';
  return 'материалов';
}

document.addEventListener('visibilitychange', () => {
  if (document.visibilityState === 'visible') refresh();
}, { signal });
window.addEventListener('focus', () => refresh(), { signal });
const watch = setInterval(() => {
  if (document.visibilityState === 'visible') refresh();
}, 2000);
signal.addEventListener('abort', () => clearInterval(watch));
refresh();
}

// Keep the shell and logo ribbon mounted while replacing screen content.
const nav = document.querySelector('.app-nav');
const indicator = document.createElement('span');
indicator.className = 'nav-indicator is-positioning';
indicator.setAttribute('aria-hidden', 'true');
nav?.prepend(indicator);
nav?.classList.add('is-enhanced');
const navigationStatus = document.createElement('span');
navigationStatus.className = 'sr-only';
navigationStatus.setAttribute('role', 'status');
nav?.after(navigationStatus);
let screenController = new AbortController();
let navigationController;
let visibleURL = new URL(location.href);

function positionIndicator() {
  const active = nav?.querySelector('[aria-current="page"]');
  indicator.style.opacity = active ? '1' : '0';
  if (!active) return;
  indicator.style.width = active.offsetWidth + 'px';
  indicator.style.height = active.offsetHeight + 'px';
  indicator.style.transform = `translate(${active.offsetLeft}px, ${active.offsetTop}px)`;
}

function updateNavigation(url) {
  const path = url.pathname.endsWith('/') ? url.pathname + 'index.html' : url.pathname;
  nav?.querySelectorAll('a').forEach(link => {
    if (new URL(link.href).pathname === path) link.setAttribute('aria-current', 'page');
    else link.removeAttribute('aria-current');
  });
  positionIndicator();
}

async function navigateTo(url, { fromHistory = false } = {}) {
  navigationController?.abort();
  const controller = new AbortController();
  navigationController = controller;
  updateNavigation(url);
  document.querySelector('main')?.setAttribute('aria-busy', 'true');
  navigationStatus.textContent = '';
  try {
    const response = await window.fetch(url.href, { signal: controller.signal });
    if (!response.ok) throw new Error('Screen unavailable');
    const next = new DOMParser().parseFromString(await response.text(), 'text/html');
    const main = next.querySelector('main');
    const dialog = next.querySelector('#error-dialog');
    if (!main || !next.querySelector('.app-nav') || !dialog) throw new Error('Invalid screen');
    if (controller.signal.aborted) return;
    const focusContent = document.querySelector('main')?.contains(document.activeElement);
    screenController.abort();
    document.querySelector('main').replaceWith(main);
    document.querySelector('#error-dialog')?.replaceWith(dialog);
    document.title = next.title;
    if (!fromHistory) history.pushState(null, '', url.href);
    visibleURL = new URL(url.href);
    screenController = new AbortController();
    initializeScreen(screenController.signal);
    updateNavigation(url);
    navigationStatus.textContent = main.querySelector('h1')?.textContent || '';
    if (focusContent) {
      main.tabIndex = -1;
      main.focus({ preventScroll: true });
    }
  } catch (error) {
    if (controller.signal.aborted) return;
    updateNavigation(visibleURL);
    document.querySelector('main')?.removeAttribute('aria-busy');
    navigationStatus.textContent = 'Не удалось открыть раздел. Проверьте соединение и попробуйте ещё раз.';
    if (fromHistory) history.replaceState(null, '', visibleURL.href);
  }
}

const screenPaths = new Set(['index.html', 'inventory.html', 'history.html', 'help.html', 'import.html']);
document.addEventListener('click', event => {
  const link = event.target.closest('a[href]');
  if (!nav || !link || event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || link.hasAttribute('download') || (link.target && link.target !== '_self')) return;
  const url = new URL(link.href);
  const screen = url.pathname.split('/').pop() || 'index.html';
  if (location.protocol === 'file:' || url.origin !== location.origin || url.hash || !screenPaths.has(screen)) return;
  event.preventDefault();
  if (url.href === visibleURL.href && !navigationController?.signal.aborted && !document.querySelector('main')?.hasAttribute('aria-busy')) return;
  navigateTo(url);
});
window.addEventListener('popstate', () => navigateTo(new URL(location.href), { fromHistory: true }));
if (nav) new ResizeObserver(positionIndicator).observe(nav);
initializeScreen(screenController.signal);
positionIndicator();
requestAnimationFrame(() => { indicator.classList.remove('is-positioning'); });
document.fonts.ready.then(positionIndicator);

//                  _\_.                  ._/_
//               .\'    ```-`\|    |/'-'''    `/.
//             .\'            \|  |/            `/.
//          \.\'               \||/               `/./
//         .'              ._._ || _._.              `.
//        ./             ./'  | || |  `\.             \.
//       /'            .'\ \  / /\ \  / /`.            `\
//      /|            /|  \ \/ /..\ \/ /  |\            |\
//      /|            /  /'   .\||/.   `\  \            |\
//       /|          /` .'.---.    .---.`. '\          |\
//        '/-/|--|-/'  / /     \  /     \ \  `\-|--|\-\`
//                    | /       \/       \ |
//                    | `.   ._()()_.   .' |
//                 _\_\|  `._\.    ./_.'  |/_/_
//             \_\`            \__/            '/_/
//           \`    ____     o   /\   o     ____    '/
//           =   .'`.   o    o /  \ o   o    .'`.   =
//           '/  |   `._____..'    `.._____.'   |  \`
//           -/        \                  /        \-
//            '/-       \       ..       /       -\`
//              '/     _.\      `'      /._     \`      PATRICK
//               '//-''   \     ||     /   ``-\\`
//                         \____/\____/
