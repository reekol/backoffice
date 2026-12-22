(() => {
  'use strict';
  const $ = (id) => document.getElementById(id);
  const state = { view: 'records', offset: 0, limit: 50, total: 0, ulidSearch: '', records: [], selected: null, expandedULID: '', detailTab: 'json', responseTab: 'body', response: null, toastTimer: null, socket: null, socketFilter: null, reconnectTimer: null, reconnectAttempts: 0, liveEnabled: false, liveConnectedOnce: false, statsRows: [] };
  const esc = (v) => String(v ?? '');
  const pretty = (value) => JSON.stringify(value, null, 2);
  const fmtTime = (value) => { const d = new Date(value); return Number.isNaN(d.getTime()) ? esc(value) : d.toLocaleString(undefined, {year:'numeric',month:'short',day:'2-digit',hour:'2-digit',minute:'2-digit',second:'2-digit',hour12:false,timeZone:'UTC'}) + ' UTC'; };
  function relativeTime(value) {
    const timestamp = new Date(value).getTime();
    if (Number.isNaN(timestamp)) return '';
    const seconds = Math.round((timestamp - Date.now()) / 1000);
    const units = [['year', 31536000], ['month', 2592000], ['day', 86400], ['hour', 3600], ['minute', 60]];
    const future = seconds > 0;
    const distance = Math.abs(seconds);
    if (distance < 45) return future ? 'in a few seconds' : 'just now';
    for (const [unit, size] of units) {
      const amount = Math.floor(distance / size);
      if (amount >= 1) return future ? `in ${amount} ${unit}${amount === 1 ? '' : 's'}` : `${amount} ${unit}${amount === 1 ? '' : 's'} ago`;
    }
    return future ? 'in a minute' : '1 minute ago';
  }
  function updateRelativeTimes() {
    document.querySelectorAll('.time-ago[data-time]').forEach(el => { el.textContent = relativeTime(el.dataset.time); });
  }
  function toast(message) { const el = $('toast'); el.textContent = message; el.classList.add('show'); clearTimeout(state.toastTimer); state.toastTimer = setTimeout(() => el.classList.remove('show'), 2600); }
  async function api(path, options = {}) { const response = await fetch(path, { ...options, headers: { ...(options.headers || {}) } }); const text = await response.text(); let data = null; try { data = text ? JSON.parse(text) : null; } catch { data = text; } if (!response.ok) throw Object.assign(new Error(data?.error || response.statusText || 'Request failed'), { status: response.status, data }); return { response, data, text }; }
  function switchView(view) {
    state.view = view;
    $('view-records').classList.toggle('hidden', view !== 'records');
    $('view-stats').classList.toggle('hidden', view !== 'stats');
    $('view-sandbox').classList.toggle('hidden', view !== 'sandbox');
    $('page-title').textContent = view === 'records' ? 'Stored requests' : view === 'stats' ? 'Statistics' : 'API sandbox';
    document.querySelectorAll('.nav-item').forEach(b => b.classList.toggle('active', b.dataset.view === view));
    if (view === 'sandbox') $('http-method').focus();
    else if (view === 'stats') loadStats();
    else loadRecords();
    // Navigation must not tear down a healthy socket. Keep one subscription alive
    // while moving between Records, Statistics and Sandbox.
    if (state.liveEnabled) connectLive();
  }
  async function checkHealth() { try { const {data} = await api('/api/health'); $('health-dot').className = 'status-dot online'; $('health-text').textContent = data.status === 'ok' ? 'API operational' : 'API response received'; } catch { $('health-dot').className = 'status-dot offline'; $('health-text').textContent = 'API unavailable'; } }
  function preview(json) { try { const s = pretty(typeof json === 'string' ? JSON.parse(json) : json).replace(/\s+/g,' '); return s.length > 68 ? s.slice(0,65) + '…' : s; } catch { return esc(json); } }
  function cell(text, cls) { const td = document.createElement('td'); if (cls) td.className = cls; td.textContent = text; return td; }
  function formatDecimal(value) {
    const text = String(value ?? '0');
    const parts = text.split('.');
    parts[0] = (parts[0] || '0').replace(/\B(?=(\d{3})+(?!\d))/g, ',');
    return parts.length > 1 ? `${parts[0]}.${parts[1]}` : parts[0];
  }
  function decimalParts(value) {
    const text = String(value ?? '0').trim();
    if (!/^[+-]?\d+(?:\.\d+)?$/.test(text)) return { integer: 0n, scale: 0 };
    const negative = text.startsWith('-');
    const unsigned = text.replace(/^[+-]/, '');
    const [whole, fraction = ''] = unsigned.split('.');
    const digits = `${whole}${fraction}`.replace(/^0+(?=\d)/, '') || '0';
    return { integer: (negative ? -1n : 1n) * BigInt(digits), scale: fraction.length };
  }
  function sumDecimals(values) {
    const parts = values.map(decimalParts);
    const scale = parts.reduce((max, part) => Math.max(max, part.scale), 0);
    const total = parts.reduce((sum, part) => sum + part.integer * (10n ** BigInt(scale - part.scale)), 0n);
    return { integer: total, scale };
  }
  function subtractDecimals(left, right) {
    const scale = Math.max(left.scale, right.scale);
    return {
      integer: left.integer * (10n ** BigInt(scale - left.scale)) - right.integer * (10n ** BigInt(scale - right.scale)),
      scale
    };
  }
  function formatScaled(value, minFraction = 0) {
    let { integer, scale } = value;
    const negative = integer < 0n; if (negative) integer = -integer;
    let digits = integer.toString().padStart(scale + 1, '0');
    let whole = scale ? digits.slice(0, -scale) : digits;
    let fraction = scale ? digits.slice(-scale) : '';
    fraction = fraction.replace(/0+$/, '');
    while (fraction.length < minFraction) fraction += '0';
    whole = whole.replace(/\B(?=(\d{3})+(?!\d))/g, ',');
    return `${negative ? '-' : ''}${whole}${fraction ? `.${fraction}` : ''}`;
  }
  function overallRtp(totalWin, totalBet) {
    if (totalBet.integer === 0n) return '—';
    // Percentage to two decimal places, rounded half-up, using integer arithmetic only.
    const numerator = totalWin.integer * (10n ** BigInt(totalBet.scale)) * 10000n;
    const denominator = totalBet.integer * (10n ** BigInt(totalWin.scale));
    if (denominator === 0n) return '—';
    const sign = (numerator < 0n) !== (denominator < 0n) ? '-' : '';
    const n = numerator < 0n ? -numerator : numerator;
    const d = denominator < 0n ? -denominator : denominator;
    const rounded = (n * 2n + d) / (2n * d);
    const whole = rounded / 100n; const fraction = (rounded % 100n).toString().padStart(2, '0');
    return `${sign}${whole.toLocaleString()}.${fraction}%`;
  }
  function renderStatsTotals(rows) {
    const deposits = sumDecimals(rows.map(item => item.deposits || '0'));
    const withdrawals = sumDecimals(rows.map(item => item.withdrawals || '0'));
    const totalBet = sumDecimals(rows.map(item => item.totalBet || '0'));
    const totalWin = sumDecimals(rows.map(item => item.totalWin || '0'));
    const count = rows.reduce((sum, item) => sum + BigInt(item.count || 0), 0n);
    $('stats-total-deposits').textContent = formatScaled(deposits);
    $('stats-total-withdrawals').textContent = formatScaled(withdrawals);
    $('stats-overall-rtp').textContent = overallRtp(totalWin, totalBet);
    $('stats-total-count').textContent = count.toLocaleString();
    $('stats-total-ggr').textContent = formatScaled(subtractDecimals(totalBet, totalWin));
  }
  function renderStats() {
    const body = $('stats-body'); body.replaceChildren();
    const endpointQuery = $('stats-endpoint-filter').value.trim().toLowerCase();
    const nameQuery = $('stats-name-filter').value.trim().toLowerCase();
    const periodQuery = $('stats-period-filter').value.trim().toLowerCase();
    const rows = state.statsRows.filter(item => {
      const crc = Number(item.endpointCrc32 || 0) >>> 0;
      const hex = `0x${crc.toString(16).toUpperCase().padStart(8, '0')}`;
      const endpointMatch = !endpointQuery || hex.toLowerCase().includes(endpointQuery) || String(crc).includes(endpointQuery);
      const nameMatch = !nameQuery || String(item.name || '').toLowerCase().includes(nameQuery);
      const periodMatch = !periodQuery || String(item.period || '').toLowerCase().includes(periodQuery);
      return endpointMatch && nameMatch && periodMatch;
    });
    renderStatsTotals(rows);
    if (!rows.length) {
      const tr = document.createElement('tr');
      const message = state.statsRows.length ? 'No statistics match the current filters.' : 'No transaction statistics yet.';
      const td = cell(message, 'empty-cell'); td.colSpan = 8; tr.append(td); body.append(tr);
    }
    rows.forEach(item => {
      const crc = Number(item.endpointCrc32 || 0) >>> 0;
      const crcCell = cell(`0x${crc.toString(16).toUpperCase().padStart(8, '0')}`, 'crc-cell'); crcCell.title = `Decimal: ${crc}`;
      const deposits = item.deposits || "0"; const withdrawals = item.withdrawals || "0";
      const tr = document.createElement('tr');
      tr.append(crcCell, cell(item.name || '(empty)'), cell(item.period || 'Unknown'), cell(formatDecimal(deposits)), cell(formatDecimal(withdrawals)), cell(formatScaled(subtractDecimals(decimalParts(item.totalBet || '0'), decimalParts(item.totalWin || '0')))), cell(item.rtp || '—'), cell(Number(item.count || 0).toLocaleString()));
      body.append(tr);
    });
    $('stats-summary').textContent = `${rows.length.toLocaleString()} of ${state.statsRows.length.toLocaleString()} aggregate groups`;
  }
  async function loadStats() {
    const body = $('stats-body'); body.replaceChildren();
    const loading = document.createElement('tr'); const loadingCell = cell('Loading statistics…', 'empty-cell'); loadingCell.colSpan = 8; loading.append(loadingCell); body.append(loading);
    try {
      const {data} = await api('/api/stats'); state.statsRows = data.items || []; renderStats();
    } catch (e) { body.replaceChildren(); const tr = document.createElement('tr'); const td = cell(`Unable to load statistics: ${e.message}`, 'empty-cell'); td.colSpan = 8; tr.append(td); body.append(tr); toast(e.message); }
  }

  async function loadRecords() {
    $('records-body').replaceChildren(); const loading = document.createElement('tr'); const td = cell('Loading records…','empty-cell'); td.colSpan = 7; loading.append(td); $('records-body').append(loading);
    try {
      const {data} = await api(`/api/requests?limit=${state.limit}&offset=${state.offset}&ulid=${encodeURIComponent(state.ulidSearch)}`); state.records = data.items || []; state.total = data.total || 0; renderRecords();
      $('stat-total').textContent = Number(state.total).toLocaleString(); $('stat-showing').textContent = state.records.length; $('stat-page').textContent = state.total ? `${Math.floor(state.offset/state.limit)+1} / ${Math.max(1,Math.ceil(state.total/state.limit))}` : '0';
    } catch (e) { $('records-body').replaceChildren(); const row = document.createElement('tr'); const empty = cell(`Unable to load records: ${e.message}`,'empty-cell'); empty.colSpan=7; row.append(empty); $('records-body').append(row); toast(e.message); }
  }
  function renderRecords() {
    const tbody = $('records-body'); tbody.replaceChildren(); const rows = state.records;
    if (!rows.length) { const tr=document.createElement('tr'), td=cell(state.ulidSearch ? 'No requests match the current search criteria.' : 'No requests stored yet. Send one from the API sandbox.','empty-cell'); td.colSpan=7; tr.append(td); tbody.append(tr); }
    rows.forEach(r => {
      const tr=document.createElement('tr');
      const crc = Number(r.endpointCrc32 || 0) >>> 0;
      const crcCell = cell(`0x${crc.toString(16).toUpperCase().padStart(8, '0')}`,'crc-cell');
      crcCell.title = `Decimal: ${crc}`;
      const timeCell = cell('');
      timeCell.className = 'time-cell';
      const absoluteTime = document.createElement('span'); absoluteTime.className = 'time-value'; absoluteTime.textContent = fmtTime(r.timestamp);
      const ago = document.createElement('span'); ago.className = 'time-ago'; ago.dataset.time = r.timestamp; ago.textContent = relativeTime(r.timestamp);
      timeCell.append(absoluteTime, ago);
      tr.append(cell(r.id,'id-cell'),cell(r.ulid,'ulid-cell'),timeCell,cell(preview(r.json),'preview-cell'),crcCell);
      let count=0; try { count=Object.keys(r.headers||{}).length; } catch {}
      const pill=cell(`${count} headers`); const span=document.createElement('span'); span.className='count-pill'; span.textContent=pill.textContent; pill.replaceChildren(span); tr.append(pill);
      const action=cell(''); const btn=document.createElement('button'); btn.className='row-open'; btn.textContent=state.expandedULID===r.ulid?'Hide ↑':'View ↓'; btn.setAttribute('aria-expanded',state.expandedULID===r.ulid?'true':'false'); btn.addEventListener('click',()=>openDetail(r.ulid)); action.append(btn); tr.append(action); tbody.append(tr);
      if (state.expandedULID===r.ulid && state.selected) tbody.append(renderAccordion(state.selected));
    });
    $('records-summary').textContent = `${rows.length} shown · ${state.total.toLocaleString()} total`; $('prev-page').disabled=state.offset<=0; $('next-page').disabled=state.offset+state.limit>=state.total;
  }
  function renderAccordion(record) {
    const row=document.createElement('tr'); row.className='accordion-row';
    const td=document.createElement('td'); td.colSpan=7;
    const panel=document.createElement('section'); panel.className='accordion-panel';
    const heading=document.createElement('div'); heading.className='accordion-heading';
    const info=document.createElement('div'); const title=document.createElement('strong'); title.textContent=`Request #${record.id}`; const ulid=document.createElement('code'); ulid.textContent=record.ulid; info.append(title,ulid);
    const meta=document.createElement('span'); meta.className='accordion-meta'; meta.textContent=`Received ${fmtTime(record.timestamp)} · Database ID ${record.id} · Endpoint CRC32 ${record.endpointCrc32 ?? 0}`;
    const close=document.createElement('button'); close.className='button button-quiet'; close.textContent='Collapse'; close.addEventListener('click',closeDetail);
    heading.append(info,meta,close); panel.append(heading);
    const tabs=document.createElement('div'); tabs.className='detail-tabs accordion-tabs';
    for (const [key,label] of [['json','JSON payload'],['headers','HTTP headers']]) { const b=document.createElement('button'); b.className=`detail-tab${state.detailTab===key?' active':''}`; b.textContent=label; b.dataset.detailTab=key; tabs.append(b); }
    panel.append(tabs);
    const code=document.createElement('pre'); code.className='detail-code accordion-code'; const value=state.detailTab==='json'?record.json:record.headers; code.textContent=pretty(value); panel.append(code);
    const actions=document.createElement('div'); actions.className='accordion-actions';
    const del=document.createElement('button'); del.className='button button-danger'; del.textContent='Delete record'; del.addEventListener('click',deleteSelected);
    const copy=document.createElement('button'); copy.className='button button-quiet'; copy.textContent='Copy ULID'; copy.addEventListener('click',copySelectedULID);
    actions.append(del,copy); panel.append(actions); td.append(panel); row.append(td); return row;
  }
  function setLiveStatus(label, connected) {
    for (const id of ['live-status', 'stats-live-status']) { const el = $(id); if (!el) continue; el.textContent = label; el.classList.toggle('connected', !!connected); el.classList.toggle('disconnected', !connected && label !== 'OFF'); }
  }
  function disconnectLive() {
    if (state.reconnectTimer) { clearTimeout(state.reconnectTimer); state.reconnectTimer = null; }
    const ws = state.socket;
    state.socket = null;
    state.socketFilter = null;
    state.reconnectAttempts = 0;
    if (ws) { try { ws.close(1000, 'Live updates disabled'); } catch {} }
    setLiveStatus('OFF', false);
  }
  function scheduleLiveReconnect() {
    if (!state.liveEnabled || state.reconnectTimer) return;
    state.reconnectAttempts += 1;
    const delay = Math.min(30000, 1000 * (2 ** Math.min(state.reconnectAttempts - 1, 5)));
    setLiveStatus('RECONNECTING', false);
    state.reconnectTimer = setTimeout(() => {
      state.reconnectTimer = null;
      connectLive();
    }, delay);
  }
  function connectLive(force = false) {
    if (!state.liveEnabled) return;
    const liveFilter = state.view === 'records' ? state.ulidSearch : '';
    const current = state.socket;
    if (!force && current && state.socketFilter === liveFilter && (current.readyState === WebSocket.CONNECTING || current.readyState === WebSocket.OPEN)) return;
    if (state.reconnectTimer) { clearTimeout(state.reconnectTimer); state.reconnectTimer = null; }
    if (current) {
      state.socket = null;
      try { current.close(1000, 'Subscription changed'); } catch {}
    }
    const scheme = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const url = `${scheme}//${location.host}/api/ws?ulid=${encodeURIComponent(liveFilter)}`;
    setLiveStatus('CONNECTING', false);
    let ws;
    try { ws = new WebSocket(url); }
    catch { scheduleLiveReconnect(); return; }
    state.socket = ws;
    state.socketFilter = liveFilter;
    ws.addEventListener('open', () => {
      if (state.socket !== ws) return;
      state.reconnectAttempts = 0;
      setLiveStatus('LIVE', true);
      // Reconcile any events missed while the browser/network was suspended.
      if (state.liveConnectedOnce) {
        if (state.view === 'records') loadRecords();
        else if (state.view === 'stats') loadStats();
      }
      state.liveConnectedOnce = true;
    });
    ws.addEventListener('message', event => {
      if (state.socket !== ws) return;
      let message; try { message = JSON.parse(event.data); } catch { return; }
      if (message.type !== 'request.created' || !message.request) return;
      const record = message.request;
      if (state.view === 'stats') { loadStats(); return; }
      if (state.view !== 'records') return;
      if (state.ulidSearch && !String(record.ulid || '').includes(state.ulidSearch)) return;
      state.total += 1;
      $('stat-total').textContent = Number(state.total).toLocaleString();
      if (state.offset === 0) {
        state.records = [record, ...state.records.filter(item => item.ulid !== record.ulid)].slice(0, state.limit);
        renderRecords();
        $('stat-showing').textContent = state.records.length;
        $('stat-page').textContent = `${state.total ? 1 : 0} / ${Math.max(1, Math.ceil(state.total / state.limit))}`;
      } else {
        $('records-summary').textContent = `${state.records.length} shown · ${state.total.toLocaleString()} total · new matching request available on page 1`;
      }
      toast(`New matching request: ${String(record.ulid).slice(0, 10)}…`);
    });
    ws.addEventListener('close', () => {
      if (state.socket !== ws) return;
      state.socket = null;
      state.socketFilter = null;
      scheduleLiveReconnect();
    });
    ws.addEventListener('error', () => { try { ws.close(); } catch {} });
  }
  function setLiveEnabled(enabled) {
    state.liveEnabled = enabled;
    $('live-update').checked = enabled; $('stats-live-update').checked = enabled;
    if (enabled) connectLive(); else disconnectLive();
  }
  async function openDetail(ulid) {
    if (state.expandedULID===ulid) { closeDetail(); return; }
    try { const {data}=await api(`/api/requests/${encodeURIComponent(ulid)}`); state.selected=data; state.expandedULID=ulid; state.detailTab='json'; renderRecords(); }
    catch(e) { toast(e.message); }
  }
  function closeDetail() { state.selected=null; state.expandedULID=''; renderRecords(); }
  async function copySelectedULID() { if (!state.selected) return; try { await navigator.clipboard.writeText(state.selected.ulid); toast('ULID copied'); } catch { toast('Clipboard access unavailable'); } }
  async function deleteSelected() { if (!state.selected || !confirm(`Delete request ${state.selected.ulid}? This cannot be undone.`)) return; try { await api(`/api/requests/${encodeURIComponent(state.selected.ulid)}`,{method:'DELETE'}); closeDetail(); toast('Request deleted'); await loadRecords(); } catch(e) { toast(e.message); } }
  function setResponseTab(tab) { state.responseTab=tab; document.querySelectorAll('.response-tab').forEach(b=>b.classList.toggle('active',b.dataset.responseTab===tab)); renderResponse(); }
  function renderResponse() { if (!state.response) return; $('response-output').textContent=state.responseTab==='body'?state.response.body:state.response.headers; }
  function setResponse(status, summary, body, headers, success) { state.response={body,headers}; $('response-status').textContent=status; $('response-status').className=`response-status ${success?'success':'error'}`; $('response-summary').textContent=summary; renderResponse(); }
  async function sendRequest() {
    const method=$('http-method').value, path=$('request-url').value.trim();
    if (!path.startsWith('/api/') || path.startsWith('//') || path.includes('://')) { toast('Use a relative /api/ path only.'); return; }
    let headers; try { headers=JSON.parse($('request-headers').value || '{}'); if (!headers || Array.isArray(headers) || typeof headers!=='object') throw new Error('Headers must be a JSON object'); for (const [k,v] of Object.entries(headers)) if (typeof v!=='string' && !Array.isArray(v)) throw new Error(`Header ${k} must be a string or string array`); } catch(e) { toast(`Invalid headers: ${e.message}`); return; }
    const opts={method,headers:{}}; Object.entries(headers).forEach(([k,v])=>{opts.headers[k]=Array.isArray(v)?v.join(', '):v;});
    if (method==='POST') { let body; try { body=JSON.parse($('request-body').value); } catch(e) { toast(`Invalid JSON body: ${e.message}`); return; } opts.body=JSON.stringify(body); if (!Object.keys(headers).some(k=>k.toLowerCase()==='content-type')) opts.headers['Content-Type']='application/json'; }
    $('send-request').disabled=true; $('send-request').textContent='Sending…';
    try { const result=await api(path,opts); const status=result.response.status; setResponse(`${status} ${result.response.statusText}`,`${method} ${path} · completed successfully`,result.text?pretty(result.data):'(empty response)',pretty(Object.fromEntries(result.response.headers.entries())),true); if(method==='POST' && path==='/api/requests') { state.offset=0; await loadRecords(); } }
    catch(e) { const status=e.status?`${e.status} ERROR`:'NETWORK ERROR'; setResponse(status,`${method} ${path} · ${e.message}`,e.data?pretty(e.data):e.message,'',false); }
    finally { $('send-request').disabled=false; $('send-request').innerHTML='Send request <span>→</span>'; }
  }
  function formatBody() { try { $('request-body').value=pretty(JSON.parse($('request-body').value)); toast('JSON formatted'); } catch(e) { toast(`Invalid JSON: ${e.message}`); } }
  document.querySelectorAll('.nav-item').forEach(b=>b.addEventListener('click',()=>switchView(b.dataset.view)));
  $('stats-endpoint-filter').addEventListener('input', renderStats); $('stats-name-filter').addEventListener('input', renderStats); $('stats-period-filter').addEventListener('input', renderStats); $('clear-stats-filters').addEventListener('click', () => { $('stats-endpoint-filter').value = ''; $('stats-name-filter').value = ''; $('stats-period-filter').value = ''; renderStats(); });
  $('top-new-request').addEventListener('click',()=>switchView('sandbox')); $('refresh-records').addEventListener('click',loadRecords); $('refresh-stats').addEventListener('click',loadStats); $('live-update').addEventListener('change', e => setLiveEnabled(e.target.checked)); $('stats-live-update').addEventListener('change', e => setLiveEnabled(e.target.checked));
  const runULIDSearch = () => { state.ulidSearch = $('ulid-search').value.trim(); state.offset = 0; loadRecords(); if (state.liveEnabled) connectLive(true); };
  $('ulid-search').addEventListener('keydown', e => { if (e.key === 'Enter') runULIDSearch(); });
  $('ulid-search').addEventListener('input', e => { if (e.target.value.length > 255) e.target.value = e.target.value.slice(0, 255); });
  $('ulid-search').addEventListener('change', runULIDSearch);
  $('clear-ulid-search').addEventListener('click', () => { $('ulid-search').value = ''; state.ulidSearch = ''; state.offset = 0; loadRecords(); if (state.liveEnabled) connectLive(true); });
  $('page-size').addEventListener('change',e=>{state.limit=Number(e.target.value);state.offset=0;loadRecords();}); $('prev-page').addEventListener('click',()=>{state.offset=Math.max(0,state.offset-state.limit);loadRecords();}); $('next-page').addEventListener('click',()=>{state.offset+=state.limit;loadRecords();});
  $('http-method').addEventListener('change',e=>{$('body-section').classList.toggle('hidden',e.target.value!=='POST');}); $('send-request').addEventListener('click',sendRequest); $('format-body').addEventListener('click',formatBody); $('reset-headers').addEventListener('click',()=>$('request-headers').value='{}');
  document.querySelectorAll('.response-tab').forEach(b=>b.addEventListener('click',()=>setResponseTab(b.dataset.responseTab)));
  $('records-body').addEventListener('click',e=>{const tab=e.target.closest('.detail-tab'); if(tab){state.detailTab=tab.dataset.detailTab;renderRecords();}});
  document.addEventListener('keydown',e=>{if(e.key==='Escape'&&state.expandedULID)closeDetail();if((e.ctrlKey||e.metaKey)&&e.key==='Enter'&&state.view==='sandbox')sendRequest();});
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState !== 'visible' || !state.liveEnabled) return;
    if (!state.socket || state.socket.readyState !== WebSocket.OPEN) connectLive(true);
    if (state.view === 'records') loadRecords(); else if (state.view === 'stats') loadStats();
  });
  window.addEventListener('online', () => { if (state.liveEnabled) connectLive(true); });
  checkHealth(); loadRecords(); setInterval(checkHealth,30000); setInterval(updateRelativeTimes,30000);
})();
