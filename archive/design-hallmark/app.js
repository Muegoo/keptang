(() => {
  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => [...root.querySelectorAll(sel)];
  const symbols = {
    dashboard: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3.5" y="3.5" width="7" height="7" rx="2"/><rect x="13.5" y="3.5" width="7" height="7" rx="2"/><rect x="3.5" y="13.5" width="7" height="7" rx="2"/><rect x="13.5" y="13.5" width="7" height="7" rx="2"/></svg>',
    transactions: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M7 4h10a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2Z"/><path d="M8 9h8M8 13h8M8 17h4"/></svg>',
    savings: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 9h14a2 2 0 0 1 2 2v6.5a2 2 0 0 1-2 2h-14a2 2 0 0 1-2-2V11a2 2 0 0 1 2-2Z M3.5 9l1.7-4h13.6l1.7 4"/><path d="M8 14h4M16 14h.01"/></svg>',
    settings: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M18.1667 14.5a1.375 1.375 0 0 0 .275 1.5167l.05.05a1.6667 1.6667 0 1 1-2.3583 2.3583l-.05-.05a1.375 1.375 0 0 0-1.5167-.275h-.075a1.375 1.375 0 0 0-.8333 1.2583V19.5a1.6667 1.6667 0 1 1-3.3333 0v-.075a1.375 1.375 0 0 0-.9-1.2583 1.375 1.375 0 0 0-1.5167.275l-.05.05a1.6667 1.6667 0 1 1-2.3583-2.3583l.05-.05a1.375 1.375 0 0 0 .275-1.5167v-.075a1.375 1.375 0 0 0-1.2583-.8333H4.5a1.6667 1.6667 0 1 1 0-3.3333h.075a1.375 1.375 0 0 0 1.2583-.9 1.375 1.375 0 0 0-.275-1.5167l-.05-.05a1.6667 1.6667 0 1 1 2.3583-2.3583l.05.05a1.375 1.375 0 0 0 1.5167.275h.075a1.375 1.375 0 0 0 .8333-1.2583V4.5a1.6667 1.6667 0 1 1 3.3333 0v.075a1.375 1.375 0 0 0 .9 1.2583 1.375 1.375 0 0 0 1.5167-.275l.05-.05a1.6667 1.6667 0 1 1 2.3583 2.3583l-.05.05a1.375 1.375 0 0 0-.275 1.5167v.075a1.375 1.375 0 0 0 1.2583.8333H19.5a1.6667 1.6667 0 1 1 0 3.3333h-.075a1.375 1.375 0 0 0-1.2583.9z"/></svg>',
    cash: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 9h18M7 15h3"/><circle cx="16.5" cy="13.5" r="2"/></svg>',
    bank: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m3 9 9-5 9 5H3ZM5 10v8M9 10v8M15 10v8M19 10v8M3 20h18M2.5 18h19"/></svg>',
    stocks: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19V5M4 19h17"/><path d="m7 15 4-4 3 2 6-7M16 6h4v4"/></svg>',
    funds: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 3v9l7.8 4.5M12 12l-7.8 4.5"/></svg>',
    gold: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m4.5 8 3.7-3.7A1 1 0 0 1 9 4h6a1 1 0 0 1 .8.3L19.5 8l-3.6 11.1a1.2 1.2 0 0 1-1.1.9H9.2a1.2 1.2 0 0 1-1.1-.9L4.5 8Z"/><path d="M4.5 8h15M9 4l3 4 3-4M8 19.5 12 8l4 11.5"/></svg>',
    debt: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 10h10M7 14h4m5-1 2 2 3-4"/></svg>',
    receipt: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M7 3.5h10a1.5 1.5 0 0 1 1.5 1.5v13.8l-2-1.1a1 1 0 0 0-1 0l-2.5 1.4a1 1 0 0 1-1 0l-2.5-1.4a1 1 0 0 0-1 0l-2 1.1V5A1.5 1.5 0 0 1 7 3.5Z"/><path d="M9 8h6M9 12h6M9 16h3"/></svg>',
    search: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="10.8" cy="10.8" r="6.8"/><path d="m16 16 4.5 4.5"/></svg>',
    eye: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 12s3.3-6 9.5-6 9.5 6 9.5 6-3.3 6-9.5 6-9.5-6-9.5-6Z"/><circle cx="12" cy="12" r="2.5"/></svg>',
    eyeOff: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m3 3 18 18M10.6 6.2A10.7 10.7 0 0 1 12 6c6.2 0 9.5 6 9.5 6a16 16 0 0 1-3 3.6M6.2 6.5C3.8 8.1 2.5 12 2.5 12s3.3 6 9.5 6c1.2 0 2.3-.2 3.3-.6"/></svg>',
    camera: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 7h2.5l1.3-1.8a1 1 0 0 1 .8-.4h4.8a1 1 0 0 1 .8.4L16.5 7H19a1.5 1.5 0 0 1 1.5 1.5v8A1.5 1.5 0 0 1 19 18H5a1.5 1.5 0 0 1-1.5-1.5v-8A1.5 1.5 0 0 1 5 7Z"/><circle cx="12" cy="13" r="3.5"/></svg>',
    folder: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4.5 6.5h4.7a1.5 1.5 0 0 1 1.1.5l1.3 1.5h7.9a1.5 1.5 0 0 1 1.5 1.5v8a1.5 1.5 0 0 1-1.5 1.5h-15a1.5 1.5 0 0 1-1.5-1.5V8a1.5 1.5 0 0 1 1.5-1.5Z"/></svg>',
    transfer: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8h15m0 0-4-4m4 4-4 4M20 16H5m0 0 4-4m-4 4 4 4"/></svg>',
    close: '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m6 6 12 12M18 6 6 18"/></svg>'
  };
  const meta = { cash: ['เงินสด', 'cash'], deposits: ['เงินฝากธนาคาร', 'bank'], stocks: ['หุ้น', 'stocks'], funds: ['กองทุน', 'funds'], gold: ['ทองคำ', 'gold'] };
  const categoryOptions = ['อาหาร', 'เดินทาง', 'ของใช้', 'เงินเดือน', 'เงินปันผล', 'อื่น ๆ'];
  const categoryMemoryKey = 'keptang.hallmark.category-memory.v1';
  const state = {
    assets: { cash: 12650, deposits: 450000, stocks: 200000, funds: 250000, gold: 150000 },
    names: { cash: 'เงินสด', deposits: 'เงินฝากธนาคาร', stocks: 'หุ้น', funds: 'กองทุน', gold: 'ทองคำ' },
    extra: [], debts: [{ id: 'loan', name: 'สินเชื่อส่วนบุคคล', amount: 220000 }],
    tx: [
      { id: 'r1', type: 'expense', amount: 245, category: 'อาหาร', name: 'ร้านบ้านข้าว', date: '2026-10-19', account: 'cash', source: 'สลิป' },
      { id: 'r2', type: 'expense', amount: 680, category: 'ของใช้', name: 'ซูเปอร์มาร์เก็ต', date: '2026-10-18', account: 'deposits', source: 'กรอกเอง' },
      { id: 'r3', type: 'transfer', amount: 5000, category: 'โอนเงิน', name: 'ย้ายเงินเข้าบัญชี', date: '2026-10-17', account: 'cash', to: 'deposits', source: 'กรอกเอง' },
      { id: 'r4', type: 'income', amount: 1850, category: 'เงินปันผล', name: 'เงินปันผล', date: '2026-10-15', account: 'deposits', source: 'กรอกเอง' },
      { id: 'r5', type: 'income', amount: 45000, category: 'เงินเดือน', name: 'เงินเดือน', date: '2026-10-01', account: 'deposits', source: 'กรอกเอง' }
    ],
    hidden: false, decimals: true, goal: 1000000, period: 6, filter: 'all', search: '', equation: false, slipType: 'expense', receipt: null, demoSlip: false, saving: false, slips: [], activeSlip: 0, slipNotices: [], txCounter: 0, categoryRules: [], categoryMemoryWarning: ''
  };
  const view = $('#view'), layer = $('#dialog-layer'), toast = $('#toast');
  let returnFocus = null, returnFocusSelector = null, toastTimer, dialogFocusTimer = null;
  function normalizedCounterparty(value) { return String(value || '').normalize('NFC').trim().replace(/\s+/gu, ' ').toLowerCase(); }
  function categoryRuleIndex(rules, name, type) { const key = normalizedCounterparty(name); return key ? rules.findIndex(x => x.type === type && normalizedCounterparty(x.counterparty) === key) : -1; }
  function validCategoryRule(value) {
    return value && typeof value === 'object' && !Array.isArray(value) && Object.keys(value).sort().join(',') === 'category,counterparty,type' && typeof value.counterparty === 'string' && value.counterparty.trim().length > 0 && value.counterparty.length <= 80 && ['income', 'expense'].includes(value.type) && categoryOptions.includes(value.category);
  }
  function loadCategoryRules() {
    try {
      const raw = localStorage.getItem(categoryMemoryKey); if (!raw) return;
      const parsed = JSON.parse(raw);
      if (parsed?.version !== 1 || !Array.isArray(parsed.rules)) throw new Error('invalid category memory');
      state.categoryRules = parsed.rules.filter(validCategoryRule).map(x => ({ counterparty: x.counterparty.trim(), type: x.type, category: x.category }));
      if (parsed.rules.length !== state.categoryRules.length) state.categoryMemoryWarning = 'บางรายการความจำใช้ไม่ได้ จึงไม่นำมาใช้';
    } catch {
      state.categoryRules = []; state.categoryMemoryWarning = 'อ่านความจำหมวดหมู่ไม่ได้ ข้อมูลต้นแบบจะยังใช้งานได้';
    }
  }
  function persistCategoryRules(context = 'save') {
    try { localStorage.setItem(categoryMemoryKey, JSON.stringify({ version: 1, rules: state.categoryRules })); state.categoryMemoryWarning = ''; return true; }
    catch { state.categoryMemoryWarning = context === 'delete' ? 'ลบความจำได้เฉพาะหน้านี้ บันทึกการลบในเบราว์เซอร์ไม่ได้ กฎอาจกลับมาหลังโหลดหน้าใหม่' : context === 'manual' ? 'บันทึกความจำได้เฉพาะหน้านี้ บันทึกลงเบราว์เซอร์ไม่ได้ ความจำนี้อาจหายหรือกลับเป็นค่าเดิมหลังโหลดหน้าใหม่' : 'บันทึกความจำบนเบราว์เซอร์นี้ไม่ได้ รายการยังบันทึกสำเร็จ แต่อาจไม่จำหมวดหมู่หลังปิดหน้านี้'; return false; }
  }
  function applyCategoryMemory(d) {
    if (!d || d.type === 'transfer' || !d.remember || !normalizedCounterparty(d.counterparty) || d.categoryManual) { d.memoryMatch = false; return; }
    const index = categoryRuleIndex(state.categoryRules, d.counterparty, d.type);
    if (index >= 0) { d.category = state.categoryRules[index].category; d.memoryMatch = true; }
    else { d.category = 'อื่น ๆ'; d.memoryMatch = false; }
  }
  function learnCategoryRules(transactions) {
    const rules = state.categoryRules.map(x => ({ ...x }));
    transactions.forEach(tx => {
      if (!tx.remember || tx.type === 'transfer' || !normalizedCounterparty(tx.counterparty)) return;
      const index = categoryRuleIndex(rules, tx.counterparty, tx.type), rule = { counterparty: tx.counterparty.trim().replace(/\s+/gu, ' '), type: tx.type, category: tx.category };
      if (index >= 0) rules[index] = rule; else rules.push(rule);
    });
    state.categoryRules = rules;
    return persistCategoryRules();
  }
  const fmt = (v, d = (state.decimals ? 2 : 0)) => state.hidden ? '••••••' : new Intl.NumberFormat('th-TH', { minimumFractionDigits: d, maximumFractionDigits: d }).format(v);
  const round = v => Math.round((Number(v) + Number.EPSILON) * 100) / 100;
  const safeSatang = v => Number.isFinite(v) && Number.isSafeInteger(Math.round((Number(v) + Number.EPSILON) * 100));
  const assetsTotal = () => round(Object.values(state.assets).reduce((a, b) => a + Number(b || 0), 0) + state.extra.reduce((a, x) => a + x.amount, 0));
  const debtsTotal = () => round(state.debts.reduce((a, x) => a + x.amount, 0));
  const net = () => round(assetsTotal() - debtsTotal());
  const safe = s => String(s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const accountName = id => state.names[id] || state.extra.find(x => x.id === id)?.name || id || 'เงินสด';
  const typeName = type => type === 'income' ? 'รายรับ' : type === 'expense' ? 'รายจ่าย' : 'โอนเงิน';
  const signed = tx => (tx.type === 'income' ? '+' : tx.type === 'expense' ? '−' : '↔') + '฿' + fmt(tx.amount);
  const dateLabel = value => new Intl.DateTimeFormat('th-TH', { day: 'numeric', month: 'short', year: '2-digit' }).format(new Date(value + 'T00:00:00'));
  const route = () => ['dashboard', 'transactions', 'savings', 'settings'].includes(location.hash.slice(1)) ? location.hash.slice(1) : 'dashboard';
  const nav = [['dashboard', 'ภาพรวม'], ['transactions', 'รายการ'], ['savings', 'เงินเก็บ'], ['settings', 'ตั้งค่า']];
  function focusSelector(el) {
    if (!el) return null;
    if (el.matches('#mobile-nav .mobile-add')) return '#mobile-nav .mobile-add';
    if (el.matches('.rail-add')) return '.rail-add';
    if (el.matches('.desktop-add')) return '.desktop-add';
    if (el.matches('.visibility-toggle')) return '.visibility-toggle';
    const action = el.dataset.action;
    if (action === 'toggle-balance') return el.matches('.eye-toggle') ? '.eye-toggle' : '.settings-panel [data-action="toggle-balance"]';
    if (action === 'toggle-decimals') return '.settings-panel [data-action="toggle-decimals"]';
    if (action === 'toggle-equation') return '[data-action="toggle-equation"]';
    if (el.dataset.filter) return '[data-filter="' + el.dataset.filter + '"]';
    if (el.dataset.period) return '[data-period="' + el.dataset.period + '"]';
    if (action && el.dataset.index !== undefined) return '[data-action="' + action + '"][data-index="' + el.dataset.index + '"]';
    if (action && el.dataset.id) return '[data-action="' + action + '"][data-id="' + el.dataset.id + '"]';
    if (action) return '[data-action="' + action + '"]';
    return el.id ? '#' + el.id : null;
  }
  function restoreFocus(selector = returnFocusSelector) {
    requestAnimationFrame(() => {
      const target = selector ? $(selector) : returnFocus?.isConnected ? returnFocus : null;
      if (target?.isConnected) target.focus();
      if (selector === returnFocusSelector) { returnFocus = null; returnFocusSelector = null; }
    });
  }
  function scheduleDialogFocus(selector = null, delay = 15) {
    clearTimeout(dialogFocusTimer);
    dialogFocusTimer = setTimeout(() => {
      dialogFocusTimer = null;
      if (layer.hidden) return;
      const target = selector ? $(selector, layer) : $('input:not([type=hidden]),select,button', layer) || $('.dialog', layer);
      target?.focus();
    }, delay);
  }
  function notice(text) { toast.textContent = text; toast.classList.add('visible'); clearTimeout(toastTimer); toastTimer = setTimeout(() => toast.classList.remove('visible'), 2600); }
  function renderNav() {
    const current = route();
    $('#side-nav').innerHTML = nav.map(([key, label]) => '<a class="nav-link" href="#' + key + '" ' + (current === key ? 'aria-current="page"' : '') + '>' + symbols[key] + '<span>' + label + '</span></a>').join('');
    $('#mobile-nav').innerHTML = '<a href="#dashboard" ' + (current === 'dashboard' ? 'aria-current="page"' : '') + '>' + symbols.dashboard + '<span>ภาพรวม</span></a><a href="#transactions" ' + (current === 'transactions' ? 'aria-current="page"' : '') + '>' + symbols.transactions + '<span>รายการ</span></a><button class="mobile-add" data-action="add-slip" aria-label="เพิ่มสลิป"><span class="mobile-add-mark" aria-hidden="true">+</span><span>เพิ่มสลิป</span></button><a href="#savings" ' + (current === 'savings' ? 'aria-current="page"' : '') + '>' + symbols.savings + '<span>เงินเก็บ</span></a><a href="#settings" ' + (current === 'settings' ? 'aria-current="page"' : '') + '>' + symbols.settings + '<span>ตั้งค่า</span></a>';
    $$('.visibility-toggle,.eye-toggle').forEach(b => { b.innerHTML = symbols[state.hidden ? 'eye' : 'eyeOff']; b.setAttribute('aria-label', state.hidden ? 'แสดงยอดเงิน' : 'ซ่อนยอดเงิน'); });
    document.body.classList.toggle('balance-hidden', state.hidden);
  }
  function render() {
    const r = route(), labels = { dashboard: 'ภาพรวม', transactions: 'รายการ', savings: 'เงินเก็บ', settings: 'ตั้งค่า' };
    document.title = 'keptang — ' + labels[r]; $('#page-title').textContent = labels[r];
    if (r === 'dashboard') dashboard(); else if (r === 'savings') savings(); else if (r === 'transactions') transactionsPage(); else settingsPage();
    renderNav();
  }
  function dashboard() {
    const a = assetsTotal(), d = debtsTotal(), n = net(), pct = Math.min(100, Math.max(0, n / state.goal * 100));
    view.innerHTML =
      '<div class="overview-layout">' +
      '<section class="panel net-panel"><div class="net-head"><div><p class="panel-label">มูลค่าสินทรัพย์สุทธิ</p><div class="net-amount"><span>฿</span><span class="sensitive">' + fmt(n) + '</span></div></div><button class="eye-toggle" data-action="toggle-balance" aria-label="ซ่อนยอดเงิน"></button></div>' +
      '<p class="month-summary">เปลี่ยนแปลงเดือนนี้ <strong id="month-change" class="sensitive"></strong></p>' +
      '<div class="ledger-equation"><span>สินทรัพย์ <strong class="sensitive">฿' + fmt(a) + '</strong></span><span aria-hidden="true">−</span><span>หนี้สิน <strong class="sensitive">฿' + fmt(d) + '</strong></span><span aria-hidden="true">=</span><span>สุทธิ <strong class="sensitive">฿' + fmt(n) + '</strong></span></div>' +
      '<div class="source-row"><span class="source-note">สินทรัพย์ทั้งหมด หักหนี้สินแล้ว</span><button class="text-button" data-action="toggle-equation" aria-expanded="' + state.equation + '">ดูที่มาของยอด <span aria-hidden="true">' + (state.equation ? '⌃' : '⌄') + '</span></button></div>' +
      '<div class="equation ' + (state.equation ? 'open' : '') + '" id="equation"><div class="equation-inner"><p class="equation-content">รวมเงินสด เงินฝาก หุ้น กองทุน ทองคำ และสินทรัพย์อื่น หักหนี้สินที่บันทึกไว้</p></div></div></section>' +
      '<section class="panel goal-panel"><div class="section-head"><h2>เป้าหมายเงินเก็บ</h2><button class="text-button goal-edit" data-action="edit-goal">แก้ไขเป้าหมาย</button></div><p class="goal-amount sensitive">฿' + fmt(state.goal, 0) + '</p><p class="goal-remaining">อีก ฿<span class="sensitive">' + fmt(Math.max(0, state.goal - n), 0) + '</span> ถึงเป้าหมาย</p><div class="progress-track" aria-label="ถึงเป้าหมาย ' + pct.toFixed(1) + ' เปอร์เซ็นต์"><span style="--progress:' + (pct / 100) + '"></span></div></section>' +
      '<section class="panel list-panel"><div class="section-head"><h2>รายการล่าสุด</h2><a class="text-button all-link" href="#transactions">ดูทั้งหมด</a></div><ul class="transaction-list" id="recent-list"></ul></section>' +
      '<section class="panel allocation-panel"><div class="section-head"><h2>สินทรัพย์แยกตามช่องทาง</h2></div><div class="allocation-total sensitive" id="allocation-total"></div><div class="allocation-bar" id="allocation-bar" role="img" aria-label="สัดส่วนสินทรัพย์ตามช่องทาง"></div><ul class="legend-list" id="allocation-legend"></ul><p class="callout-note">ยอดนี้เป็นมูลค่าที่บันทึกไว้ ณ 19 ต.ค. 2569 ไม่ใช่ราคาตลาดแบบเรียลไทม์</p></section>' +
      '<section class="panel chart-panel"><div class="section-head"><h2>แนวโน้มสินทรัพย์สุทธิ</h2><div class="period-tabs" role="group" aria-label="ช่วงเวลาของกราฟ"><button data-period="3" aria-pressed="' + (state.period === 3) + '">3ด.</button><button data-period="6" aria-pressed="' + (state.period === 6) + '">6ด.</button><button data-period="12" aria-pressed="' + (state.period === 12) + '">1ปี</button></div></div><div class="chart-wrap" id="chart-wrap"><div class="chart-tooltip" id="chart-tooltip"></div><div id="chart-slot"></div></div></section>' +
      '<section class="privacy-note">การโอนระหว่างบัญชีของคุณเป็นเพียงการย้ายเงิน จึงไม่ถูกนับเป็นรายรับใหม่</section></div>';
    const delta = round(n - 824200), deltaEl = $('#month-change'); deltaEl.textContent = (delta >= 0 ? '+' : '−') + '฿' + fmt(Math.abs(delta), 0); deltaEl.classList.add(delta >= 0 ? 'positive' : 'negative');
    [...state.tx].sort((x, y) => y.date.localeCompare(x.date)).slice(0, 5).forEach(tx => $('#recent-list').append(makeTxRow(tx)));
    renderChart(); renderAllocation();
  }
  const seriesMap = {
    3: { labels: ['ส.ค.', 'ก.ย.', 'ต.ค.'], values: [781300, 806450, 824200] },
    6: { labels: ['พ.ค.', 'มิ.ย.', 'ก.ค.', 'ส.ค.', 'ก.ย.', 'ต.ค.'], values: [712000, 739500, 758200, 781300, 806450, 824200] },
    12: { labels: ['พ.ย.', 'ม.ค.', 'มี.ค.', 'พ.ค.', 'ก.ค.', 'ก.ย.', 'ต.ค.'], values: [598000, 622500, 653000, 712000, 758200, 806450, 824200] }
  };
  function renderChart() {
    const s = seriesMap[state.period], vals = s.values.slice(); vals[vals.length - 1] = net();
    const W = Math.max(240, Math.floor($('#chart-slot').clientWidth || 640)), H = 210, L = 52, R = 10, T = 13, B = 30, low = Math.floor(Math.min(...vals) / 50000) * 50000 - 15000, high = Math.ceil(Math.max(...vals) / 50000) * 50000 + 15000;
    const x = i => L + i * (W - L - R) / (vals.length - 1), y = n => T + (high - n) * (H - T - B) / (high - low);
    const pts = vals.map((v, i) => [x(i), y(v)]), line = pts.map((p, i) => (i ? 'L' : 'M') + p[0].toFixed(1) + ',' + p[1].toFixed(1)).join(' ');
    const area = line + ' L' + pts.at(-1)[0] + ',' + (H - B) + ' L' + pts[0][0] + ',' + (H - B) + ' Z';
    const grid = [0, 1, 2].map(i => { const v = high - (high - low) * i / 2, yy = y(v); return '<line class="chart-grid" x1="' + L + '" x2="' + (W - R) + '" y1="' + yy + '" y2="' + yy + '"/><text class="chart-axis" x="0" y="' + (yy + 4) + '">฿' + (state.hidden ? '•••' : Math.round(v / 1000) + 'k') + '</text>'; }).join('');
    const labels = s.labels.map((label, i) => '<text class="chart-axis" text-anchor="' + (i === 0 ? 'start' : i === s.labels.length - 1 ? 'end' : 'middle') + '" x="' + x(i) + '" y="' + (H - 5) + '">' + label + '</text>').join('');
    const dots = pts.map((p, i) => '<circle class="chart-dot ' + (i === pts.length - 1 ? 'chart-point' : '') + '" data-index="' + i + '" cx="' + p[0] + '" cy="' + p[1] + '" r="' + (i === pts.length - 1 ? 4.5 : 3.2) + '" fill="' + (i === pts.length - 1 ? 'var(--surface)' : 'var(--primary)') + '" stroke="var(--primary)" stroke-width="1.5" tabindex="0" role="img" aria-label="' + s.labels[i] + ' ' + (state.hidden ? 'ยอดถูกซ่อน' : '฿' + fmt(vals[i], 0)) + '"><title>' + s.labels[i] + ' ' + (state.hidden ? 'ยอดถูกซ่อน' : '฿' + fmt(vals[i], 0)) + '</title></circle>').join('');
    $('#chart-slot').innerHTML = '<svg width="' + W + '" height="' + H + '" viewBox="0 0 ' + W + ' ' + H + '" role="img" aria-label="กราฟมูลค่าสินทรัพย์สุทธิย้อนหลัง ' + (state.period === 12 ? '1 ปี' : state.period + ' เดือน') + '"><title>แนวโน้มสินทรัพย์สุทธิ</title>' + grid + '<path class="chart-area" d="' + area + '"/><path class="chart-line" d="' + line + '"/>' + dots + labels + '</svg>';
    $$('#chart-slot .chart-dot').forEach(dot => {
      const tip = () => { const i = Number(dot.dataset.index), box = dot.getBoundingClientRect(), wrap = $('#chart-wrap').getBoundingClientRect(), t = $('#chart-tooltip'); t.textContent = s.labels[i] + ', ' + (state.hidden ? '••••••' : '฿' + fmt(vals[i], 0)); t.style.left = Math.min(Math.max(box.left - wrap.left - 30, 0), wrap.width - 145) + 'px'; t.style.top = Math.max(box.top - wrap.top - 38, 0) + 'px'; t.classList.add('visible'); };
      dot.addEventListener('mouseenter', tip); dot.addEventListener('focus', tip); dot.addEventListener('mouseleave', () => $('#chart-tooltip').classList.remove('visible')); dot.addEventListener('blur', () => $('#chart-tooltip').classList.remove('visible'));
    });
    $$('[data-period]').forEach(button => button.setAttribute('aria-pressed', String(Number(button.dataset.period) === state.period)));
  }
  function entries() {
    return Object.entries(state.assets).map(([id, amount]) => ({ id, name: state.names[id], amount, icon: meta[id]?.[1] || 'savings', kind: 'asset' })).concat(state.extra.map(x => ({ ...x, icon: 'savings', kind: 'asset' })));
  }
  function renderAllocation() {
    const list = entries(), total = assetsTotal(); $('#allocation-total').textContent = '฿' + fmt(total) + ' รวมทั้งหมด';
    list.forEach(x => {
      const seg = document.createElement('span'); seg.className = 'allocation-segment'; seg.style.width = (total ? Math.max(1, x.amount / total * 100) : 0) + '%'; seg.title = x.name + ': ฿' + fmt(x.amount); $('#allocation-bar').append(seg);
      const li = document.createElement('li'); li.className = 'legend-item'; const dot = document.createElement('i'); dot.className = 'legend-dot'; const name = document.createElement('span'); name.textContent = x.name; const amount = document.createElement('strong'); amount.className = 'sensitive'; amount.textContent = '฿' + fmt(x.amount); li.append(dot, name, amount); $('#allocation-legend').append(li);
    });
  }
  function makeTxRow(tx, table = false) {
    const row = document.createElement(table ? 'tr' : 'li'); if (!table) row.className = 'transaction-row';
    const button = document.createElement('button'); button.type = 'button'; button.className = table ? 'table-row-button row-open' : 'row-open'; button.dataset.action = 'tx-detail'; button.dataset.id = tx.id;
    const ico = document.createElement('span'); ico.className = 'row-icon ' + tx.type; ico.innerHTML = symbols[tx.type === 'transfer' ? 'transfer' : tx.type === 'income' ? 'stocks' : 'receipt'];
    const copy = document.createElement('span'); copy.className = 'row-main'; const title = document.createElement('span'); title.className = 'row-title'; title.textContent = tx.name; const subtitle = document.createElement('span'); subtitle.className = 'row-subtitle'; subtitle.textContent = tx.category + (tx.counterparty ? ', ' + tx.counterparty : '') + ', ' + accountName(tx.account); copy.append(title, subtitle);
    const amount = document.createElement('span'); amount.className = 'row-amount sensitive ' + (tx.type === 'income' ? 'positive' : tx.type === 'expense' ? 'negative' : 'neutral'); amount.textContent = signed(tx);
    if (table) { const td1 = document.createElement('td'), td2 = document.createElement('td'), td3 = document.createElement('td'), td4 = document.createElement('td'); td2.className = td3.className = 'table-date'; td2.textContent = dateLabel(tx.date); td3.textContent = typeName(tx.type); button.append(ico, copy); td1.append(button); td4.append(amount); row.append(td1, td2, td3, td4); }
    else { button.append(ico, copy, amount); row.append(button); }
    return row;
  }
  function savings() {
    view.innerHTML = '<div class="screen-stack"><div class="screen-intro"><div><h2>เงินเก็บและสินทรัพย์</h2><p>มูลค่าที่บันทึก, อัปเดต 19 ต.ค. 2569</p></div><div class="net-inline">฿<span class="sensitive">' + fmt(net()) + '</span></div></div><section class="panel"><div class="asset-group"><h3>สินทรัพย์</h3><p>รวม ฿<span class="sensitive">' + fmt(assetsTotal()) + '</span></p><ul class="channel-list" id="asset-list"></ul><div class="asset-actions"><button class="secondary-button" data-action="add-asset">+ เพิ่มสินทรัพย์</button></div></div></section><section class="panel"><div class="asset-group"><h3>หนี้สิน</h3><p>รวม ฿<span class="sensitive">' + fmt(debtsTotal()) + '</span></p><ul class="channel-list" id="debt-list"></ul><div class="asset-actions"><button class="secondary-button" data-action="add-debt">+ เพิ่มหนี้สิน</button></div></div></section><div class="privacy-note">การโอนระหว่างบัญชีของคุณเป็นเพียงการย้ายเงิน จึงไม่ถูกนับเป็นรายรับใหม่, มูลค่าที่แสดงเป็นยอดที่บันทึกไว้ ไม่ใช่ราคาตลาดแบบเรียลไทม์</div></div>';
    entries().forEach(x => $('#asset-list').append(channelRow(x)));
    state.debts.forEach(x => $('#debt-list').append(channelRow({ ...x, icon: 'debt', kind: 'debt' })));
  }
  function channelRow(x) {
    const li = document.createElement('li'); li.className = 'channel-row ' + (x.kind === 'debt' ? 'debt-row' : '');
    const i = document.createElement('span'); i.className = 'row-icon'; i.innerHTML = symbols[x.icon] || symbols.savings;
    const copy = document.createElement('span'); copy.className = 'channel-copy'; const title = document.createElement('strong'); title.textContent = x.name; const sub = document.createElement('span'); sub.textContent = x.kind === 'debt' ? 'มูลหนี้คงเหลือ' : 'มูลค่าที่บันทึก'; copy.append(title, sub);
    const amount = document.createElement('span'); amount.className = 'channel-value sensitive'; amount.textContent = '฿' + fmt(x.amount);
    const edit = document.createElement('button'); edit.className = 'edit-inline'; edit.textContent = 'แก้ไข'; edit.dataset.action = x.kind === 'debt' ? 'edit-debt' : 'edit-asset'; edit.dataset.id = x.id;
    li.append(i, copy, amount, edit); return li;
  }
  function transactionsPage() {
    const filters = [['all', 'ทั้งหมด'], ['income', 'รายรับ'], ['expense', 'รายจ่าย'], ['transfer', 'โอนเงิน']];
    view.innerHTML = '<div class="screen-stack"><div class="screen-intro"><div><h2>รายการ</h2><p>รายการตัวอย่างที่บันทึกไว้ในหน้านี้</p></div></div><div class="filter-bar"><div class="filter-tabs" role="group" aria-label="กรองประเภทรายการ">' + filters.map(([k, label]) => '<button data-filter="' + k + '" aria-pressed="' + (state.filter === k) + '">' + label + '</button>').join('') + '</div><label class="search-field">' + symbols.search + '<span class="sr-only">ค้นหารายการ</span><input id="tx-search" type="search" placeholder="ค้นหารายการ" /></label></div><section class="panel"><table class="transaction-table"><thead><tr><th>รายการ</th><th>วันที่</th><th>ประเภท</th><th>จำนวนเงิน</th></tr></thead><tbody id="tx-table"></tbody></table><div id="tx-empty" class="empty-state" hidden>ไม่พบรายการที่ตรงกับการค้นหา</div></section></div>';
    $('#tx-search').value = state.search; $('#tx-search').addEventListener('input', e => { state.search = e.target.value; renderTxTable(); }); renderTxTable();
  }
  function renderTxTable() {
    const table = $('#tx-table'); if (!table) return; table.replaceChildren();
    const query = state.search.toLocaleLowerCase('th').trim();
    const rows = [...state.tx].filter(x => (state.filter === 'all' || x.type === state.filter) && (!query || (x.name + ' ' + (x.counterparty || '') + ' ' + x.category + ' ' + accountName(x.account)).toLocaleLowerCase('th').includes(query))).sort((a, b) => b.date.localeCompare(a.date));
    rows.forEach(x => table.append(makeTxRow(x, true))); $('#tx-empty').hidden = rows.length > 0;
  }
  function settingsPage() {
    view.innerHTML = '<div class="screen-stack"><div class="screen-intro"><div><h2>ตั้งค่า</h2><p>ปรับการแสดงผลของต้นแบบนี้</p></div></div><section class="panel settings-panel"><div class="setting-row"><div class="setting-label"><strong>ซ่อนยอดเงิน</strong><span>ซ่อนจำนวนเงินในทุกหน้าจอ</span></div><button class="switch" role="switch" aria-checked="' + state.hidden + '" data-action="toggle-balance" aria-label="ซ่อนยอดเงิน"></button></div><div class="setting-row"><div class="setting-label"><strong>แสดงทศนิยม</strong><span>แสดงจำนวนเงินสองตำแหน่ง</span></div><button class="switch" role="switch" aria-checked="' + state.decimals + '" data-action="toggle-decimals" aria-label="แสดงทศนิยม"></button></div><div class="setting-row"><div class="setting-label"><strong>สกุลเงิน</strong><span>หน่วยแสดงผลของรายการ</span></div><span class="setting-value">บาทไทย (THB)</span></div><div class="setting-row"><div class="setting-label"><strong>ภาษา</strong><span>ภาษาของต้นแบบ</span></div><span class="setting-value">ไทย</span></div></section><section class="panel settings-panel"><div class="memory-head"><div><h3 id="memory-heading" tabindex="-1">ความจำหมวดหมู่</h3><p>จำคู่ค้ากับประเภทและหมวดหมู่ เพื่อเสนอหมวดหมู่เดิมในครั้งถัดไป</p></div><strong>' + state.categoryRules.length + ' รายการ</strong><button id="memory-add" class="secondary-button" data-action="add-memory-rule">+ เพิ่มความจำ</button></div><p class="memory-note">ใช้ชื่อเดียวกับช่องผู้รับ / ผู้จ่ายในรายการ และจำเฉพาะเบราว์เซอร์นี้ ไม่ซิงก์กับ LINE หรืออุปกรณ์อื่น</p><p class="memory-warning" role="status" aria-live="polite">' + safe(state.categoryMemoryWarning) + '</p><ul class="memory-rules" id="memory-rules"></ul></section><section class="panel settings-panel"><div class="setting-row export-row"><div class="setting-label"><strong>ส่งออกรายการ</strong><span>ดาวน์โหลดข้อมูลตัวอย่างเป็น CSV</span></div><button class="secondary-button" data-action="export-csv">ส่งออก CSV</button></div></section><div class="privacy-note">keptang ต้นแบบเพื่อแสดงแนวทางการจัดการเงินส่วนบุคคล, ข้อมูลทั้งหมดเป็นข้อมูลตัวอย่างและยังไม่เชื่อมต่อบัญชีจริง</div></div>';
    const list = $('#memory-rules');
    if (!state.categoryRules.length) { const empty = document.createElement('li'); empty.className = 'memory-empty'; empty.textContent = 'ยังไม่มีความจำ เพิ่มชื่อผู้รับหรือผู้จ่ายและหมวดหมู่ที่ต้องการได้'; list.append(empty); }
    state.categoryRules.forEach((rule, index) => {
      const row = document.createElement('li'); row.className = 'memory-rule';
      const label = document.createElement('span'); label.className = 'memory-rule-copy';
      const name = document.createElement('strong'); name.textContent = rule.counterparty;
      const category = document.createElement('span'); category.textContent = (rule.type === 'expense' ? 'รายจ่าย' : 'รายรับ') + ', ' + rule.category;
      label.append(name, category);
      const actions = document.createElement('div'); actions.className = 'memory-row-actions';
      const edit = document.createElement('button'); edit.type = 'button'; edit.className = 'memory-edit'; edit.dataset.action = 'edit-memory-rule'; edit.dataset.index = String(index); edit.setAttribute('aria-label', 'แก้ไขความจำ ' + rule.counterparty + ' ' + (rule.type === 'expense' ? 'รายจ่าย' : 'รายรับ')); edit.textContent = 'แก้ไข';
      const remove = document.createElement('button'); remove.type = 'button'; remove.className = 'memory-delete'; remove.dataset.action = 'delete-memory-rule'; remove.dataset.index = String(index); remove.setAttribute('aria-label', 'ลบความจำ ' + rule.counterparty + ' ' + (rule.type === 'expense' ? 'รายจ่าย' : 'รายรับ')); remove.textContent = 'ลบ';
      actions.append(edit, remove); row.append(label, actions); list.append(row);
    });
  }
  function dialog(title, subtitle, body, buttons, wide = false) {
    clearTimeout(dialogFocusTimer); dialogFocusTimer = null;
    if (layer.hidden) {
      returnFocus = document.activeElement;
      returnFocusSelector = focusSelector(returnFocus);
    }
    layer.innerHTML = '<div class="dialog-backdrop" data-action="backdrop"><section class="dialog ' + (wide ? 'wide' : '') + '" role="dialog" aria-modal="true" aria-labelledby="dialog-title"><header class="dialog-head"><div><h2 id="dialog-title">' + title + '</h2>' + (subtitle ? '<p>' + subtitle + '</p>' : '') + '</div><button class="icon-button" data-action="close-dialog" aria-label="ปิดหน้าต่าง">' + symbols.close + '</button></header><div class="dialog-body">' + body + '</div>' + (buttons ? '<footer class="dialog-foot">' + buttons + '</footer>' : '') + '</section></div>';
    layer.hidden = false;
    scheduleDialogFocus();
  }
  function closeDialog(force = false) {
    if (layer.hidden) return;
    const form = $('form[data-dirty]', layer);
    const hasSlipChanges = state.slips.some(x => x.fileUrl || x.dirty);
    if (!force && ((state.slips.length && hasSlipChanges) || form?.dataset.dirty === 'true') && !confirm('ต้องการปิดโดยไม่บันทึกข้อมูลหรือไม่?')) return;
    clearTimeout(dialogFocusTimer); dialogFocusTimer = null;
    releaseSlips();
    layer.hidden = true; layer.replaceChildren(); restoreFocus();
  }
  function releaseSlips() {
    state.slips.forEach(x => { if (x.fileUrl) URL.revokeObjectURL(x.fileUrl); });
    state.slips = []; state.activeSlip = 0; state.slipNotices = [];
  }
  function slipDraft({ file = null, demo = false, manual = false, values = {} } = {}) {
    const d = { key: file ? [file.name, file.size, file.lastModified].join('|') : null, fileName: file?.name || (demo ? 'สลิปตัวอย่าง, ' + (values.name || 'รายการ') : manual ? 'กรอกรายการเอง' : ''), fileUrl: file ? URL.createObjectURL(file) : null, demo, manual, type: values.type || 'expense', amount: values.amount || '', date: values.date || '2026-10-19', name: values.name || '', counterparty: values.counterparty || '', category: values.category || (demo ? 'อาหาร' : 'อื่น ๆ'), account: values.account || 'cash', to: values.to || 'deposits', remember: false, rememberTouched: false, categoryManual: false, memoryMatch: false, dirty: Boolean(file || demo || manual), errors: {} };
    d.remember = Boolean(d.counterparty && d.type !== 'transfer'); applyCategoryMemory(d); return d;
  }
  function addSlip() {
    releaseSlips();
    const body = '<input id="camera-file" type="file" accept="image/jpeg,image/png,image/webp" capture="environment" hidden><input id="gallery-file" type="file" accept="image/jpeg,image/png,image/webp" multiple hidden><div class="slip-options"><button class="slip-option" data-action="gallery">' + symbols.folder + '<span><strong>เลือกสลิป</strong><small>เลือกได้หลายใบ, JPEG, PNG หรือ WEBP ไม่เกิน 10 MB ต่อไฟล์</small></span></button><button class="slip-option" data-action="manual">' + symbols.transactions + '<span><strong>กรอกเอง</strong><small>บันทึกรายการโดยไม่แนบรูป</small></span></button></div><p class="file-note">ต้นแบบนี้ยังไม่อ่านสลิปอัตโนมัติ กรุณาตรวจและกรอกรายละเอียดก่อนบันทึก</p><p id="file-error" class="form-error" role="alert"></p>';
    dialog('เพิ่มรายการจากสลิป', 'ตรวจสอบรายละเอียดก่อนบันทึกทุกครั้ง', body, '<button class="secondary-button" data-action="close-dialog">ปิด</button>');
    $('#camera-file').addEventListener('change', fileSelected); $('#gallery-file').addEventListener('change', fileSelected);
  }
  function fileSelected(e) {
    const files = [...(e.target.files || [])]; if (!files.length) return;
    const valid = [], messages = [];
    files.forEach(file => {
      const reason = !['image/jpeg', 'image/png', 'image/webp'].includes(file.type) ? 'ชนิดไฟล์ไม่รองรับ' : file.size > 10 * 1024 * 1024 ? 'ไฟล์ใหญ่กว่า 10 MB' : '';
      if (reason) { messages.push(file.name + ': ' + reason); return; }
      const key = [file.name, file.size, file.lastModified].join('|');
      if (state.slips.some(x => x.key === key) || valid.some(x => x.key === key)) { messages.push(file.name + ': มีไฟล์นี้ในชุดแล้ว'); return; }
      valid.push({ file, key });
    });
    state.slipNotices = messages;
    if (valid.length) {
      valid.forEach(({ file }) => state.slips.push(slipDraft({ file })));
      state.activeSlip = Math.max(0, state.slips.length - valid.length);
      reviewForm();
    } else {
      const error = $('#file-error'); if (error) { error.textContent = messages.join(', ') || 'ไม่ได้เลือกไฟล์'; error.style.display = 'block'; }
      if ($('#review-form')) reviewForm();
      e.target.value = '';
    }
  }
  function demoSlips() {
    state.slips = [
      slipDraft({ demo: true, values: { type: 'expense', amount: '245', date: '2026-10-19', name: 'ร้านบ้านข้าว', category: 'อาหาร', account: 'cash' } }),
      slipDraft({ demo: true, values: { type: 'expense', amount: '680', date: '2026-10-19', name: 'ซูเปอร์มาร์เก็ต', category: 'ของใช้', account: 'deposits' } }),
      slipDraft({ demo: true, values: { type: 'income', amount: '1850', date: '2026-10-19', name: 'เงินปันผล', category: 'เงินปันผล', account: 'deposits' } })
    ];
    state.activeSlip = 0; state.slipNotices = []; reviewForm();
  }
  function syncSlip() {
    const f = $('#review-form'), d = state.slips[state.activeSlip]; if (!f || !d) return;
    const oldIdentity = normalizedCounterparty(d.counterparty) + '|' + d.type, selectedCategory = f.elements.category.value;
    d.type = state.slipType; d.amount = f.elements.amount.value; d.name = f.elements.name.value; d.counterparty = f.elements.counterparty.value.slice(0, 80); d.date = f.elements.date.value; d.account = f.elements.account.value; d.to = f.elements.to.value;
    const identity = normalizedCounterparty(d.counterparty) + '|' + d.type;
    if (identity !== oldIdentity) {
      d.categoryManual = false;
      d.category = 'อื่น ๆ'; d.memoryMatch = false;
      if (!d.rememberTouched) d.remember = Boolean(normalizedCounterparty(d.counterparty));
      f.elements.rememberCategory.checked = d.type !== 'transfer' && d.remember;
      applyCategoryMemory(d);
      f.elements.category.value = d.category;
    } else if (selectedCategory !== d.category) d.categoryManual = true;
    if (d.type !== 'transfer') d.remember = f.elements.rememberCategory.checked;
    d.category = f.elements.category.value;
    if (d.categoryManual) d.memoryMatch = false;
    d.dirty = true;
  }
  function updateRememberedCategory() {
    const f = $('#review-form'), d = state.slips[state.activeSlip]; if (!f || !d) return;
    syncSlip();
    if (d.remember && !d.categoryManual) { applyCategoryMemory(d); f.elements.category.value = d.category; }
    renderMemoryHint(); refreshSlipSummary();
  }
  function renderMemoryHint() {
    const d = state.slips[state.activeSlip], hint = $('#memory-hint'); if (!d || !hint) return;
    hint.textContent = d.memoryMatch ? 'จำจากรายการก่อนหน้า, ' + d.category : '';
  }
  function slipStatus(d, index) {
    const balances = { ...state.assets };
    for (let i = 0; i <= index; i++) {
      const item = state.slips[i], errors = draftErrors(item), amount = round(Number(item.amount));
      if (errors.length || (['expense', 'transfer'].includes(item.type) && balances[item.account] < amount)) return 'ข้อมูลไม่ครบ';
      if (item.type === 'expense') balances[item.account] = round(balances[item.account] - amount);
      if (item.type === 'income') balances[item.account] = round(balances[item.account] + amount);
      if (item.type === 'transfer') { balances[item.account] = round(balances[item.account] - amount); balances[item.to] = round(balances[item.to] + amount); }
      if (!safeSatang(balances[item.account]) || (item.type === 'transfer' && !safeSatang(balances[item.to]))) return 'ข้อมูลไม่ครบ';
    }
    return 'พร้อมบันทึก';
  }
  function draftErrors(d) {
    const errors = [];
    const raw = String(d.amount).trim(), value = Number(raw);
    if (!/^\d+(?:\.\d{1,2})?$/.test(raw) || !Number.isFinite(value) || value <= 0) errors.push(['amount', 'กรอกจำนวนเงินมากกว่า 0 และไม่เกิน 2 ตำแหน่งทศนิยม']);
    else if (!safeSatang(value)) errors.push(['amount', 'จำนวนเงินสูงเกินกว่าที่รองรับ']);
    if (!String(d.name).trim()) errors.push(['name', 'กรุณากรอกชื่อรายการ']);
    if (!d.date) errors.push(['date', 'กรุณาเลือกวันที่']);
    if (d.type === 'transfer' && d.account === d.to) errors.push(['to', 'เลือกบัญชีปลายทางที่ต่างจากบัญชีต้นทาง']);
    return errors;
  }
  function reviewForm({ focus = null } = {}) {
    const d = state.slips[state.activeSlip];
    if (!d) {
      const body = '<div class="slip-empty"><p>ยังไม่มีสลิปในชุดนี้</p><button type="button" class="secondary-button" data-action="queue-add-gallery">เพิ่มสลิป</button><input id="queue-gallery" type="file" accept="image/jpeg,image/png,image/webp" multiple hidden></div>';
      dialog('ตรวจสอบสลิป', 'เพิ่มสลิปเพื่อเริ่มตรวจรายการ', body, '<button class="secondary-button" data-action="close-dialog">ยกเลิก</button>'); bindQueueInput(); if (focus) scheduleDialogFocus(focus, 35); return;
    }
    state.slipType = d.type;
    const sourceOpts = '<option value="cash">เงินสด</option><option value="deposits">เงินฝากธนาคาร</option>', destOpts = '<option value="deposits">เงินฝากธนาคาร</option><option value="cash">เงินสด</option>';
    const choices = '<div class="type-choice"><button type="button" data-type="expense" aria-pressed="' + (d.type === 'expense') + '">รายจ่าย</button><button type="button" data-type="income" aria-pressed="' + (d.type === 'income') + '">รายรับ</button><button type="button" data-type="transfer" aria-pressed="' + (d.type === 'transfer') + '">โอนเงิน</button></div>';
    const rows = state.slips.map((x, i) => '<li class="slip-queue-item ' + (i === state.activeSlip ? 'active' : '') + '"><button type="button" class="slip-queue-select" data-action="select-slip" data-index="' + i + '" aria-current="' + (i === state.activeSlip ? 'true' : 'false') + '">' + (x.fileUrl ? '<img src="' + x.fileUrl + '" alt="">' : '<span class="slip-queue-mark">' + symbols.receipt + '</span>') + '<span class="slip-queue-copy"><strong>' + safe(x.fileName || 'สลิป') + '</strong><small>' + (i + 1) + ' จาก ' + state.slips.length + ', ' + slipStatus(x, i) + '</small></span></button><button type="button" class="slip-queue-remove" data-action="remove-slip" data-index="' + i + '" aria-label="ลบสลิป ' + (i + 1) + '">ลบ</button></li>').join('');
    const summary = slipSummary();
    const body = '<div class="slip-review"><div class="slip-queue-head"><strong>สลิป ' + (state.activeSlip + 1) + ' จาก ' + state.slips.length + '</strong><button type="button" class="text-button" data-action="queue-add-gallery">เพิ่มอีก</button><input id="queue-gallery" type="file" accept="image/jpeg,image/png,image/webp" multiple hidden></div><ul class="slip-queue">' + rows + '</ul>' + (state.slipNotices.length ? '<div class="slip-notices" role="status">' + state.slipNotices.map(safe).join('<br>') + '</div>' : '') + '<div class="slip-batch-summary"><strong>สรุปชุดนี้</strong><span>' + state.slips.length + ' รายการ, รายรับ ฿' + fmt(summary.income) + ', รายจ่าย ฿' + fmt(summary.expense) + ', โอน ฿' + fmt(summary.transfer) + '</span></div><form id="review-form" data-dirty="false" novalidate><p class="slip-file-name">' + safe(d.fileName || '') + '</p><div class="form-grid"><div class="form-field full"><label>ประเภทรายการ</label>' + choices + '</div><div class="form-field" id="amount-field"><label for="tx-amount">จำนวนเงิน (บาท)</label><input id="tx-amount" name="amount" type="text" inputmode="decimal" placeholder="0.00" value="' + safe(d.amount) + '"><span class="form-error" id="amount-error">' + safe(d.errors.amount || '') + '</span></div><div class="form-field"><label for="tx-date">วันที่</label><input id="tx-date" name="date" type="date" value="' + safe(d.date) + '"><span class="form-error">' + safe(d.errors.date || '') + '</span></div><div class="form-field" id="name-field"><label for="tx-name">ชื่อรายการ</label><input id="tx-name" name="name" maxlength="80" placeholder="เช่น ร้านอาหาร" value="' + safe(d.name) + '"><span class="form-error">' + safe(d.errors.name || '') + '</span></div><div class="form-field full" id="counterparty-field"><label id="counterparty-label" for="tx-counterparty">ผู้รับ / ผู้จ่าย</label><input id="tx-counterparty" name="counterparty" maxlength="80" placeholder="ไม่บังคับ" value="' + safe(d.counterparty) + '"></div><div class="form-field full memory-control" id="memory-control"><label class="memory-checkbox"><input type="checkbox" name="rememberCategory" ' + (d.remember ? 'checked' : '') + '> <span>จำหมวดหมู่สำหรับชื่อนี้</span></label><span class="hint" id="memory-hint" aria-live="polite"></span></div><div class="form-field"><label for="tx-category">หมวดหมู่</label><select id="tx-category" name="category">' + categoryOptions.map(x => '<option ' + (x === d.category ? 'selected' : '') + '>' + x + '</option>').join('') + '</select></div><div class="form-field" id="account-field"><label for="tx-account">บัญชี</label><select id="tx-account" name="account">' + sourceOpts + '</select><span class="form-error" id="account-error"></span></div><div class="form-field" id="to-field" hidden><label for="tx-to">บัญชีปลายทาง</label><select id="tx-to" name="to">' + destOpts + '</select><span class="form-error">' + safe(d.errors.to || '') + '</span></div><div class="form-field full"><span class="hint" id="type-hint"></span></div>' + (d.fileUrl ? '<div class="form-field full"><img class="receipt-preview visible" src="' + d.fileUrl + '" alt="รูปสลิปที่เลือก"></div>' : '') + '</div></form></div>';
    const primary = state.slips.length === 1 ? 'บันทึกรายการ' : 'บันทึกทั้งหมด (' + state.slips.length + ' รายการ)';
    dialog('ตรวจสอบรายการก่อนบันทึก', 'ข้อมูลตัวอย่าง, ต้นแบบนี้ไม่อ่านหรือส่งไฟล์สลิป', body, '<button class="secondary-button" data-action="close-dialog">ยกเลิก</button><button class="primary-button" data-action="save-tx">' + primary + '</button>', true);
    const form = $('#review-form'); form.elements.account.value = d.account; form.elements.to.value = d.to; form.elements.counterparty.value = d.counterparty; form.elements.rememberCategory.checked = d.remember;
    form.addEventListener('input', e => { form.dataset.dirty = 'true'; syncSlip(); renderMemoryHint(); refreshSlipSummary(); }); form.addEventListener('change', e => { form.dataset.dirty = 'true'; if (e.target === form.elements.rememberCategory) { d.rememberTouched = true; if (!form.elements.rememberCategory.checked && d.memoryMatch && !d.categoryManual) { d.category = 'อื่น ๆ'; d.memoryMatch = false; form.elements.category.value = d.category; } updateRememberedCategory(); } else { syncSlip(); renderMemoryHint(); refreshSlipSummary(); } });
    $$('[data-type]', form).forEach(b => b.addEventListener('click', () => { state.slipType = b.dataset.type; syncSlip(); $$('[data-type]', form).forEach(x => x.setAttribute('aria-pressed', String(x === b))); updateType(); renderMemoryHint(); refreshSlipSummary(); }));
    updateType(); renderMemoryHint(); bindQueueInput();
    if (focus) scheduleDialogFocus(focus, 35);
  }
  function bindQueueInput() { $('#queue-gallery')?.addEventListener('change', fileSelected); }
  function slipSummary() { return state.slips.reduce((a, d) => { const raw = String(d.amount).trim(), n = Number(raw); if (/^\d+(?:\.\d{1,2})?$/.test(raw) && safeSatang(n)) a[d.type] += n; return a; }, { income: 0, expense: 0, transfer: 0 }); }
  function refreshSlipSummary() {
    syncSlip(); const summary = slipSummary(), save = $('[data-action="save-tx"]');
    const box = $('.slip-batch-summary'); if (box) box.innerHTML = '<strong>สรุปชุดนี้</strong><span>' + state.slips.length + ' รายการ, รายรับ ฿' + fmt(summary.income) + ', รายจ่าย ฿' + fmt(summary.expense) + ', โอน ฿' + fmt(summary.transfer) + '</span>';
    $$('.slip-queue-item').forEach((item, index) => { const status = $('.slip-queue-copy small', item); if (status) status.textContent = (index + 1) + ' จาก ' + state.slips.length + ', ' + slipStatus(state.slips[index], index); });
    if (save) { save.disabled = !state.slips.length; save.textContent = state.slips.length === 1 ? 'บันทึกรายการ' : 'บันทึกทั้งหมด (' + state.slips.length + ' รายการ)'; }
  }
  function removeSlip(index) {
    syncSlip(); const [removed] = state.slips.splice(index, 1); if (removed?.fileUrl) URL.revokeObjectURL(removed.fileUrl);
    state.activeSlip = state.slips.length ? Math.min(index <= state.activeSlip ? Math.max(0, state.activeSlip - 1) : state.activeSlip, state.slips.length - 1) : 0;
    reviewForm({ focus: state.slips.length ? '[data-action="select-slip"][data-index="' + state.activeSlip + '"]' : '[data-action="queue-add-gallery"]' });
  }
  function updateType() { const f = $('#review-form'); if (!f) return; const tr = state.slipType === 'transfer'; $('#to-field').hidden = !tr; $('#counterparty-field').hidden = tr; $('#memory-control').hidden = tr; $('label[for="tx-counterparty"]', f).textContent = state.slipType === 'income' ? 'ผู้จ่าย (ไม่บังคับ)' : 'ผู้รับ (ไม่บังคับ)'; $('label[for="tx-account"]', f).textContent = tr ? 'บัญชีต้นทาง' : 'บัญชี'; $('#type-hint').textContent = tr ? 'การโอนจะย้ายยอดระหว่างบัญชีและไม่เปลี่ยนสินทรัพย์สุทธิ' : 'เลือกเงินสดหรือเงินฝากธนาคารเป็นบัญชีสำหรับรายการนี้'; }
  function invalid(id, text) { const field = $('#' + id), wrap = field?.closest('.form-field'); if (!wrap) return; wrap.classList.add('invalid'); const e = $('.form-error', wrap); if (e && text) e.textContent = text; field.setAttribute('aria-invalid', 'true'); }
  function clearErrors() { $$('.form-field.invalid', layer).forEach(x => x.classList.remove('invalid')); $$('[aria-invalid="true"]', layer).forEach(x => x.removeAttribute('aria-invalid')); }
  function saveTx() {
    if (state.saving || !state.slips.length) return;
    syncSlip(); const copies = { ...state.assets }, pending = [];
    state.slips.forEach(d => {
      d.errors = Object.fromEntries(draftErrors(d)); const value = Number(d.amount), amount = round(value);
      if (Object.keys(d.errors).length) return;
      if (['expense', 'transfer'].includes(d.type) && Number(copies[d.account]) < amount) d.errors.account = 'ยอดเงินในบัญชีต้นทางไม่พอ เลือกบัญชีอื่น';
      if (!d.errors.account && d.type === 'expense') copies[d.account] = round(copies[d.account] - amount);
      if (!d.errors.account && d.type === 'income') copies[d.account] = round(copies[d.account] + amount);
      if (!d.errors.account && d.type === 'transfer' && !d.errors.to) { copies[d.account] = round(copies[d.account] - amount); copies[d.to] = round(copies[d.to] + amount); }
      const accountSafe = safeSatang(copies[d.account]) && (d.type !== 'transfer' || safeSatang(copies[d.to]));
      const assetSafe = safeSatang(Object.values(copies).reduce((a, b) => a + b, 0) + state.extra.reduce((a, x) => a + x.amount, 0));
      if ((!accountSafe || !assetSafe) && !d.errors.amount) d.errors.amount = 'จำนวนเงินสูงเกินกว่าที่รองรับ';
      if (!Object.keys(d.errors).length) pending.push({ type: d.type, amount, name: d.name.trim(), counterparty: d.type === 'transfer' ? '' : d.counterparty.trim().replace(/\s+/gu, ' ').normalize('NFC'), remember: d.type !== 'transfer' && d.remember && Boolean(normalizedCounterparty(d.counterparty)), category: d.type === 'transfer' ? 'โอนเงิน' : d.category, date: d.date, account: d.account, to: d.type === 'transfer' ? d.to : undefined, source: d.demo ? 'สลิปตัวอย่าง' : d.fileUrl ? 'สลิป' : 'กรอกเอง' });
    });
    const finalNetAssets = Object.values(copies).reduce((a, b) => a + b, 0) + state.extra.reduce((a, x) => a + x.amount, 0);
    if (!safeSatang(finalNetAssets) || !safeSatang(finalNetAssets - debtsTotal())) state.slips.at(-1).errors.amount ||= 'จำนวนเงินสูงเกินกว่าที่รองรับ';
    const firstInvalid = state.slips.findIndex(x => Object.keys(x.errors).length);
    if (firstInvalid >= 0 || pending.length !== state.slips.length) {
      state.activeSlip = Math.max(0, firstInvalid); reviewForm();
      const d = state.slips[state.activeSlip], pair = Object.entries(d.errors)[0], id = { amount: 'tx-amount', name: 'tx-name', date: 'tx-date', account: 'tx-account', to: 'tx-to' }[pair?.[0]];
      if (id) { invalid(id, pair[1]); scheduleDialogFocus('#' + id, 30); } return;
    }
    state.saving = true; const save = $('[data-action="save-tx"]'); if (save) save.disabled = true;
    pending.forEach(tx => { tx.id = 'tx-' + Date.now() + '-' + (++state.txCounter); });
    state.assets = copies; state.tx.unshift(...pending); const memorySaved = learnCategoryRules(pending); state.saving = false; closeDialog(true); render(); notice(memorySaved ? 'บันทึก ' + pending.length + ' รายการในข้อมูลตัวอย่างแล้ว' : state.categoryMemoryWarning);
  }
  function detail(id) {
    const tx = state.tx.find(x => x.id === id); if (!tx) return;
    const acct = tx.type === 'transfer' ? accountName(tx.account) + ' → ' + accountName(tx.to) : accountName(tx.account);
    const body = '<div class="detail-summary"><span class="row-icon ' + tx.type + '">' + symbols[tx.type === 'transfer' ? 'transfer' : tx.type === 'income' ? 'stocks' : 'receipt'] + '</span><strong class="sensitive">' + signed(tx) + '</strong><span class="hint">' + typeName(tx.type) + ', ' + safe(tx.category) + '</span></div><dl class="detail-list"><div><dt>ชื่อรายการ</dt><dd>' + safe(tx.name) + '</dd></div>' + (tx.counterparty ? '<div><dt>' + (tx.type === 'income' ? 'ผู้จ่าย' : tx.type === 'expense' ? 'ผู้รับ' : 'คู่ค้า') + '</dt><dd>' + safe(tx.counterparty) + '</dd></div>' : '') + '<div><dt>วันที่</dt><dd>' + dateLabel(tx.date) + '</dd></div><div><dt>บัญชี</dt><dd>' + safe(acct) + '</dd></div><div><dt>แหล่งที่มา</dt><dd>' + safe(tx.source || 'กรอกเอง') + '</dd></div></dl>';
    dialog('รายละเอียดรายการ', 'ข้อมูลตัวอย่าง', body, '<button class="secondary-button" data-action="close-dialog">ปิด</button>');
  }
  function goalDialog() { dialog('แก้ไขเป้าหมาย', 'กำหนดเป้าหมายเพื่อดูความคืบหน้า', '<div class="form-field" id="goal-field"><label for="goal-value">เป้าหมายสินทรัพย์สุทธิ (บาท)</label><input id="goal-value" type="number" min="1" step="1" value="' + state.goal + '"><span class="form-error">กรอกเป้าหมายมากกว่า 0</span></div>', '<button class="secondary-button" data-action="close-dialog">ยกเลิก</button><button class="primary-button" data-action="save-goal">บันทึก</button>'); }
  function saveGoal() { const input = $('#goal-value'), value = Number(input.value); if (!Number.isFinite(value) || value <= 0) { invalid('goal-value', 'กรอกเป้าหมายมากกว่า 0'); input.focus(); return; } if (!safeSatang(value)) { invalid('goal-value', 'จำนวนเงินสูงเกินกว่าที่รองรับ'); input.focus(); return; } state.goal = round(value); closeDialog(true); render(); notice('อัปเดตเป้าหมายแล้ว'); }
  function balanceDialog(kind, item = null) {
    const debt = kind === 'debt', title = (item ? 'แก้ไข' : 'เพิ่ม') + (debt ? 'หนี้สิน' : 'สินทรัพย์');
    const body = '<form id="balance-form" data-dirty="false" novalidate><div class="form-grid"><div class="form-field full"><label for="balance-name">ชื่อ' + (debt ? 'หนี้สิน' : 'สินทรัพย์') + '</label><input id="balance-name" maxlength="60" value="' + safe(item?.name || '') + '" placeholder="เช่น ' + (debt ? 'สินเชื่อส่วนบุคคล' : 'บัญชีออมทรัพย์') + '"><span class="form-error">กรุณากรอกชื่อ</span></div><div class="form-field full"><label for="balance-value">' + (debt ? 'ยอดหนี้คงเหลือ' : 'มูลค่าปัจจุบัน') + ' (บาท)</label><input id="balance-value" type="number" min="0" step="0.01" inputmode="decimal" value="' + (item?.amount ?? '') + '" placeholder="0.00"><span class="form-error">กรอกจำนวนเงินตั้งแต่ 0 และไม่เกิน 2 ตำแหน่งทศนิยม</span></div><p class="hint form-field full">ยอดนี้เป็นข้อมูลตัวอย่างที่บันทึกไว้ ไม่ได้อัปเดตราคาตลาดอัตโนมัติ</p></div></form>';
    dialog(title, 'บันทึกยอดจำลองเพื่อดูผลต่อสินทรัพย์สุทธิ', body, '<button class="secondary-button" data-action="close-dialog">ยกเลิก</button><button class="primary-button" data-action="save-balance" data-kind="' + kind + '" data-id="' + (item?.id || '') + '">บันทึก</button>');
    $('#balance-form').addEventListener('input', e => e.currentTarget.dataset.dirty = 'true');
  }
  function saveBalance(btn) {
    const name = $('#balance-name').value.trim(), raw = $('#balance-value').value.trim(), value = Number(raw); clearErrors(); let ok = true;
    if (!name) { invalid('balance-name', 'กรุณากรอกชื่อ'); ok = false; }
    if (!/^\d+(?:\.\d{1,2})?$/.test(raw) || !Number.isFinite(value) || value < 0) { invalid('balance-value', 'กรอกจำนวนเงินตั้งแต่ 0 และไม่เกิน 2 ตำแหน่งทศนิยม'); ok = false; }
    else if (!safeSatang(value)) { invalid('balance-value', 'จำนวนเงินสูงเกินกว่าที่รองรับ'); ok = false; }
    if (ok) {
      const assetValues = entries().map(x => x.id === btn.dataset.id ? value : x.amount);
      const debtValues = state.debts.map(x => x.id === btn.dataset.id ? value : x.amount);
      if (btn.dataset.kind === 'asset' && !btn.dataset.id) assetValues.push(value);
      if (btn.dataset.kind === 'debt' && !btn.dataset.id) debtValues.push(value);
      if (btn.dataset.kind === 'asset' && !safeSatang(assetValues.reduce((a, b) => a + b, 0))) { invalid('balance-value', 'จำนวนเงินสูงเกินกว่าที่รองรับ'); ok = false; }
      if (btn.dataset.kind === 'debt' && !safeSatang(debtValues.reduce((a, b) => a + b, 0))) { invalid('balance-value', 'จำนวนเงินสูงเกินกว่าที่รองรับ'); ok = false; }
    }
    if (!ok) { $('[aria-invalid="true"]', layer)?.focus(); return; }
    const id = btn.dataset.id, kind = btn.dataset.kind;
    if (kind === 'asset') {
      if (Object.hasOwn(state.assets, id)) { state.assets[id] = round(value); state.names[id] = name; }
      else if (id) { const x = state.extra.find(x => x.id === id); if (x) { x.name = name; x.amount = round(value); } }
      else state.extra.push({ id: 'asset-' + Date.now(), name, amount: round(value) });
    } else { const x = state.debts.find(x => x.id === id); if (x) { x.name = name; x.amount = round(value); } else state.debts.push({ id: 'debt-' + Date.now(), name, amount: round(value) }); }
    closeDialog(true); render(); notice('อัปเดตยอดตัวอย่างแล้ว');
  }
  function exportCsv() {
    if (!state.tx.length) { notice('ยังไม่มีรายการให้ส่งออก'); return; }
    const q = x => { let s = String(x ?? ''); if (/^[\s\u0000-\u001f]*[=+\-@]/.test(s)) s = "'" + s; return '"' + s.replace(/"/g, '""') + '"'; };
    const rows = [['วันที่', 'ประเภท', 'ชื่อรายการ', 'ผู้รับ / ผู้จ่าย', 'หมวดหมู่', 'จำนวนเงิน (THB)', 'บัญชีต้นทาง', 'บัญชีปลายทาง', 'แหล่งที่มา'], ...state.tx.map(x => [x.date, typeName(x.type), x.name, x.counterparty || '', x.category, x.amount.toFixed(2), accountName(x.account), x.to ? accountName(x.to) : '', x.source || 'กรอกเอง'])];
    const url = URL.createObjectURL(new Blob(['\uFEFF' + rows.map(row => row.map(q).join(',')).join('\r\n')], { type: 'text/csv;charset=utf-8' }));
    const a = document.createElement('a'); a.href = url; a.download = 'keptang-sample-transactions.csv'; a.click(); setTimeout(() => URL.revokeObjectURL(url), 500); notice('ดาวน์โหลด CSV ข้อมูลตัวอย่างแล้ว');
  }
  function deleteCategoryRule(index) {
    const rule = state.categoryRules[index]; if (!rule || !confirm('ลบความจำหมวดหมู่ของ ' + rule.counterparty + ' หรือไม่?')) return;
    state.categoryRules.splice(index, 1); const saved = persistCategoryRules('delete'); settingsPage();
    restoreFocus(index < state.categoryRules.length ? '[data-action="delete-memory-rule"][data-index="' + index + '"]' : '#memory-heading');
    if (!saved) notice(state.categoryMemoryWarning);
  }
  function memoryRuleDialog(index = -1) {
    const rule = state.categoryRules[index], editing = Boolean(rule);
    const category = categoryOptions.map(option => '<option value="' + safe(option) + '" ' + (option === (rule?.category || 'อื่น ๆ') ? 'selected' : '') + '>' + safe(option) + '</option>').join('');
    const body = '<form id="memory-form" data-dirty="false" novalidate><div class="form-grid"><div class="form-field full"><label for="memory-name">ชื่อผู้รับ / ผู้จ่าย</label><input id="memory-name" name="counterparty" maxlength="80" autocomplete="off" value="' + safe(rule?.counterparty || '') + '" aria-describedby="memory-name-error" required><span id="memory-name-error" class="form-error" role="alert"></span></div><div class="form-field"><label for="memory-type">ประเภทรายการ</label><select id="memory-type" name="type"><option value="expense" ' + (!rule || rule.type === 'expense' ? 'selected' : '') + '>รายจ่าย</option><option value="income" ' + (rule?.type === 'income' ? 'selected' : '') + '>รายรับ</option></select></div><div class="form-field"><label for="memory-category">หมวดหมู่</label><select id="memory-category" name="category">' + category + '</select></div></div></form>';
    dialog(editing ? 'แก้ไขความจำ' : 'เพิ่มความจำ', 'กำหนดหมวดหมู่สำหรับชื่อผู้รับหรือผู้จ่ายนี้', body, '<button type="button" class="secondary-button" data-action="close-dialog">ยกเลิก</button><button type="submit" form="memory-form" class="primary-button">บันทึกความจำ</button>');
    $('#memory-form').addEventListener('input', e => e.currentTarget.dataset.dirty = 'true');
    $('#memory-form').addEventListener('change', e => e.currentTarget.dataset.dirty = 'true');
    $('#memory-form').addEventListener('submit', e => { e.preventDefault(); saveMemoryRule(index); });
  }
  function saveMemoryRule(index) {
    const input = $('#memory-name'), name = String(input.value).normalize('NFC').trim().replace(/\s+/gu, ' '), type = $('#memory-type').value, category = $('#memory-category').value;
    clearErrors();
    if (!name) { invalid('memory-name', 'กรุณากรอกชื่อผู้รับหรือผู้จ่าย'); input.focus(); return; }
    if (name.length > 80) { invalid('memory-name', 'ชื่อต้องไม่เกิน 80 ตัวอักษร'); input.focus(); return; }
    if (!['income', 'expense'].includes(type) || !categoryOptions.includes(category)) return;
    const existing = state.categoryRules[index];
    const others = state.categoryRules.filter((_, current) => current !== index);
    if (categoryRuleIndex(others, name, type) >= 0) { invalid('memory-name', 'มีความจำสำหรับชื่อนี้และประเภทรายการนี้แล้ว กรุณาแก้ไขรายการเดิม'); input.focus(); return; }
    const updated = { counterparty: name, type, category };
    if (existing) state.categoryRules[index] = updated; else state.categoryRules.push(updated);
    const saved = persistCategoryRules('manual'), focusIndex = existing ? index : state.categoryRules.length - 1;
    returnFocusSelector = '[data-action="edit-memory-rule"][data-index="' + focusIndex + '"]';
    closeDialog(true); settingsPage(); restoreFocus(returnFocusSelector);
    notice(saved ? 'บันทึกความจำแล้ว' : state.categoryMemoryWarning);
  }
  function click(e) {
    const b = e.target.closest('[data-action],[data-period],[data-filter],[data-type]'); if (!b) return;
    if (b.dataset.period) { state.period = Number(b.dataset.period); renderChart(); return; }
    if (b.dataset.filter) { const selector = focusSelector(b); state.filter = b.dataset.filter; transactionsPage(); restoreFocus(selector); return; }
    if (b.dataset.type) return;
    switch (b.dataset.action) {
      case 'add-slip': addSlip(); break;
      case 'camera': $('#camera-file').click(); break;
      case 'gallery': $('#gallery-file').click(); break;
      case 'demo-slip': demoSlips(); break;
      case 'manual': state.slips = [slipDraft({ manual: true })]; state.activeSlip = 0; reviewForm(); break;
      case 'queue-add-gallery': $('#queue-gallery')?.click(); break;
      case 'select-slip': syncSlip(); state.activeSlip = Number(b.dataset.index); reviewForm({ focus: '[data-action="select-slip"][data-index="' + state.activeSlip + '"]' }); break;
      case 'remove-slip': removeSlip(Number(b.dataset.index)); break;
      case 'close-dialog': closeDialog(); break;
      case 'backdrop': if (e.target === b) closeDialog(); break;
      case 'toggle-balance': { const selector = focusSelector(b); state.hidden = !state.hidden; render(); restoreFocus(selector); break; }
      case 'toggle-decimals': { const selector = focusSelector(b); state.decimals = !state.decimals; render(); restoreFocus(selector); break; }
      case 'toggle-equation': { const selector = focusSelector(b); state.equation = !state.equation; render(); restoreFocus(selector); break; }
      case 'edit-goal': goalDialog(); break;
      case 'save-goal': saveGoal(); break;
      case 'save-tx': saveTx(); break;
      case 'tx-detail': detail(b.dataset.id); break;
      case 'add-asset': balanceDialog('asset'); break;
      case 'add-debt': balanceDialog('debt'); break;
      case 'edit-asset': { const id = b.dataset.id, item = Object.hasOwn(state.assets, id) ? { id, name: state.names[id], amount: state.assets[id] } : state.extra.find(x => x.id === id); if (item) balanceDialog('asset', item); break; }
      case 'edit-debt': { const x = state.debts.find(x => x.id === b.dataset.id); if (x) balanceDialog('debt', x); break; }
      case 'save-balance': saveBalance(b); break;
      case 'export-csv': exportCsv(); break;
      case 'delete-memory-rule': deleteCategoryRule(Number(b.dataset.index)); break;
      case 'add-memory-rule': memoryRuleDialog(); break;
      case 'edit-memory-rule': memoryRuleDialog(Number(b.dataset.index)); break;
      default: break;
    }
  }
  document.addEventListener('click', click);
  document.addEventListener('keydown', e => {
    if (e.key === 'Escape' && !layer.hidden) { closeDialog(); return; }
    if (e.key !== 'Tab' || layer.hidden) return;
    const els = $$('button:not(:disabled),input:not([type=hidden]):not([disabled]),select:not([disabled]),a[href]', layer).filter(x => !x.closest('[hidden]'));
    if (!els.length) return; if (e.shiftKey && document.activeElement === els[0]) { e.preventDefault(); els.at(-1).focus(); } else if (!e.shiftKey && document.activeElement === els.at(-1)) { e.preventDefault(); els[0].focus(); }
  });
  window.addEventListener('hashchange', () => { if (!layer.hidden) closeDialog(true); render(); window.scrollTo(0, 0); });
  window.addEventListener('resize', () => { if ($('#chart-slot')) renderChart(); });
  loadCategoryRules(); render();
})();
