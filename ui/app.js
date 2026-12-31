'use strict';
const $ = id => document.getElementById(id);
const formats = ['azw3', 'mobi'];
const selected = () => formats.filter(f => $(f).checked);
const books = new Map();
let folder = '', running = false, stopping = false, api;
const progress = document.querySelector('progress');

function notify(text = '', warn = false) {
  $('note').textContent = text;
  $('note').classList.toggle('warn', warn);
}

function size(bytes) {
  return bytes < 1048576 ? Math.ceil(bytes / 1024) + ' KB' : (bytes / 1048576).toFixed(1) + ' MB';
}

function tasks() {
  const jobs = [];
  for (const book of books.values()) {
    for (const format of selected()) {
      if (!book.outputs[format]) jobs.push({ book, format });
    }
  }
  return jobs;
}

function renderBook(book) {
  const row = book.row;
  const results = row.querySelector('.results');
  results.textContent = size(book.size);
  const errors = [];
  const warnings = new Set();
  for (const f of formats) {
    const output = book.outputs[f];
    if (output) {
      if (output.warning) warnings.add(output.warning);
      const button = document.createElement('button');
      button.innerHTML = '<svg><use href="#folder"/></svg>';
      button.append(f.toUpperCase());
      button.title = '显示文件 · ' + output.path;
      button.onclick = () => api.Reveal(output.path).catch(e => notify(String(e), true));
      results.append(button);
    } else if (book.active === f) {
      results.append('正在转换 ' + f.toUpperCase());
    } else if (book.errors[f]) {
      errors.push(f.toUpperCase() + ' · ' + book.errors[f]);
    }
  }
  row.querySelector('.warning').textContent = [...warnings].join(' · ');
  row.querySelector('.error').textContent = errors.join('  ');
  row.querySelector('.remove').disabled = running;
}

function render() {
  const count = books.size;
  $('empty').hidden = !!count;
  $('list').hidden = $('clear').hidden = $('add').hidden = !count;
  $('count').textContent = count ? count + ' 本' : '';
  for (const id of [...formats, 'clear', 'pick', 'add', 'reset', 'folderBtn']) $(id).disabled = running;
  $('location').textContent = $('location').title = folder || '与原书相同';
  $('reset').hidden = !folder;
  for (const book of books.values()) renderBook(book);
  const jobs = tasks();
  const failed = jobs.filter(job => job.book.errors[job.format]).length;
  $('start').disabled = running ? stopping : !jobs.length;
  $('start').classList.toggle('stop', running);
  $('start').textContent = running ? (stopping ? '正在停止…' : '停止转换') :
    failed && failed === jobs.length ? '重试失败项' : '开始转换';
  progress.hidden = !running;
  $('status').classList.toggle('warn', !running && !!failed);
  if (running) return;
  $('status').textContent = !selected().length ? '请至少选择一种格式' :
    !count ? '' : !jobs.length ? '转换完成，点击书籍下的格式查看文件' :
    failed ? failed + ' 项失败，可重试' : '待生成 ' + jobs.length + ' 个文件';
}

async function add(paths) {
  if (running || !paths?.length) return;
  const items = await api.Books(paths);
  if (running) return;
  let added = 0;
  for (const item of items) {
    if (books.has(item.path)) continue;
    const row = $('row').content.firstElementChild.cloneNode(true);
    const title = row.querySelector('strong');
    title.textContent = item.name;
    title.title = item.path;
    row.querySelector('button').onclick = () => {
      if (running) return;
      books.delete(item.path);
      row.remove();
      notify();
      render();
    };
    books.set(item.path, { ...item, row, outputs: {}, errors: {} });
    $('list').append(row);
    added++;
  }
  const skipped = paths.length - added;
  notify(skipped ? '已忽略 ' + skipped + ' 项重复、不可读或非 EPUB 文件' : '还可以拖入更多 EPUB', !!skipped);
  render();
}

async function pick() {
  try { await add(await api.PickBooks()); }
  catch (e) { notify('无法添加书籍。' + e, true); }
}

function setFolder(path) {
  if (folder === path) return;
  folder = path;
  for (const book of books.values()) {
    book.outputs = {};
    book.errors = {};
  }
  notify();
  render();
}

async function run() {
  if (running) {
    stopping = true;
    render();
    try { await api.Cancel(); } catch (e) { notify(String(e), true); }
    return;
  }
  const jobs = tasks();
  if (!jobs.length) return;
  running = true;
  stopping = false;
  notify();
  progress.max = jobs.length;
  progress.value = 0;
  render();
  try {
    for (const { book, format } of jobs) {
      if (stopping) break;
      delete book.errors[format];
      book.active = format;
      renderBook(book);
      book.row.scrollIntoView({ block: 'nearest' });
      $('status').textContent = '正在转换 ' + (progress.value + 1) + ' / ' + jobs.length;
      try {
        const result = await api.Convert(book.path, folder, format);
        if (result?.path) book.outputs[format] = result;
      } catch (e) {
        book.errors[format] = String(e);
      } finally {
        book.active = '';
        progress.value++;
        renderBook(book);
      }
    }
  } finally {
    if (stopping) notify('已停止，完成的文件已保留');
    running = false;
    render();
  }
}

window.addEventListener('load', () => {
  api = window.go?.main?.App;
  if (!api) { notify('无法连接转换引擎，请重新打开应用', true); return; }
  $('pick').onclick = $('add').onclick = pick;
  $('clear').onclick = () => { books.clear(); $('list').replaceChildren(); notify(); render(); };
  for (const f of formats) $(f).onchange = render;
  $('start').onclick = run;
  $('reset').onclick = () => setFolder('');
  $('folderBtn').onclick = async () => {
    try {
      const path = await api.PickFolder();
      if (path && !running) setFolder(path);
    } catch (e) { notify(String(e), true); }
  };
  window.addEventListener('keydown', e => {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'o') {
      e.preventDefault();
      if (!running) pick();
    }
  });
  window.runtime.OnFileDrop((x, y, paths) => {
    $('drop').hidden = true;
    if (running) { notify('请在本轮转换结束后再添加书籍'); return; }
    add(paths).catch(e => notify(String(e), true));
  }, false);
  let timer;
  window.addEventListener('dragover', e => {
    if (running || !e.dataTransfer.types.includes('Files')) return;
    $('drop').hidden = false;
    clearTimeout(timer);
    timer = setTimeout(() => { $('drop').hidden = true; }, 400);
  });
  render();
});
