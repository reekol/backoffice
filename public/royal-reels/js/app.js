// Extracted from the original index.html; behavior preserved.

(async () => {
    await (window.i18nReady || Promise.resolve());
    function updateSelectedGameTabTitle() {
        const activeTab = document.querySelector('.mobile-menu-navigation .filter.active');
        const heading = document.getElementById('selectedGameTabTitle');
        if (!heading) return;
        const icon = activeTab?.querySelector('.catalog-tab-icon') || document.querySelector('#allGamesFilter .catalog-tab-icon');
        const count = activeTab?.querySelector('.filter-count')?.textContent.trim() || '';
        heading.replaceChildren();
        if (icon) {
            const titleIcon = icon.cloneNode(true);
            titleIcon.classList.add('selected-game-tab-icon');
            titleIcon.setAttribute('aria-hidden', 'true');
            heading.appendChild(titleIcon);
        }
        if (count) {
            const badge = document.createElement('span');
            badge.className = 'selected-game-tab-count';
            badge.textContent = count;
            heading.appendChild(badge);
        }
    }
    document.addEventListener('royalreels:languagechange', () => {
        updateSelectedGameTabTitle();
        const tr = (key, fallback) => window.t ? window.t(key, fallback) : fallback;
        document.querySelectorAll('.game .play').forEach(button => { button.textContent = tr('play_demo', 'PLAY DEMO ↗'); });
        document.querySelectorAll('.game .heart').forEach(button => { button.setAttribute('aria-label', tr(button.getAttribute('aria-pressed') === 'true' ? 'remove_from_favorites' : 'add_to_favorites', button.getAttribute('aria-pressed') === 'true' ? 'Remove from favorites' : 'Add to favorites')); });
        document.querySelectorAll('.game .compare-pin').forEach(button => { button.title = tr(button.getAttribute('aria-pressed') === 'true' ? 'remove_from_comparison' : 'add_to_comparison', button.getAttribute('aria-pressed') === 'true' ? 'Remove from comparison' : 'Add to comparison'); });
    });
    const mobileToolsButton = document.getElementById('mobileToolsMenuButton');
    const mobileToolsMenu = document.getElementById('mobileGameMenuTools');
    mobileToolsButton?.addEventListener('click', () => {
        const open = mobileToolsButton.getAttribute('aria-expanded') !== 'true';
        mobileToolsButton.setAttribute('aria-expanded', String(open));
        mobileToolsButton.setAttribute('aria-label', open ? 'Close settings menu' : 'Open settings menu');
        document.getElementById('filters')?.classList.toggle('mobile-tools-open', open);
    });
    document.addEventListener('pointerdown', event => {
        if (!event.target.closest('#filters')) {
            mobileToolsButton?.setAttribute('aria-expanded', 'false');
            document.getElementById('filters')?.classList.remove('mobile-tools-open');
        }
    });
    mobileToolsMenu?.addEventListener('click', event => {
        if (event.target.closest('button:not(.language-picker-trigger):not(.theme-picker-trigger):not(.language-picker-option):not(.theme-picker-option)')) {
            mobileToolsButton?.setAttribute('aria-expanded', 'false');
            document.getElementById('filters')?.classList.remove('mobile-tools-open');
        }
    });
    // Load game JSON pages on demand; each page contains up to nine games.
    let gameData = [], winTypes;
    let catalogServerTotalPages = 1;
    let catalogServerTotal = 0;
    let catalogServerQuery = "";
    let catalogServerFilter = "all";
    const gameGrid = document.getElementById('gameGrid');
    // Initialize shared window state before binding any game or custom-link handlers.
    const gameWorkspace = document.getElementById('gameWorkspace');
    let windowCounter = 0, zCounter = 10;
    const openWindows = new Map();
    let autoArrangeEnabled = false;
    let gamePageFiles = ['/royal-reels/games_page_(1).json', '/royal-reels/games_page_(2).json', '/royal-reels/games_page_(3).json', '/royal-reels/games_page_(4).json', '/royal-reels/games_page_(5).json', '/royal-reels/games_page_(6).json'];
    try {
        const catalogIndexResponse = await fetch('/royal-reels/games_index.json', { cache: 'no-store' });
        if (catalogIndexResponse.ok) {
            const catalogIndex = await catalogIndexResponse.json();
            if (Array.isArray(catalogIndex.pages) && catalogIndex.pages.every(file => typeof file === 'string' && /^games_page_\(\d+\)\.json$/.test(file))) gamePageFiles = catalogIndex.pages.map(file => './' + file);
        }
    } catch (error) { console.warn('Using built-in game page list:', error); }
    const randomConfigFiles = Array.from({ length: 20 }, (_, i) => `/royal-reels/random_(${i + 1}).json`);
    async function loadRandomConfig(index) {
        const file = randomConfigFiles[index];
        const response = await fetch(file, { cache: 'no-store' });
        if (!response.ok)
            throw new Error(`${file} request failed (${response.status})`);
        const config = await response.json();
        if (!Array.isArray(config) || config.length > 9)
            throw new Error(`${file} must contain no more than nine game objects`);
        const ids = new Set();
        for (const game of config) {
            if (!game || typeof game.id !== 'string' || !/^[-A-Za-z0-9]{8}$/.test(game.id) || typeof game.name !== 'string' || !Array.isArray(game.tags) || !game.colors || typeof game.colors !== 'object' || typeof game.markerColor !== 'string' || typeof game.markerColorName !== 'string' || ids.has(game.id))
                throw new Error(`${file} contains an invalid or duplicate game entry`);
            ids.add(game.id);
        }
        return config;
    }
    // Favorites are stored by game name so they survive reloads and catalog page changes.
    const FAVORITES_STORAGE_KEY = 'royalReelsFavorites';
    const favoriteGames = new Set();
    try {
        const storedFavorites = JSON.parse(localStorage.getItem(FAVORITES_STORAGE_KEY) || '[]');
        if (Array.isArray(storedFavorites))
            storedFavorites.filter(name => typeof name === 'string').forEach(name => favoriteGames.add(name));
    } catch (error) {
        console.warn('Unable to restore favorite games:', error);
    }
    function persistFavoriteGames() {
        try {
            localStorage.setItem(FAVORITES_STORAGE_KEY, JSON.stringify([...favoriteGames]));
        } catch (error) {
            console.warn('Unable to save favorite games:', error);
            toast('Favorites could not be saved in this browser');
        }
    }
    const CATALOG_PAGE_SIZE = 16;
    const CATALOG_UNPAGED_SIZE = 500;
    async function loadGamePage(index, pageSize = CATALOG_PAGE_SIZE, requestGuard = null) {
        if (index < 0)
            throw new Error('Invalid catalog page');

        const params = new URLSearchParams({
            page: String(index + 1),
            page_size: String(pageSize),
            q: catalogServerQuery,
            filter: catalogServerFilter,
            favorite_names: JSON.stringify([...favoriteGames])
        });
        const response = await fetch('https://casino.dev.seqr.link/api/catalog?' + params.toString(), {
            cache: 'no-store',
            credentials: 'same-origin'
        });
        if (!response.ok)
            throw new Error(`Catalog request failed (${response.status})`);
        const result = await response.json();
        if (!result || !Array.isArray(result.games) || !Number.isInteger(result.total_pages) ||
            !Number.isInteger(result.total) || !Number.isInteger(result.page_size))
            throw new Error('Catalog API returned an invalid response');

        // Ignore stale responses completely; they must not overwrite the page
        // count belonging to a newer search, tab, or paging-mode request.
        if (requestGuard !== null && requestGuard !== catalogRequestSequence)
            return null;
        catalogServerTotalPages = result.total_pages;
        catalogServerTotal = result.total;
        return result.games.map(game => ({
            ...game,
            launch_url: game.launch_url ? new URL(game.launch_url, 'https://casino.dev.seqr.link').href : '',
            default_thumbnail_url: '/royal-reels/thumbnails/default.svg'
        }));
    }
    try {
        const [firstPage, winResponse] = await Promise.all([gamePageFiles.length ? loadGamePage(0) : Promise.resolve([]), fetch('/royal-reels/win_types.json', { cache: 'no-store' })]);
        if (!winResponse.ok)
            throw new Error(`win_types.json request failed (${winResponse.status})`);
        winTypes = await winResponse.json();
        if (!winTypes || !Array.isArray(winTypes.lineTypes) || !Array.isArray(winTypes.colorPrizes) || !winTypes.rules)
            throw new Error('win_types.json has an invalid structure');
        if (!winTypes.colorPrizes.length || !winTypes.lineTypes.length)
            throw new Error('win_types.json must define at least one color prize and line type');
        gameData = firstPage;
        const seenNames = new Set();
        for (const [index, game] of gameData.entries()) {
            if (!game || typeof game.name !== 'string' || !game.name.trim() || !Array.isArray(game.tags) || !game.colors || typeof game.colors !== 'object')
                throw new Error(`Invalid game entry at index ${index}`);
            if (seenNames.has(game.name))
                throw new Error(`Duplicate game name: ${game.name}`);
            seenNames.add(game.name);
        }
    }
    catch (error) {
        console.error('Unable to load Royal Reels game catalog pages:', error);
        gameGrid.innerHTML = '<div class="catalog-load-error" role="alert" style="grid-column:1/-1;padding:24px;border:1px solid #ff527766;border-radius:14px;background:#24121d;color:#ffd9e2"><strong>Unable to load game JSON pages</strong><p style="margin:8px 0 0;line-height:1.6">Run this folder through a local web server and make sure the game page JSON files, <code>random_(N).json</code> files, <code>win_types.json</code> are beside <code>index.html</code>.</p></div>';
        return;
    }
    const escapeHtml = value => String(value ?? '').replace(/[&<>"']/g, ch => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]));
    const linePrizeGrid = document.getElementById('linePrizeGrid');
    linePrizeGrid.innerHTML = winTypes.colorPrizes.map(item => `<article class="line-prize-card"><span class="line-prize-symbol" style="--prize-color:${escapeHtml(item.color)}" aria-hidden="true">${escapeHtml(item.symbol || '●')}</span><div><strong>${escapeHtml(item.name)}</strong><small>${escapeHtml(item.description || `Three matching ${item.name} markers`)}</small></div><b>GC ${Number(item.prize).toLocaleString()}</b></article>`).join('');
    const maxColorPrize = winTypes.colorPrizes.reduce((max, item) => Math.max(max, Number(item.prize) || 0), 0);
    document.getElementById('maxColorPrize').textContent = `Maximum color prize: GC ${maxColorPrize.toLocaleString()}`;
    const colorPrizeByName = new Map(winTypes.colorPrizes.map(item => [String(item.name).toLowerCase(), Number(item.prize) || 0]));
    const lineTypeById = new Map(winTypes.lineTypes.map(item => [item.id, item]));
    function formatRTP(value) {
        const raw = String(value ?? '').trim();
        const numeric = Number.parseFloat(raw.replace(/%$/, '').trim());
        if (!Number.isFinite(numeric)) return raw;
        return (Math.floor(numeric * 100) / 100).toFixed(2);
    }
    function gameCardHTML(g) { const tr = (key, fallback) => window.t ? window.t(key, fallback) : fallback; const maintenance = g.tags.some(tag => String(tag).toLowerCase() === "maintenance"); return `<article class="game${maintenance ? " game-maintenance" : ""}" data-game-id="${escapeHtml(g.id || '')}" data-launch-url="${escapeHtml(g.launch_url || '')}" data-integration-url="${escapeHtml(g.catalog_href || '')}" data-configuration-url="${escapeHtml(g.configuration_ui_url || '')}" data-broadcast-receiver-url="${escapeHtml(g.broadcast_receiver_url || '')}" data-game-name="${escapeHtml(g.name)}" data-tags="${g.tags.map(escapeHtml).join(' ')}" data-marker-color="${escapeHtml(g.markerColor)}" data-marker-name="${escapeHtml(g.markerColorName)}" style="--marker-color:${escapeHtml(g.markerColor)};${Object.entries(g.colors).map(([k, v]) => `${k}:${escapeHtml(v)}`).join(';')}"><span class="game-color-rail" aria-hidden="true" title="${escapeHtml(g.markerColorName)}"></span><div class="game-art">${maintenance ? '<span class="game-badge game-maintenance-badge">Maintenance</span>' : (g.badge ? `<span class="game-badge">${escapeHtml(g.badge)}</span>` : '')}<img class="game-symbol" src="${escapeHtml(g.thumbnail_url || g.default_thumbnail_url || '/royal-reels/thumbnails/default.svg')}" alt="${escapeHtml(g.name)} ${escapeHtml(tr('game_thumbnail', 'game thumbnail'))}" loading="lazy" onerror="this.onerror=null;this.src='/royal-reels/thumbnails/default.svg'"></div><div class="game-actions-rail"><button class="heart" type="button" aria-label="${escapeHtml(tr('add_to_favorites', 'Add to favorites'))}" aria-pressed="false">♡</button><button class="compare-pin" type="button" aria-label="Add to comparison" title="${escapeHtml(tr('add_to_comparison', 'Add to comparison'))}" aria-pressed="false">📌</button><button class="open-game-new-window" type="button" aria-label="Open game in a new window" title="Open game in a new window" ${g.launch_url ? "" : "disabled"}>↗</button></div><div class="game-info"><div class="game-title">${escapeHtml(g.name)}</div><div class="game-meta"><span>${escapeHtml(g.descr)}</span></div>${(g.rtp || g.mac_round_multiplier || (g.config_number_of_reels && g.config_height)) ? `<div class="game-config-meta">${g.rtp ? `<span class="rtp-metric"><b>RTP</b> <strong class="rtp-value">${escapeHtml(formatRTP(g.rtp))}</strong></span>` : ""}${g.config_number_of_reels && g.config_height ? `<span class="grid-size-metric">${escapeHtml(g.config_number_of_reels)} × ${escapeHtml(g.config_height)}</span>` : ""}${g.mac_round_multiplier ? `<span><b>Max round</b> ${escapeHtml(g.mac_round_multiplier)}${/[×x]$/i.test(String(g.mac_round_multiplier)) ? "" : "×"}</span>` : ""}</div>` : ""}</div></article>`; }
    gameData.forEach((game, index) => { game.__pageIndex = 0; game.__pageOrder = index; });
    gameGrid.innerHTML = gameData.map(gameCardHTML).join('');
    [...gameGrid.querySelectorAll('.game')].forEach(card => { card.dataset.catalogLoaded = 'true'; card.dataset.pageIndex = '0'; card.dataset.pageOrder = String(gameData.findIndex(game => game.id === card.dataset.gameId)); });

    // Fill an incomplete final grid row with non-interactive Coming Soon cards.
    let syncingComingSoonCards = false;
    let comingSoonSyncQueued = false;
    const syncComingSoonCards = () => {
        comingSoonSyncQueued = false;
        if (syncingComingSoonCards || gameGrid.classList.contains('page-spinning')) return;
        syncingComingSoonCards = true;
        try {
            const visibleGames = [...gameGrid.querySelectorAll('.game:not(.coming-soon-card)')]
                .filter(card => {
                    const style = getComputedStyle(card);
                    return style.display !== 'none' && style.visibility !== 'hidden' && card.getClientRects().length > 0;
                });

            // Determine the actual rendered column count from the first visible row.
            // This also handles responsive layouts and any user-selected grid mode.
            let requiredPlaceholders = 0;
            if (visibleGames.length) {
                const firstRowTop = Math.min(...visibleGames.map(card => card.getBoundingClientRect().top));
                const rowTolerance = 3;
                const firstRowCount = visibleGames.filter(card =>
                    Math.abs(card.getBoundingClientRect().top - firstRowTop) <= rowTolerance
                ).length;
                const columns = Math.max(1, firstRowCount);
                const remainder = visibleGames.length % columns;
                requiredPlaceholders = remainder ? columns - remainder : 0;
            }

            const existing = [...gameGrid.querySelectorAll(':scope > .coming-soon-card')];
            if (existing.length !== requiredPlaceholders) {
                existing.forEach(card => card.remove());
                for (let i = 0; i < requiredPlaceholders; i++) {
                    const placeholder = document.createElement('article');
                    placeholder.className = 'game coming-soon-card';
                    placeholder.setAttribute('aria-label', 'Coming soon');
                    placeholder.style.setProperty('--marker-color', 'var(--theme-accent,#00e5a0)');
                    placeholder.innerHTML = '<span class="game-color-rail" aria-hidden="true"></span><div class="game-art coming-soon-art"><span class="coming-soon-mark" aria-hidden="true">✦</span></div><div class="game-actions-rail coming-soon-actions" aria-hidden="true"><button class="heart" type="button" disabled>♡</button><button class="compare-pin" type="button" disabled>📌</button></div><div class="game-info coming-soon-info"><div class="game-title">Coming Soon</div><div class="game-meta"><span>New game in development</span></div></div>';
                    gameGrid.appendChild(placeholder);
                }
            }
        } finally {
            syncingComingSoonCards = false;
        }
    };
    const queueComingSoonSync = () => {
        if (comingSoonSyncQueued) return;
        comingSoonSyncQueued = true;
        queueMicrotask(syncComingSoonCards);
    };
    const comingSoonObserver = new MutationObserver(queueComingSoonSync);
    comingSoonObserver.observe(gameGrid, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ['style', 'hidden']
    });
    window.addEventListener('resize', queueComingSoonSync, { passive: true });
    gameGrid.addEventListener('input', queueComingSoonSync);
    gameGrid.addEventListener('change', queueComingSoonSync);
    document.getElementById('catalogSearchInput')?.addEventListener('input', queueComingSoonSync);
    document.querySelectorAll('#filters .filter').forEach(button =>
        button.addEventListener('click', queueComingSoonSync)
    );
    queueComingSoonSync();
    const toastEl = document.getElementById('toast'), toastMessage = document.getElementById('toastMessage');
    let toastTimer = null, winToastActive = false;
    const winMessageInline = document.getElementById('winMessageInline'), winMessageInlineText = document.getElementById('winMessageInlineText'), winMessageInlinePrize = document.getElementById('winMessageInlinePrize');
    function hideWinToast() {
        if (!winToastActive)
            return;
        winToastActive = false;
        clearTimeout(toastTimer);
        toastTimer = null;
        winMessageInline.hidden = true;
        winMessageInlinePrize.textContent = '';
    }
    document.getElementById('winMessageInlineClose').addEventListener('click', hideWinToast);
    document.getElementById('toastClose').addEventListener('click', () => { clearTimeout(toastTimer); toastTimer = null; toastEl.classList.remove('win-toast', 'show'); });
    function toast(message) {
        if (winToastActive)
            return;
        toastMessage.textContent = message;
        toastEl.classList.remove('win-toast');
        toastEl.classList.add('show');
        clearTimeout(toastTimer);
        toastTimer = setTimeout(() => toastEl.classList.remove('show'), 2600);
    }
    function showWinToast(message, prize, color) { clearTimeout(toastTimer); toastTimer = null; winToastActive = true; winMessageInlineText.textContent = message; winMessageInlinePrize.textContent = `GC ${prize}`; winMessageInline.style.setProperty('--win-glow-color', color || '#ffc45e'); winMessageInline.hidden = false; }
    // A detected win temporarily locks the Random/Spin button and displays a visible 3-2-1 countdown.
    const randomSpinButton = document.getElementById('randomGames');
    // Keep the prize table in normal document flow. Toggling its hidden state
    // from an observer of the bottom-of-page Spin button changes scroll height
    // and can cause scroll anchoring / intersection feedback at the page end.
    const randomSpinButtonMarkup = randomSpinButton.innerHTML;
    let winCooldownInterval = null, winCooldownTimeout = null;
    function startWinCooldown() {
        if (winCooldownInterval || randomSpinButton.disabled)
            return;
        let remaining = 3;
        randomSpinButton.disabled = true;
        randomSpinButton.classList.add('win-countdown-active');
        randomSpinButton.setAttribute('aria-label', 'Spin available in 3 seconds');
        randomSpinButton.title = 'Spin available in 3 seconds';
        randomSpinButton.innerHTML = '<span class="win-countdown-number" aria-live="assertive">3</span>';
        winCooldownInterval = setInterval(() => {
            remaining--;
            if (remaining > 0) {
                const number = randomSpinButton.querySelector('.win-countdown-number');
                if (number)
                    number.textContent = String(remaining);
                randomSpinButton.setAttribute('aria-label', `Spin available in ${remaining} seconds`);
                randomSpinButton.title = `Spin available in ${remaining} seconds`;
            }
            else {
                clearInterval(winCooldownInterval);
                winCooldownInterval = null;
                randomSpinButton.disabled = false;
                randomSpinButton.classList.remove('win-countdown-active');
                randomSpinButton.innerHTML = randomSpinButtonMarkup;
                randomSpinButton.setAttribute('aria-label', 'Spin for sixteen random games');
                randomSpinButton.title = 'Spin for nine random games';
                // Restart the pop animation after restoring the button markup.
                randomSpinButton.classList.remove('spin-ready-pop');
                void randomSpinButton.offsetWidth;
                randomSpinButton.classList.add('spin-ready-pop');
                randomSpinButton.addEventListener('animationend', function onSpinPopEnd(event) {
                    if (event.animationName === 'spinReadyPop') {
                        randomSpinButton.classList.remove('spin-ready-pop');
                        randomSpinButton.removeEventListener('animationend', onSpinPopEnd);
                    }
                });
            }
        }, 1000);
    }
    let colorMatchTimer = null, lastColorMatchSignature = '';
    function scheduleColorMatchCheck() {
        clearTimeout(colorMatchTimer);
        colorMatchTimer = setTimeout(() => {
            if (gameGrid.classList.contains('page-spinning')) {
                scheduleColorMatchCheck();
                return;
            }
            // Winning presentation is exclusive to the Random selection, never numbered pages or filtered lists.
            if (!randomMode) {
                gameGrid.querySelectorAll('.game.color-match').forEach(card => card.classList.remove('color-match'));
                lastColorMatchSignature = '';
                hideWinToast();
                return;
            }
            const visible = [...gameGrid.querySelectorAll('.game')].filter(card => card.style.display !== 'none' && card.getClientRects().length);
            gameGrid.querySelectorAll('.game.color-match').forEach(card => card.classList.remove('color-match'));
            if (!visible.length) {
                lastColorMatchSignature = '';
                return;
            }
            // Build geometric rows and columns from the cards' rendered positions.
            const rows = [], columns = [];
            visible.forEach(card => {
                const rect = card.getBoundingClientRect();
                let row = rows.find(item => Math.abs(item.pos - rect.top) <= Math.max(8, rect.height * .08));
                if (!row) {
                    row = { pos: rect.top, cards: [] };
                    rows.push(row);
                }
                row.cards.push(card);
                let col = columns.find(item => Math.abs(item.pos - rect.left) <= Math.max(8, rect.width * .08));
                if (!col) {
                    col = { pos: rect.left, cards: [] };
                    columns.push(col);
                }
                col.cards.push(card);
            });
            rows.sort((a, b) => a.pos - b.pos);
            columns.sort((a, b) => a.pos - b.pos);
            rows.forEach(row => row.cards.sort((a, b) => a.getBoundingClientRect().left - b.getBoundingClientRect().left));
            columns.forEach(col => col.cards.sort((a, b) => a.getBoundingClientRect().top - b.getBoundingClientRect().top));
            const sameColor = run => run.length === 3 && run.every(Boolean) && run.every(card => card.dataset.markerColor && card.dataset.markerColor === run[0].dataset.markerColor);
            let match = null, lineType = '', prize = 0;
            // Line type precedence and match length are configured in win_types.json.
            const matchLength = Math.max(2, Number(winTypes.rules.matchLength) || 3);
            for (const rule of [...winTypes.lineTypes].sort((a, b) => (Number(a.priority) || 999) - (Number(b.priority) || 999))) {
                if (rule.id === 'diagonal' && rows.length === 3 && columns.length === 3 && matchLength === 3) {
                    const matrix = rows.map(row => columns.map(col => row.cards.find(card => Math.abs(card.getBoundingClientRect().left - col.pos) <= Math.max(8, card.getBoundingClientRect().width * .08)) || null));
                    const diagonals = [[matrix[0][0], matrix[1][1], matrix[2][2]], [matrix[0][2], matrix[1][1], matrix[2][0]]];
                    const found = diagonals.find(sameColor);
                    if (found) {
                        match = found;
                        lineType = rule.id;
                        break;
                    }
                }
                else if (rule.id === 'vertical') {
                    for (const col of columns) {
                        for (let i = 0; i <= col.cards.length - matchLength; i++) {
                            const run = col.cards.slice(i, i + matchLength);
                            if (run.length === 3 && sameColor(run)) {
                                match = run;
                                lineType = rule.id;
                                break;
                            }
                        }
                        if (match)
                            break;
                    }
                    if (match)
                        break;
                }
                else if (rule.id === 'horizontal') {
                    for (const row of rows) {
                        for (let i = 0; i <= row.cards.length - matchLength; i++) {
                            const run = row.cards.slice(i, i + matchLength);
                            if (run.length === 3 && sameColor(run)) {
                                match = run;
                                lineType = rule.id;
                                break;
                            }
                        }
                        if (match)
                            break;
                    }
                    if (match)
                        break;
                }
            }
            if (!match) {
                lastColorMatchSignature = '';
                return;
            }
            const prizeEntry = winTypes.colorPrizes.find(item => String(item.name).toLowerCase() === String(match[0].dataset.markerName || '').toLowerCase());
            prize = prizeEntry ? Number(prizeEntry.prize) || 0 : (winTypes.rules.defaultPrize || 0);
            const signature = lineType + ':' + match.map(card => card.dataset.markerColor + ':' + card.querySelector('.game-title').textContent).join('|');
            match.forEach(card => card.classList.add('color-match'));
            if (signature !== lastColorMatchSignature) {
                const colorName = match[0].dataset.markerName || 'matching';
                const lineLabel = (lineTypeById.get(lineType)?.label) || lineType.charAt(0).toUpperCase() + lineType.slice(1);
                showWinToast(`Congratulations! ${lineLabel} line of three ${colorName} markers!`, prize, prizeEntry?.color || match[0].dataset.markerColor || '#ffc45e');
                startWinCooldown();
                lastColorMatchSignature = signature;
            }
        }, gameGrid.classList.contains('page-spinning') ? 1100 : 180);
    }
    window.addEventListener('resize', scheduleColorMatchCheck);
    let activeFilter = 'all';
    let cards = [...document.querySelectorAll('#gameGrid .game:not(.coming-soon-card)')];
    async function ensureGamePageLoaded(pageNumber, requestGuard = null, pageSize = CATALOG_PAGE_SIZE) {
        const index = pageNumber - 1;
        if (index < 0) return;

        const page = await loadGamePage(index, pageSize, requestGuard);
        if (page === null || (requestGuard !== null && requestGuard !== catalogRequestSequence)) return;

        // A catalog response is a replacement, never an append. Remove cards
        // from the grid itself so stale card arrays or animation wrappers
        // cannot leave previous pages behind.
        if (pageSpinTimer) {
            clearTimeout(pageSpinTimer);
            pageSpinTimer = null;
        }
        gameGrid.classList.remove('page-spinning', 'random-result-grid');
        gameGrid.style.removeProperty('--random-grid-columns');
        gameGrid.querySelectorAll('.game-column').forEach(column => column.remove());
        // Placeholders are presentation-only. Remove them before loading a new
        // page so they can never be mistaken for catalog records or bound as games.
        gameGrid.querySelectorAll('.coming-soon-card').forEach(card => card.remove());
        gameGrid.querySelectorAll('.game[data-catalog-loaded="true"]').forEach(card => card.remove());

        gameData = page.map((game, order) => ({ ...game, __pageIndex: index, __pageOrder: order }));
        gameGrid.insertAdjacentHTML('beforeend', page.map(gameCardHTML).join(''));
        const loadedCards = [...gameGrid.querySelectorAll('.game:not(.coming-soon-card):not([data-catalog-loaded="true"])')];
        loadedCards.forEach((card, order) => {
            card.dataset.catalogLoaded = 'true';
            card.dataset.pageIndex = String(index);
            card.dataset.pageOrder = String(order);
            bindGameCard(card);
        });
        cards = [...document.querySelectorAll('#gameGrid .game:not(.coming-soon-card)')];
    }
    let catalogRefreshRunning = false;
    async function refreshLiveCatalog() {
        if (catalogRefreshRunning) return;
        catalogRefreshRunning = true;
        try {
            const targetPage = pagingEnabled ? currentPage : 1;
            const requestId = ++catalogRequestSequence;
            await ensureGamePageLoaded(targetPage, requestId, pagingEnabled ? CATALOG_PAGE_SIZE : CATALOG_UNPAGED_SIZE);
            if (requestId !== catalogRequestSequence) return;
            currentPage = Math.min(targetPage, catalogServerTotalPages);
            renderPagination();
            renderComparison();
            toast('Game catalog updated');
        } catch (error) {
            console.error('Live catalog refresh failed:', error);
        } finally {
            catalogRefreshRunning = false;
        }
    }
    function connectCatalogSocket() {
        const scheme = location.protocol === 'https:' ? 'wss:' : 'ws:';
        const socket = new WebSocket(`${scheme}//${location.host}/ws/catalog`);
        socket.addEventListener('message', event => {
            let update;
            try { update = JSON.parse(event.data); } catch { return; }
            if (update?.type === 'catalog.updated') void refreshLiveCatalog();
        });
        socket.addEventListener('close', () => window.setTimeout(connectCatalogSocket, 3000));
        socket.addEventListener('error', () => socket.close());
    }
    connectCatalogSocket();
    // Comparison pins are stored by game name so the selection survives page reloads.
    const COMPARISON_STORAGE_KEY = 'royalReelsComparison';
    const comparisonSelection = new Set();
    try {
        const storedComparison = JSON.parse(localStorage.getItem(COMPARISON_STORAGE_KEY) || '[]');
        if (Array.isArray(storedComparison))
            storedComparison.filter(name => typeof name === 'string').slice(0, 4).forEach(name => comparisonSelection.add(name));
    } catch (error) {
        console.warn('Unable to restore comparison selection:', error);
    }
    function persistComparisonSelection() {
        try {
            localStorage.setItem(COMPARISON_STORAGE_KEY, JSON.stringify([...comparisonSelection]));
        } catch (error) {
            console.warn('Unable to save comparison selection:', error);
            toast('Comparison selection could not be saved in this browser');
        }
    }
    let comparisonHiddenByUser = false;
    const comparisonPanel = document.getElementById('gameComparison');
    const showComparisonButton = document.getElementById('showComparison');
    const compareTable = document.getElementById('compareTable');
    const compareTableWrap = document.getElementById('compareTableWrap');
    const compareEmpty = document.getElementById('compareEmpty');
    // Keep comparison records independent of the currently visible catalog page.
    const comparisonGameCache = new Map(gameData.map(game => [game.name, game]));
    function comparisonGame(name) {
        return comparisonGameCache.get(name) || gameData.find(game => game.name === name);
    }
    async function restoreRememberedComparisonGames() {
        const missingNames = [...comparisonSelection].filter(name => !comparisonGameCache.has(name));
        if (!missingNames.length) return;

        try {
            // Fetch the complete catalog separately; loadGamePage() replaces the
            // visible grid, which must not happen while restoring comparison data.
            let page = 1;
            let totalPages = 1;
            do {
                const params = new URLSearchParams({
                    page: String(page),
                    page_size: '500',
                    q: '',
                    filter: 'all',
                    favorite_names: JSON.stringify([...favoriteGames])
                });
                const response = await fetch('https://casino.dev.seqr.link/api/catalog?' + params.toString(), {
                    cache: 'no-store',
                    credentials: 'same-origin'
                });
                if (!response.ok) throw new Error(`Comparison catalog request failed (${response.status})`);
                const result = await response.json();
                if (!result || !Array.isArray(result.games) || !Number.isInteger(result.total_pages))
                    throw new Error('Comparison catalog returned an invalid response');

                result.games.forEach(game => {
                    if (game && typeof game.name === 'string') comparisonGameCache.set(game.name, game);
                });
                totalPages = result.total_pages;
                page++;
            } while (page <= totalPages && missingNames.some(name => !comparisonGameCache.has(name)));

            renderComparison();
        } catch (error) {
            console.warn('Unable to restore remembered comparison games:', error);
        }
    }
    function renderComparison() {
        const selected = [...comparisonSelection].map(comparisonGame).filter(Boolean);
        if (!selected.length)
            comparisonHiddenByUser = false;
        comparisonPanel.hidden = selected.length === 0 || comparisonHiddenByUser;
        showComparisonButton.hidden = selected.length === 0 || !comparisonHiddenByUser;
        showComparisonButton.textContent = `📌 Show comparison (${selected.length})`;
        document.getElementById('compareCount').textContent = `${selected.length} of 4 selected`;
        const openComparedButton = document.getElementById('openComparedGames');
        const comparisonReady = selected.length >= 2;
        openComparedButton.classList.toggle('compare-ready', comparisonReady);
        openComparedButton.setAttribute('aria-label', comparisonReady
            ? `Open ${selected.length} selected games in Auto Arrange`
            : `Select at least 2 games to make comparison useful (${selected.length} selected)`);
        openComparedButton.title = comparisonReady
            ? `Open ${selected.length} selected games in Auto Arrange`
            : `Select more games to compare (${selected.length} selected)`;
        compareEmpty.hidden = selected.length > 0;
        compareTableWrap.hidden = selected.length === 0;
        document.querySelectorAll('#gameGrid .game').forEach(card => { const pin = card.querySelector('.compare-pin'), on = comparisonSelection.has(card.dataset.gameName); pin.classList.toggle('selected', on); pin.textContent = '📌'; pin.setAttribute('aria-pressed', String(on)); pin.setAttribute('aria-label', on ? 'Remove from comparison' : 'Add to comparison'); pin.title = on ? 'Remove from comparison' : 'Add to comparison'; card.classList.toggle('in-comparison', on); });
        document.querySelectorAll('#workspaceGameList .workspace-game-item[data-game-name]').forEach(item => {
            const on = comparisonSelection.has(item.dataset.gameName);
            item.classList.toggle('in-comparison', on);
            item.querySelector('.workspace-compare-indicator')?.toggleAttribute('hidden', !on);
        });
        document.querySelectorAll('.modal-window .modal-compare-toggle[data-game-name]').forEach(pin => {
            const on = comparisonSelection.has(pin.dataset.gameName);
            pin.classList.toggle('selected', on);
            pin.setAttribute('aria-pressed', String(on));
            pin.setAttribute('aria-label', on ? 'Remove from comparison' : 'Add to comparison');
            pin.title = on ? 'Remove from comparison' : 'Add to comparison';
        });
        if (!selected.length) {
            compareTable.innerHTML = '';
            return;
        }
        const head = `<thead><tr><th scope="col">Game details</th>${selected.map(g => { const thumbnail = g.thumbnail_url || g.default_thumbnail_url || '/royal-reels/thumbnails/default.svg'; return `<th scope="col"><div class="compare-game-head"><img class="compare-game-thumbnail" src="${escapeHtml(thumbnail)}" alt="${escapeHtml(g.name)} thumbnail" loading="lazy" onerror="this.onerror=null;this.src='/royal-reels/thumbnails/default.svg'"><span class="compare-game-name">${escapeHtml(g.name)}</span><button class="compare-remove" type="button" data-remove-compare="${escapeHtml(g.name)}" aria-label="Remove ${escapeHtml(g.name)}" title="Remove">×</button></div></th>`; }).join('')}</tr></thead>`;
        const rows = [
            ['Description', g => escapeHtml(g.descr)],
            ['RTP', g => g.rtp ? `<span class="rtp-metric"><b>RTP</b> <strong class="rtp-value">${escapeHtml(formatRTP(g.rtp))}</strong></span>` : '—'],
            ['Grid size', g => {
                const reels = String(g.config_number_of_reels ?? '').trim();
                const height = String(g.config_height ?? '').trim();
                return reels && height ? `${escapeHtml(reels)} × ${escapeHtml(height)}` : '—';
            }],
            ['Features', g => g.tags.map(tag => `<span class="compare-tag">${escapeHtml(tag)}</span>`).join('') || '—'],
            ['Badge', g => g.badge ? `<span class="compare-tag">${escapeHtml(g.badge)}</span>` : '—'],
            ['Color rail', g => `<span class="compare-color"><span class="compare-color-dot" style="background:${escapeHtml(g.markerColor)};color:${escapeHtml(g.markerColor)}"></span>${escapeHtml(g.markerColorName)}</span>`],
            ['Action', g => { const card = cards.find(item => item.dataset.gameName === g.name); const saved = !!card?.querySelector('.heart')?.classList.contains('saved'); return `<div class="compare-actions"><button class="compare-open-game" type="button" data-open-compare="${escapeHtml(g.name)}" aria-label="Open ${escapeHtml(g.name)}">▶ Open game</button><button class="compare-favorite${saved ? ' saved' : ''}" type="button" data-favorite-compare="${escapeHtml(g.name)}" aria-label="${saved ? 'Remove' : 'Add'} ${escapeHtml(g.name)} ${saved ? 'from' : 'to'} favorites" aria-pressed="${saved}" title="${saved ? 'Remove from' : 'Add to'} favorites">${saved ? '♥' : '♡'}</button></div>`; }]
        ];
        compareTable.innerHTML = head + '<tbody>' + rows.map(([label, value]) => `<tr><th scope="row">${label}</th>${selected.map(g => `<td>${value(g)}</td>`).join('')}</tr>`).join('') + '</tbody>';
    }
    function showModalCompareCount(win) {
        const existing = win.querySelector('.modal-compare-popup');
        existing?.remove();
        const popup = document.createElement('div');
        popup.className = 'modal-compare-popup';
        popup.setAttribute('role', 'status');
        popup.textContent = `📌 ${comparisonSelection.size} of 4 selected for comparison`;
        win.appendChild(popup);
        requestAnimationFrame(() => popup.classList.add('visible'));
        window.setTimeout(() => {
            popup.classList.remove('visible');
            window.setTimeout(() => popup.remove(), 180);
        }, 1800);
    }

    function showCompareLimitDialog(win) {
        win.querySelector('.modal-compare-dialog')?.remove();
        const dialog = document.createElement('div');
        dialog.className = 'modal-compare-dialog';
        dialog.innerHTML = `<div class="modal-compare-dialog-card" role="alertdialog" aria-modal="true" aria-label="Comparison limit"><div class="modal-compare-dialog-icon">📌</div><strong>Comparison limit reached</strong><p>You can compare up to 4 games at a time.</p><button type="button" class="btn btn-gold modal-compare-dialog-close">OK</button></div>`;
        win.appendChild(dialog);
        const close = () => dialog.remove();
        dialog.querySelector('.modal-compare-dialog-close').addEventListener('click', close);
        dialog.addEventListener('click', e => { if (e.target === dialog) close(); });
    }

    function toggleComparison(name) {
        if (comparisonSelection.has(name)) {
            comparisonSelection.delete(name);
            toast('Removed from comparison');
        }
        else if (comparisonSelection.size >= 4) {
            toast('Compare up to four games at a time');
            return;
        }
        else {
            comparisonSelection.add(name);
            toast('Added to comparison');
        }
        persistComparisonSelection();
        renderComparison();
    }
    document.getElementById('openComparedGames').addEventListener('click', () => {
        const selected = [...comparisonSelection].map(comparisonGame).filter(Boolean);
        if (!selected.length) {
            toast('Pin games to compare before opening them');
            return;
        }
        // Enable auto-arrangement first so every newly opened modal joins the same layout.
        autoArrangeEnabled = true;
        updateAutoArrangeSwitch();
        selected.forEach(game => {
            const card = cards.find(item => item.dataset.gameName === game.name);
            if (card)
                openGame(card);
        });
        requestAnimationFrame(() => {
            autoArrangeWindows();
            const workspace = document.getElementById('gameWorkspace');
            workspace.classList.add('open');
        });
        toast(`Opening ${selected.length} compared game${selected.length === 1 ? '' : 's'} in Auto Arrange`);
    });
    document.getElementById('clearComparison').addEventListener('click', () => { comparisonSelection.clear(); persistComparisonSelection(); renderComparison(); toast('Comparison cleared'); });
    document.getElementById('closeComparison').addEventListener('click', () => { comparisonHiddenByUser = true; renderComparison(); });
    showComparisonButton.addEventListener('click', () => { comparisonHiddenByUser = false; renderComparison(); comparisonPanel.scrollIntoView({ behavior: 'smooth', block: 'nearest' }); });
    compareTable.addEventListener('click', e => {
        const removeButton = e.target.closest('[data-remove-compare]');
        if (removeButton) {
            comparisonSelection.delete(removeButton.dataset.removeCompare);
            persistComparisonSelection();
            renderComparison();
            return;
        }
        const favoriteButton = e.target.closest('[data-favorite-compare]');
        if (favoriteButton) {
            const name = favoriteButton.dataset.favoriteCompare;
            const card = cards.find(item => item.dataset.gameName === name);
            const heart = card?.querySelector('.heart');
            if (heart) {
                heart.click();
                renderComparison();
            }
            return;
        }
        const openButton = e.target.closest('[data-open-compare]');
        if (openButton) {
            const name = openButton.dataset.openCompare;
            const card = cards.find(item => item.dataset.gameName === name);
            if (card) {
                openGame(card);
                toast(`Opened ${name}`);
            }
        }
    });
    // Stable card hover effects are handled by CSS. Avoid pointer-driven transforms
    // so the card cannot move out from under the cursor or interfere with its buttons.
    const pageSize = 9;
    let currentPage = 1;
    const PAGING_STORAGE_KEY = 'royalReelsPaging';
    let pagingEnabled = true;
    try {
        const savedPaging = localStorage.getItem(PAGING_STORAGE_KEY);
        if (savedPaging === 'false') pagingEnabled = false;
        else if (savedPaging === 'true') pagingEnabled = true;
    } catch (_error) {}
    const pagingToggle = document.getElementById('pagingToggle');
    function updatePagingToggle() {
        if (pagingToggle) {
            pagingToggle.setAttribute('aria-checked', String(pagingEnabled));
            pagingToggle.classList.toggle('is-enabled', pagingEnabled);
            pagingToggle.title = `Paging ${pagingEnabled ? 'on' : 'off'}`;
        }

        // The Color Line Prize List belongs to the paginated catalog layout.
        // Hide it whenever all games are shown without pagination.
        const linePrizes = document.getElementById('linePrizes');
        if (linePrizes) linePrizes.style.display = pagingEnabled ? '' : 'none';
    }
    let pagingChangeInProgress = false;
    async function setPagingEnabled(enabled) {
        if (pagingChangeInProgress || pagingEnabled === enabled) return;
        pagingChangeInProgress = true;
        if (pagingToggle) {
            pagingToggle.disabled = true;
            pagingToggle.setAttribute('aria-busy', 'true');
        }

        const requestId = ++catalogRequestSequence;
        try {
            await ensureGamePageLoaded(
                1,
                requestId,
                enabled ? CATALOG_PAGE_SIZE : CATALOG_UNPAGED_SIZE
            );
            if (requestId !== catalogRequestSequence) return;

            pagingEnabled = enabled;
            try {
                localStorage.setItem(PAGING_STORAGE_KEY, String(enabled));
            } catch (error) {
                console.warn('Unable to save pagination preference:', error);
            }
            randomMode = false;
            randomCardIds = [];
            currentPage = 1;
            lastRenderedPage = null;
            restoreGameGridOrder();
            updatePagingToggle();
            renderPagination();
        } catch (error) {
            console.error('Unable to change catalog paging mode:', error);
            toast(enabled
                ? 'Unable to load the first page; paging remains off'
                : 'Unable to load all games; paging remains on');
        } finally {
            pagingChangeInProgress = false;
            if (pagingToggle) {
                pagingToggle.disabled = false;
                pagingToggle.removeAttribute('aria-busy');
            }
        }
    }
    pagingToggle?.addEventListener('click', () => { void setPagingEnabled(!pagingEnabled); });

    // Restore the unpaged preference with one larger server request, not one
    // request per catalog page.
    if (!pagingEnabled) {
        void (async () => {
            try {
                await ensureGamePageLoaded(1, null, 500);
                restoreGameGridOrder();
                renderPagination();
            } catch (error) {
                console.error('Unable to restore unpaged catalog view:', error);
                pagingEnabled = true;
                try { localStorage.setItem(PAGING_STORAGE_KEY, 'true'); } catch (_error) {}
                updatePagingToggle();
                renderPagination();
                toast('Unable to load all games; paging has been turned back on');
            }
        })();
    }

    const slimViewToggle = document.getElementById('slimViewToggle');
    let slimViewEnabled = false;
    try { slimViewEnabled = localStorage.getItem('royalReelsSlimView') === 'true'; } catch (_error) {}
    function updateSlimView() {
        document.body.classList.toggle('slim-view', slimViewEnabled);
        if (!slimViewToggle) return;
        slimViewToggle.setAttribute('aria-checked', String(slimViewEnabled));
        slimViewToggle.classList.toggle('is-enabled', slimViewEnabled);
        const state = slimViewToggle.querySelector('.slim-view-toggle-state');

        slimViewToggle.title = `Slim view ${slimViewEnabled ? 'on' : 'off'}`;
    }
    slimViewToggle?.addEventListener('click', () => {
        slimViewEnabled = !slimViewEnabled;
        try { localStorage.setItem('royalReelsSlimView', String(slimViewEnabled)); } catch (_error) {}
        updateSlimView();
    });
    updateSlimView();

    const searchWrap = document.getElementById('catalogSearchWrap');
    const searchTrigger = document.getElementById('catalogSearchTrigger');
    const searchInput = document.getElementById('catalogSearchInput');
    let catalogSearchQuery = '';
    let catalogRequestSequence = 0;
    searchTrigger?.addEventListener('click', () => {
        const mobileSearch = mobileSearchMedia.matches;
        const opening = mobileSearch || !searchWrap.classList.contains('search-active');
        searchWrap.dataset.desktopExpanded = String(opening && !mobileSearch);
        searchWrap.classList.toggle('search-active', opening);
        searchInput.hidden = false;
        document.querySelector('#filters .game-menu-controls')?.classList.toggle('search-active', opening);
        searchTrigger.setAttribute('aria-label', opening ? 'Close game search' : 'Search games');
        searchTrigger.title = opening ? 'Close search' : 'Search games';
        searchTrigger.innerHTML = opening
            ? '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 6 12 12M18 6 6 18"></path></svg>'
            : '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10.8" cy="10.8" r="6.8"></circle><path d="m16 16 5 5"></path></svg>';
        if (opening) {
            // Opening the field is presentation-only: do not load catalog pages or rerender the grid.
            searchInput.focus();
        } else {
            const hadQuery = Boolean(catalogSearchQuery);
            searchInput.value = '';
            catalogSearchQuery = '';
            if (hadQuery) {
                catalogServerQuery = '';
                currentPage = 1;
                randomMode = false;
                lastRenderedPage = null;
                const requestId = ++catalogRequestSequence;
                void ensureGamePageLoaded(1, requestId, pagingEnabled ? CATALOG_PAGE_SIZE : CATALOG_UNPAGED_SIZE).then(() => {
                    if (requestId === catalogRequestSequence) renderPagination();
                }).catch(error => {
                    console.error('Unable to reset game search:', error);
                    toast('Unable to reload games; please try again');
                });
            }
        }
    });
    // Keep mobile search expanded, including when the viewport changes after startup.
    const mobileSearchMedia = window.matchMedia('(max-width: 700px)');
    function syncMobileSearchState() {
        const mobile = mobileSearchMedia.matches;
        // The header title is visible only in mobile layout. Populate it when
        // crossing the breakpoint, even if the user has not selected a tab.
        updateSelectedGameTabTitle();
        searchWrap?.classList.toggle('search-active', mobile || searchWrap.dataset.desktopExpanded === 'true');
        document.querySelector('#filters .game-menu-controls')?.classList.toggle('search-active', mobile || searchWrap?.dataset.desktopExpanded === 'true');
        if (searchInput) searchInput.hidden = false;
        if (searchTrigger) {
            searchTrigger.setAttribute('aria-label', mobile ? 'Search games' : (searchWrap?.classList.contains('search-active') ? 'Close game search' : 'Search games'));
            searchTrigger.title = mobile ? 'Search games' : (searchWrap?.classList.contains('search-active') ? 'Close search' : 'Search games');
            searchTrigger.innerHTML = !mobile && searchWrap?.dataset.desktopExpanded === 'true'
                ? '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m6 6 12 12M18 6 6 18"></path></svg>'
                : '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10.8" cy="10.8" r="6.8"></circle><path d="m16 16 5 5"></path></svg>';
        }
    }
    syncMobileSearchState();
    mobileSearchMedia.addEventListener?.('change', syncMobileSearchState);
    searchInput?.addEventListener('input', () => {
        catalogSearchQuery = searchInput.value.trim();
        catalogServerQuery = catalogSearchQuery;
        currentPage = 1;
        randomMode = false;
        lastRenderedPage = null;
        const requestId = ++catalogRequestSequence;
        void ensureGamePageLoaded(1, requestId).then(() => {
            if (requestId !== catalogRequestSequence) return;
            currentPage = 1;
            renderPagination();
        }).catch(error => {
            console.error('Unable to search game catalog:', error);
            toast('Unable to search games; please try again');
        });
    });
    searchInput?.addEventListener('keydown', event => {
        if (event.key === 'Escape') searchTrigger.click();
    });
    const supportedCatalogFilters = new Set(['all', 'new', 'favorites']);
    function visibleFilteredCards() {
        return cards.filter(card => {
            if (!randomMode && card.dataset.catalogLoaded !== 'true')
                return false;
            const tags = card.dataset.tags.split(' '), saved = card.querySelector('.heart').classList.contains('saved');
            const matchesCategory = activeFilter === 'all' || (activeFilter === 'favorites' ? saved : activeFilter === 'new' && tags.includes('new'));
            const matchesSearch = !catalogSearchQuery || card.dataset.gameName.toLocaleLowerCase().includes(catalogSearchQuery);
            return matchesCategory && matchesSearch;
        });
    }

    let tabCountRequest = 0;
    async function updateCatalogTabCounts() {
        const requestId = ++tabCountRequest;
        const buttons = [...document.querySelectorAll('.filter[data-filter]')];
        const favoriteNames = JSON.stringify([...favoriteGames]);
        const filters = ['all', 'new', 'favorites'];
        const counts = await Promise.all(filters.map(async filter => {
            const params = new URLSearchParams({
                page: '1',
                page_size: '1',
                q: catalogServerQuery,
                filter,
                favorite_names: favoriteNames
            });
            const response = await fetch('https://casino.dev.seqr.link/api/catalog?' + params.toString(), {
                cache: 'no-store',
                credentials: 'same-origin'
            });
            if (!response.ok) throw new Error(`Tab count request failed (${filter}): ${response.status}`);
            const result = await response.json();
            if (!result || !Number.isFinite(Number(result.total))) throw new Error(`Invalid tab count for ${filter}`);
            return Number(result.total);
        }));
        if (requestId !== tabCountRequest) return;
        buttons.forEach(button => {
            const index = filters.indexOf(button.dataset.filter);
            if (index < 0) return;
            const label = button.querySelector('.filter-count') || document.createElement('span');
            label.className = 'filter-count';
            label.textContent = String(counts[index]);
            label.setAttribute('aria-label', `${counts[index]} games`);
            if (!label.parentNode) button.appendChild(label);

            if (button.dataset.filter === 'favorites') {
                let expand = button.querySelector('.favorites-expand');
                if (!expand) {
                    expand = document.createElement('span');
                    expand.className = 'favorites-expand';
                    expand.setAttribute('role', 'button');
                    expand.setAttribute('tabindex', '0');
                    expand.setAttribute('aria-label', 'Open all favorites in Auto Arrange');
                    expand.title = 'Open all favorites in Auto Arrange';
                    expand.innerHTML = '<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M2 6V2h4M10 2h4v4M14 10v4h-4M6 14H2v-4M2 2l4 4m8-4-4 4m4 8-4-4m-8 4 4-4"/></svg>';
                    const openFavorites = async () => {
                        if (!favoriteGames.size) return;
                        expand.setAttribute('aria-busy', 'true');
                        try {
                            // Load the complete favorites collection from the server,
                            // independent of the currently displayed catalog page or search.
                            const params = new URLSearchParams({
                                page: '1',
                                page_size: '500',
                                q: '',
                                filter: 'favorites',
                                favorite_names: JSON.stringify([...favoriteGames])
                            });
                            const response = await fetch('https://casino.dev.seqr.link/api/catalog?' + params.toString(), {
                                cache: 'no-store',
                                credentials: 'same-origin'
                            });
                            if (!response.ok) throw new Error(`Favorites request failed: ${response.status}`);
                            const result = await response.json();
                            if (!result || !Array.isArray(result.games)) throw new Error('Invalid favorites response');
                            const favorites = result.games;
                            if (!favorites.length) {
                                toast('No favorite games found in the catalog');
                                return;
                            }
                            autoArrangeEnabled = true;
                            updateAutoArrangeSwitch();
                            favorites.forEach(game => {
                                const holder = document.createElement('div');
                                holder.innerHTML = gameCardHTML(game);
                                const card = holder.firstElementChild;
                                if (card) openGame(card);
                            });
                            requestAnimationFrame(() => {
                                autoArrangeWindows();
                                document.getElementById('gameWorkspace').classList.add('open');
                            });
                            toast(`Opening ${favorites.length} favorite game${favorites.length === 1 ? '' : 's'} in Auto Arrange`);
                        } catch (error) {
                            console.error('Unable to open all favorite games:', error);
                            toast('Unable to load all favorite games');
                        } finally {
                            expand.removeAttribute('aria-busy');
                        }
                    };
                    expand.addEventListener('click', event => { event.stopPropagation(); openFavorites(); });
                    expand.addEventListener('keydown', event => {
                        if (event.key === 'Enter' || event.key === ' ') {
                            event.preventDefault();
                            event.stopPropagation();
                            openFavorites();
                        }
                    });
                    button.appendChild(expand);
                }
                expand.hidden = counts[index] === 0;
            }
        });
        // Counts are populated asynchronously; refresh the fixed mobile header
        // only after the active tab's count has been inserted.
        updateSelectedGameTabTitle();
    }
    let lastRenderedPage = null;
    let pageSpinTimer = null;
    function restoreGameGridOrder() {
        const grid = document.getElementById('gameGrid');
        // Unwrap any interrupted reel animation. Random mode preserves the exact 4x4 order from its JSON config;
        // numbered pages return to canonical catalog order.
        grid.classList.remove('page-spinning', 'random-result-grid');
        grid.style.removeProperty('--random-grid-columns');
        grid.querySelectorAll('.game-column').forEach(col => col.remove());
        const catalogOrder = cards.filter(card => card.dataset.catalogLoaded === 'true').sort((a, b) => Number(a.dataset.pageIndex) - Number(b.dataset.pageIndex) || Number(a.dataset.pageOrder) - Number(b.dataset.pageOrder));
        const randomOnly = cards.filter(card => card.dataset.catalogLoaded !== 'true');
        const order = randomMode && randomCardIds.length ? [...randomCardIds, ...cards.filter(card => !randomCardIds.includes(card))] : [...catalogOrder, ...randomOnly];
        order.forEach(card => grid.appendChild(card));
    }
    async function spinToPage(nextPage) {
        const requestId = ++catalogRequestSequence;
        try {
            await ensureGamePageLoaded(nextPage, requestId, CATALOG_PAGE_SIZE);
            if (requestId !== catalogRequestSequence) return;
        }
        catch (error) {
            console.error('Unable to load selected game page:', error);
            toast('Unable to load that game page');
            return;
        }
        hideWinToast();
        lastColorMatchSignature = ''; // A new page must be allowed to announce the same matching trio again.
        randomMode = false;
        const grid = document.getElementById('gameGrid');
        if (pageSpinTimer) {
            clearTimeout(pageSpinTimer);
            pageSpinTimer = null;
        }
        restoreGameGridOrder();
        void grid.offsetWidth;
        currentPage = nextPage;
        renderPagination();
        const visible = [...grid.querySelectorAll('.game:not(.coming-soon-card)')].filter(card => card.style.display !== 'none');
        const columnCount = 4;
        const columns = [];
        for (let i = 0; i < columnCount; i++) {
            const col = document.createElement('div');
            col.className = 'game-column';
            col.style.setProperty('--column-index', i);
            col.style.display = 'contents';
            columns.push(col);
        }
        // Use one animated reel per grid column; each reel holds four cards.
        visible.forEach((card, i) => {
            const col = columns[i % columnCount];
            if (!col.isConnected)
                grid.appendChild(col);
            col.appendChild(card);
        });
        // Ensure four real grid columns during the animation, with each column holding up to 4 cards.
        grid.style.gridTemplateColumns = 'repeat(4,minmax(0,1fr))';
        columns.forEach((col, i) => {
            col.style.display = 'flex';
            col.style.flexDirection = 'column';
            col.style.gap = '17px';
            col.style.minWidth = '0';
            col.style.overflow = 'hidden';
            col.style.setProperty('--column-index', i);
            grid.appendChild(col);
        });
        grid.classList.add('page-spinning');
        pageSpinTimer = setTimeout(() => {
            grid.classList.remove('page-spinning');
            // Restore canonical card order after the reel animation so pages remain deterministic.
            restoreGameGridOrder();
            pageSpinTimer = null;
            scheduleColorMatchCheck();
        }, 980);
    }
    let randomMode = false;
    let randomCardIds = [];
    async function resolveRandomLayout(layout) {
        // The selected random_*.json file is the complete source for this random layout.
        // Do not load catalog pages here: Random must fetch only its selected layout JSON.
        // The random files intentionally contain complete game objects and their winning arrangement.
        return layout;
    }
    async function showRandomGames() {
        let randomGames;
        try {
            const params = new URLSearchParams({
                page: '1',
                page_size: '16',
                q: catalogServerQuery,
                filter: catalogServerFilter,
                favorite_names: JSON.stringify([...favoriteGames]),
                shuffle: '1'
            });
            const response = await fetch('https://casino.dev.seqr.link/api/catalog?' + params.toString(), {
                cache: 'no-store',
                credentials: 'same-origin'
            });
            if (!response.ok) throw new Error(`Random catalog request failed (${response.status})`);
            const result = await response.json();
            if (!result || !Array.isArray(result.games)) throw new Error('Random catalog response is invalid');
            randomGames = result.games;
            if (randomGames.length === 0) {
                toast(randomGames.length
                    ? 'At least sixteen games are required in this category to shuffle'
                    : 'No games available in this category');
                return;
            }
        } catch (error) {
            console.error('Unable to shuffle selected catalog category:', error);
            toast('Unable to shuffle games in this category');
            return;
        }

        hideWinToast();
        lastColorMatchSignature = '';
        // Random now shuffles the currently selected server-side category; it
        // does not switch the user back to All Games.
        const grid = document.getElementById('gameGrid');
        if (pageSpinTimer) {
            clearTimeout(pageSpinTimer);
            pageSpinTimer = null;
        }
        restoreGameGridOrder();
        randomMode = true;
        const byId = new Map(cards.map(card => [card.dataset.gameId, card]));
        randomGames.forEach((game, order) => {
            if (!gameData.some(item => item.id === game.id)) gameData.push(game);
            let card = byId.get(game.id);
            if (!card) {
                grid.insertAdjacentHTML('beforeend', gameCardHTML(game));
                card = grid.querySelector(`.game[data-game-id="${game.id}"]`);
                if (card) {
                    card.dataset.catalogLoaded = 'true';
                    card.dataset.pageIndex = '0';
                    card.dataset.pageOrder = String(order);
                    bindGameCard(card);
                    cards.push(card);
                    byId.set(game.id, card);
                }
            } else {
                card.dataset.pageOrder = String(order);
            }
        });
        randomCardIds = randomGames.map(game => byId.get(game.id)).filter(Boolean);
        if (randomCardIds.length !== randomGames.length || randomCardIds.length === 0) {
            toast('Random shuffle could not resolve all selected games');
            return;
        }
        currentPage = 1;
        renderPagination();
        restoreGameGridOrder();
        const visible = randomCardIds;
        // Keep Random on the same catalog grid: 4 columns on desktop, 2 on mobile,
        // regardless of how many cards the selected category returns.
        const columnCount = window.matchMedia('(max-width: 700px)').matches ? 2 : 4;
        grid.style.setProperty('--random-grid-columns', String(columnCount));
        grid.classList.add('random-result-grid');
        const columns = [];
        for (let i = 0; i < columnCount; i++) {
            const col = document.createElement('div');
            col.className = 'game-column';
            col.style.setProperty('--column-index', i);
            col.style.display = 'contents';
            columns.push(col);
        }
        visible.forEach((card, i) => {
            const col = columns[i % columnCount];
            if (!col.isConnected) grid.appendChild(col);
            col.appendChild(card);
        });
        void grid.offsetWidth;
        grid.classList.add('page-spinning');
        pageSpinTimer = setTimeout(() => {
            grid.classList.remove('page-spinning');
            restoreGameGridOrder();
            document.getElementById('randomGames').classList.remove('active');
            pageSpinTimer = null;
            scheduleColorMatchCheck();
        }, 980);
    }
    function updateWorkspaceSidebarToggle() {
        const page = document.getElementById('workspaceSidebarTogglePage');
        if (page)
            page.textContent = randomMode ? 'Random' : `Page ${currentPage}`;
    }

    function initWorkspaceSidebarToggle() {
        const sidebar = document.getElementById('workspaceSidebar');
        const toggle = document.getElementById('workspaceSidebarToggle');
        if (!sidebar || !toggle)
            return;
        toggle.addEventListener('click', () => {
            const expanded = sidebar.classList.toggle('is-expanded');
            toggle.setAttribute('aria-expanded', String(expanded));
        });
    }

    function updateWorkspaceSidebar(shownCards) {
        const list = document.getElementById('workspaceGameList');
        const label = document.getElementById('workspacePageLabel');
        if (!list || !label)
            return;

        label.textContent = randomMode ? `Random · ${shownCards.length} games` : `Page ${currentPage}`;
        updateWorkspaceSidebarToggle();
        list.replaceChildren();

        renderWorkspacePagination();
        renderWorkspaceCustomLinks();

        shownCards.forEach(card => {
            const title = card.querySelector('.game-title')?.textContent || card.dataset.gameName || 'Untitled game';
            const thumbnail = card.querySelector('.game-symbol');
            const item = document.createElement('button');
            item.type = 'button';
            item.className = 'workspace-game-item';
            item.dataset.gameName = card.dataset.gameName || title;
            const compared = comparisonSelection.has(item.dataset.gameName);
            item.classList.toggle('in-comparison', compared);
            item.title = `Open ${title}`;
            item.setAttribute('aria-label', `${compared ? '📌 Selected for comparison · ' : ''}Open ${title}`);

            const image = document.createElement('img');
            image.src = thumbnail?.currentSrc || thumbnail?.src || './thumbnails/default.svg';
            image.alt = '';
            image.loading = 'lazy';
            image.onerror = () => {
                image.onerror = null;
                image.src = './thumbnails/default.svg';
            };

            const name = document.createElement('span');
            name.textContent = title;
            const compareIndicator = document.createElement('span');
            compareIndicator.className = 'workspace-compare-indicator';
            compareIndicator.textContent = '📌';
            compareIndicator.title = 'Selected for comparison';
            compareIndicator.hidden = !compared;
            item.append(image, name, compareIndicator);
            item.addEventListener('click', () => openGame(card));
            list.appendChild(item);
        });

        if (!shownCards.length) {
            const empty = document.createElement('p');
            empty.className = 'workspace-sidebar-empty';
            empty.textContent = window.t ? window.t('no_games_on_this_page', 'No games on this page') : 'No games on this page';
            list.appendChild(empty);
        }
    }


    async function renderCustomLinks(containerId, classPrefix) {
        const list = document.getElementById(containerId);
        if (!list)
            return;
        list.replaceChildren();
        try {
            const response = await fetch('./modal_links.json', { cache: 'no-store' });
            if (!response.ok)
                throw new Error(`modal_links.json request failed (${response.status})`);
            const links = await response.json();
            if (!Array.isArray(links))
                throw new Error('modal_links.json must contain an array of link objects');
            for (const [index, link] of links.entries()) {
                if (!link || typeof link.name !== 'string' || !link.name.trim() || typeof link.url !== 'string' || !link.url.trim()) {
                    console.warn(`Skipping invalid custom modal link at index ${index}`);
                    continue;
                }
                let parsedUrl;
                try {
                    parsedUrl = new URL(link.url, document.baseURI);
                } catch {
                    console.warn(`Skipping invalid custom modal URL at index ${index}`);
                    continue;
                }
                if (!['http:', 'https:'].includes(parsedUrl.protocol)) {
                    console.warn(`Skipping unsupported custom modal URL protocol at index ${index}`);
                    continue;
                }
                const button = document.createElement('button');
                button.type = 'button';
                button.className = `${classPrefix}-link`;
                button.title = `Open ${link.name} in a modal`;
                button.textContent = link.name;
                button.addEventListener('click', () => openCustomLinkModal({ name: link.name.trim(), url: parsedUrl.href }));
                list.appendChild(button);
            }
            if (!list.children.length) {
                const empty = document.createElement('p');
                empty.className = `${classPrefix}-status`;
                empty.textContent = window.t ? window.t('no_custom_links_configured', 'No custom links configured') : 'No custom links configured';
                list.appendChild(empty);
            }
        } catch (error) {
            console.error('Unable to load custom modal links:', error);
            const message = document.createElement('p');
            message.className = `${classPrefix}-status`;
            message.textContent = 'Unable to load modal_links.json';
            list.appendChild(message);
        }
    }

    function renderWorkspaceCustomLinks() {
        return renderCustomLinks('workspaceCustomLinkList', 'workspace-custom');
    }

    function renderHomepageCustomLinks() {
        return renderCustomLinks('homepageCustomLinkList', 'homepage-custom');
    }

    function configureGameFrame(frame, title) {
        frame.title = title;
        frame.allow = 'fullscreen *; autoplay; gamepad; encrypted-media; picture-in-picture';
        frame.setAttribute('allowfullscreen', '');
        frame.setAttribute('sandbox', 'allow-scripts allow-forms allow-downloads allow-top-navigation-by-user-activation allow-same-origin');
        frame.referrerPolicy = 'strict-origin-when-cross-origin';
    }

    function openCustomLinkModal(link) {
        // Custom pages always use the shared Auto Arrange workspace layout.
        // Enable it before checking for an existing window so reopening a link
        // also restores the arranged layout for every currently open window.
        autoArrangeEnabled = true;
        updateAutoArrangeSwitch();

        const key = `custom-link:${link.name}`;
        if (openWindows.has(key)) {
            focusWindow(openWindows.get(key));
            requestAnimationFrame(autoArrangeWindows);
            return;
        }
        windowCounter++;
        const win = document.createElement('section');
        win.className = 'game-modal focused launching-game custom-link-modal';
        win.setAttribute('role', 'dialog');
        win.setAttribute('aria-modal', 'false');
        win.setAttribute('aria-label', link.name);
        win.style.zIndex = ++zCounter;
        if (innerWidth > 700) {
            const offset = (windowCounter - 1) % 7;
            win.style.left = Math.max(264, Math.min(innerWidth - 540, 280 + offset * 34)) + 'px';
            win.style.top = Math.max(12, Math.min(innerHeight - 420, 80 + offset * 28)) + 'px';
        }
        win.innerHTML = `<div class="window-bar"><span>♛ ROYAL REELS <span class="window-count">· ${escapeHtml(link.name)}</span></span><div class="window-controls"><button class="window-reload" type="button" aria-label="Reload ${escapeHtml(link.name)}" title="Reload ${escapeHtml(link.name)}">↻</button><button class="window-fullscreen" type="button" aria-label="Enter fullscreen" title="Enter fullscreen">⛶</button><button class="window-collapse" type="button" aria-label="Collapse window" title="Collapse window" aria-expanded="true">−</button><button class="window-close" type="button" aria-label="Close window" title="Close window">×</button></div></div><div class="game-launch-frame" aria-label="${escapeHtml(link.name)}"></div>`;
        const frame = document.createElement('iframe');
        const frameUrl = new URL(link.url, document.baseURI);
        if (frameUrl.origin === location.origin) {
            frameUrl.searchParams.set('rr_lang', window.currentLanguage || 'en');
        }
        configureGameFrame(frame, link.name);
        // Escape pressed while a same-origin custom page has focus must close
        // its parent workspace window (iframe keyboard events do not bubble up).
        frame.addEventListener('load', () => {
            try {
                const childDocument = frame.contentDocument;
                if (!childDocument || childDocument.__rrEscapeCloseBound) return;
                childDocument.__rrEscapeCloseBound = true;
                childDocument.addEventListener('keydown', event => {
                    if (event.key !== 'Escape' || event.defaultPrevented) return;
                    event.preventDefault();
                    event.stopPropagation();
                    closeWindow(key);
                }, true);
            } catch (error) {
                // Cross-origin custom pages cannot be inspected by the parent.
            }
        });
        frame.src = frameUrl.href;
        win.querySelector('.game-launch-frame').appendChild(frame);
        win.querySelector('.window-reload').addEventListener('click', event => {
            event.preventDefault();
            event.stopPropagation();
            frame.src = frameUrl.href;
        });
        win.querySelector('.window-close').addEventListener('click', () => closeWindow(key));
        const fullscreenButton = win.querySelector('.window-fullscreen');
        fullscreenButton.addEventListener('click', () => {
            if (!win.classList.contains('modal-fullscreen')) {
                expandWindowIfCollapsed(win);
                collapseOtherWindows(win);
                win._preFullscreen = { left: win.style.left, top: win.style.top, width: win.style.width, height: win.style.height, maxHeight: win.style.maxHeight };
                const toolbar = document.getElementById('workspaceToolbar');
                win.style.setProperty('--fullscreen-top', Math.max(72, Math.ceil((toolbar?.getBoundingClientRect().bottom || 56) + 12)) + 'px');
                win.classList.add('modal-fullscreen');
                fullscreenButton.setAttribute('aria-label', 'Exit fullscreen');
                fullscreenButton.title = 'Exit fullscreen';
            } else {
                restoreOtherWindowStates(win);
                win.classList.remove('modal-fullscreen');
                win.style.removeProperty('--fullscreen-top');
                const previous = win._preFullscreen || {};
                for (const property of ['left', 'top', 'width', 'height', 'maxHeight'])
                    win.style[property] = previous[property] || '';
                fullscreenButton.setAttribute('aria-label', 'Enter fullscreen');
                fullscreenButton.title = 'Enter fullscreen';
            }
            focusWindow(win);
        });
        win.addEventListener('pointerdown', () => focusWindow(win));
        gameWorkspace.appendChild(win);
        openWindows.set(key, win);
        gameWorkspace.classList.add('open');
        updateOpenGameCount();
        focusWindow(win);
        if (autoArrangeEnabled)
            requestAnimationFrame(autoArrangeWindows);
    }

    function renderWorkspacePagination() {
        const numbers = document.getElementById('workspacePageNumbers');
        const previous = document.getElementById('workspacePrevPage');
        const next = document.getElementById('workspaceNextPage');
        const random = document.getElementById('workspaceRandomGames');
        if (!numbers || !previous || !next || !random)
            return;

        const filtered = visibleFilteredCards();
        const totalPages = catalogSearchQuery ? catalogServerTotalPages : (pagingEnabled ? catalogServerTotalPages : 1);
        numbers.replaceChildren();
        const navigation = document.querySelector('.workspace-page-navigation');
        if (navigation) navigation.hidden = !pagingEnabled || Boolean(catalogSearchQuery);
        if (!pagingEnabled) { previous.disabled = true; next.disabled = true; random.classList.toggle('active', randomMode); return; }
        for (let page = 1; page <= totalPages; page++) {
            const button = document.createElement('button');
            button.type = 'button';
            button.className = 'workspace-page-number' + (!randomMode && page === currentPage ? ' active' : '');
            button.textContent = String(page);
            button.setAttribute('aria-label', (window.t ? window.t('page_number', 'Page {number}') : 'Page {number}').replace('{number}', String(page)));
            if (!randomMode && page === currentPage) {
                button.setAttribute('aria-current', 'page');
            }
            button.addEventListener('click', () => {
                if (randomMode || page !== currentPage) {
                    spinToPage(page);
                }
            });
            numbers.appendChild(button);
        }

        previous.disabled = randomMode || currentPage <= 1;
        next.disabled = randomMode || currentPage >= totalPages;
        random.classList.toggle('active', randomMode);
        random.setAttribute('aria-pressed', String(randomMode));
    }

    function renderPagination() {
        updateSelectedGameTabTitle();
        void updateCatalogTabCounts().catch(error => console.warn('Unable to update catalog tab counts:', error));
        const filtered = visibleFilteredCards(), totalPages = catalogServerTotalPages;
        currentPage = Math.min(currentPage, totalPages);
        const grid = document.getElementById('gameGrid');
        const shouldSpin = lastRenderedPage !== null && lastRenderedPage !== currentPage;
        cards.forEach(card => card.style.display = 'none');
        const shown = randomMode ? randomCardIds.filter(card => filtered.includes(card)) : filtered;
        shown.forEach(card => card.style.display = '');
        requestAnimationFrame(syncComingSoonCards);
        updateWorkspaceSidebar(shown);
        if (shouldSpin) {
            const visible = filtered;
            visible.forEach((card, i) => card.style.setProperty('--spin-index', i));
            grid.classList.remove('page-spinning');
            void grid.offsetWidth;
            grid.classList.add('page-spinning');
            setTimeout(() => { grid.classList.remove('page-spinning'); visible.forEach(card => card.style.removeProperty('--spin-index')); }, 1050);
        }
        lastRenderedPage = currentPage;
        const nums = document.getElementById('pageNumbers');
        nums.innerHTML = '';
        for (let page = 1; pagingEnabled && page <= totalPages; page++) {
            const b = document.createElement('button');
            b.className = 'page-btn' + (!randomMode && page === currentPage ? ' active' : '');
            b.textContent = page;
            b.type = 'button';
            b.setAttribute('aria-label', (window.t ? window.t('page_number', 'Page {number}') : 'Page {number}').replace('{number}', String(page)));
            if (!randomMode && page === currentPage)
                b.setAttribute('aria-current', 'page');
            b.addEventListener('click', () => {
                if (randomMode || page !== currentPage) {
                    spinToPage(page);
                    document.getElementById('games').scrollIntoView({ behavior: 'smooth', block: 'start' });
                }
            });
            nums.appendChild(b);
        }
        document.getElementById('pageStatus').textContent = shown.length ? (randomMode ? (window.t ? window.t('random_selection_status', 'Random selection · {count} games') : 'Random selection · {count} games').replace('{count}', String(shown.length)) : (window.t ? window.t('page_status', 'Page {current} of {total} · {count} games') : 'Page {current} of {total} · {count} games').replace('{current}', String(currentPage)).replace('{total}', String(totalPages)).replace('{count}', String(shown.length))) : (window.t ? window.t(filtered.length ? 'no_games_loaded_on_page' : 'no_games_found', filtered.length ? 'No games loaded on this page' : 'No games found') : (filtered.length ? 'No games loaded on this page' : 'No games found'));
        document.getElementById('randomGames').classList.toggle('active', randomMode);
        document.getElementById('prevPage').disabled = randomMode || currentPage <= 1 || filtered.length === 0;
        document.getElementById('nextPage').disabled = randomMode || currentPage >= totalPages || filtered.length === 0;
        document.getElementById('pagination').style.display = pagingEnabled && (totalPages > 1 || filtered.length > 0) ? 'flex' : 'none';
        scheduleColorMatchCheck();
    }
    document.getElementById('prevPage').addEventListener('click', () => {
        if (currentPage > 1) {
            spinToPage(currentPage - 1);
            document.getElementById('games').scrollIntoView({ behavior: 'smooth', block: 'start' });
        }
    });
    document.getElementById('nextPage').addEventListener('click', () => {
        const total = catalogServerTotalPages;
        if (currentPage < total) {
            spinToPage(currentPage + 1);
            document.getElementById('games').scrollIntoView({ behavior: 'smooth', block: 'start' });
        }
    });
    document.getElementById('randomGames').addEventListener('click', showRandomGames);
    document.getElementById('workspaceRandomGames').addEventListener('click', showRandomGames);
    document.getElementById('workspacePrevPage').addEventListener('click', () => {
        if (!randomMode && currentPage > 1) spinToPage(currentPage - 1);
    });
    document.getElementById('workspaceNextPage').addEventListener('click', () => {
        const total = catalogServerTotalPages;
        if (!randomMode && currentPage < total) spinToPage(currentPage + 1);
    });
    function applyFilter(filter) {
        if (!supportedCatalogFilters.has(filter))
            return;
        hideWinToast();
        lastColorMatchSignature = '';
        activeFilter = filter;
        catalogServerFilter = filter;
        currentPage = 1;
        randomMode = false;
        lastRenderedPage = null;
        document.querySelectorAll('.filter').forEach(b => b.classList.toggle('active', b.dataset.filter === filter));
        const requestId = ++catalogRequestSequence;
        void ensureGamePageLoaded(1, requestId, pagingEnabled ? CATALOG_PAGE_SIZE : CATALOG_UNPAGED_SIZE).then(() => {
            if (requestId === catalogRequestSequence) renderPagination();
        }).catch(error => {
            console.error('Unable to load selected catalog tab:', error);
            toast('Unable to load this game tab');
        });
    }
    document.querySelectorAll('.filter').forEach(b => b.addEventListener('click', () => applyFilter(b.dataset.filter)));
    renderPagination();
    renderComparison();
    void restoreRememberedComparisonGames();
    function bindGameCard(card) {
        if (card.dataset.handlersBound === 'true')
            return;
        card.dataset.handlersBound = 'true';
        const favoriteButton = card.querySelector('.heart');
        const isFavorite = favoriteGames.has(card.dataset.gameName);
        favoriteButton.classList.toggle('saved', isFavorite);
        favoriteButton.textContent = isFavorite ? '♥' : '♡';
        favoriteButton.setAttribute('aria-pressed', String(isFavorite));
        favoriteButton.setAttribute('aria-label', isFavorite ? 'Remove from favorites' : 'Add to favorites');
        const comparePin = card.querySelector('.compare-pin');
        const isCompared = comparisonSelection.has(card.dataset.gameName);
        comparePin.classList.toggle('selected', isCompared);
        comparePin.setAttribute('aria-pressed', String(isCompared));
        comparePin.setAttribute('aria-label', isCompared ? 'Remove from comparison' : 'Add to comparison');
        comparePin.title = isCompared ? 'Remove from comparison' : 'Add to comparison';
        card.classList.toggle('in-comparison', isCompared);
        comparePin.addEventListener('click', e => { e.preventDefault(); e.stopPropagation(); toggleComparison(card.dataset.gameName); });
        card.querySelector('.open-game-new-window')?.addEventListener('click', e => {
            e.preventDefault();
            e.stopPropagation();
            const launchUrl = card.dataset.launchUrl;
            if (!launchUrl) {
                toast('This game has no demo launch URL.');
                return;
            }
            window.open(launchUrl, '_blank', 'noopener,noreferrer');
        });
        card.querySelector('.heart').addEventListener('click', e => {
            e.preventDefault();
            e.stopPropagation();
            const b = e.currentTarget;
            const saved = b.classList.toggle('saved');
            if (saved) favoriteGames.add(card.dataset.gameName);
            else favoriteGames.delete(card.dataset.gameName);
            persistFavoriteGames();
            b.textContent = saved ? '♥' : '♡';
            b.setAttribute('aria-label', saved ? 'Remove from favorites' : 'Add to favorites');
            b.setAttribute('aria-pressed', String(saved));
            toast(saved ? 'Added to favorites' : 'Removed from favorites');
            renderComparison();
            if (activeFilter === 'favorites')
                applyFilter('favorites');
            else
                renderPagination();
        });
        // The card itself opens the game; the dedicated Play button was removed.
        card.addEventListener('click', e => {
            if (!e.target.closest('button'))
                openGame(card);
        });
    }
    cards.forEach(bindGameCard);
    async function openGameFromPath() {
        const match = location.pathname.match(/^\/g:([A-Za-z0-9]{8})\/?$/);
        if (!match)
            return;
        const id = match[1];
        try {
            let card = cards.find(item => item.dataset.gameId === id);
            for (let page = 0; !card && page < gamePageFiles.length; page++) {
                await ensureGamePageLoaded(page + 1);
                card = cards.find(item => item.dataset.gameId === id);
            }
            if (card) {
                openGame(card);
                document.getElementById('gameWorkspace').classList.add('open');
            }
            else
                toast('Game not found');
        }
        catch (error) {
            console.error('Unable to open linked game', error);
            toast('Unable to load game');
        }
    }
    window.addEventListener('load', openGameFromPath, { once: true });
    function updateAutoArrangeSwitch() {
        const button = document.getElementById('autoArrangeGames');
        if (!button)
            return;
        button.setAttribute('aria-checked', String(autoArrangeEnabled));
        button.classList.toggle('is-on', autoArrangeEnabled);
        button.title = autoArrangeEnabled ? 'Automatic arrangement is on' : 'Keep open game windows automatically arranged';
    }
    function updateOpenGameCount() {
        const count = document.getElementById('openGameCount');
        if (count)
            count.textContent = 'OPEN GAMES · ' + openWindows.size;
        const button = document.getElementById('closeAllGames');
        if (button)
            button.disabled = openWindows.size === 0;
    }
    document.getElementById('closeAllGames').addEventListener('click', () => {
        if (!openWindows.size)
            return;
        [...openWindows.keys()].forEach(title => closeWindow(title));
        toast('All game windows closed');
    });
    const gameDescriptions = {
        "Dragon's Treasure": "Track down ancient riches among fiery dragon symbols, glowing jewels, and legendary treasures.",
        "Pearl of the Deep": "Dive into an enchanted ocean of shimmering pearls, coral colors, and underwater discoveries.",
        "Diamond Dynasty": "A glamorous jewel-themed showcase filled with sparkling diamonds and royal purple ambience.",
        "Lucky Clover Gold": "A cheerful classic-inspired slot with lucky clovers, warm gold tones, and a timeless casino feel.",
        "Moonlight Fortune": "Explore a moonlit fantasy with celestial symbols, midnight blues, and mysterious fortunes.",
        "Phoenix Rising": "Rise through a fiery fantasy world of blazing feathers, ember effects, and bold adventure.",
        "Crown of Riches": "Enter a royal hall of emerald light, golden crowns, and regal treasure-room styling.",
        "Mystic Spellbook": "Open a magical spellbook surrounded by violet glow, arcane symbols, and enchanted atmosphere."
    };
    function openGame(card) {
        const title = card.querySelector('.game-title').textContent;
        if (openWindows.has(title)) {
            focusWindow(openWindows.get(title));
            return;
        }
        windowCounter++;
        const win = document.createElement('section');
        win.className = 'game-modal focused launching-game';
        win.setAttribute('role', 'dialog');
        win.setAttribute('aria-modal', 'false');
        win.setAttribute('aria-label', title);
        const isMobile = innerWidth <= 700, offset = (windowCounter - 1) % 7;
        win.style.zIndex = ++zCounter;
        if (!isMobile) {
            win.style.left = Math.max(264, Math.min(innerWidth - 540, 280 + offset * 34)) + 'px';
            win.style.top = Math.max(12, Math.min(innerHeight - 420, 80 + offset * 28)) + 'px';
        }
        win.innerHTML = `<div class="window-bar"><div class="game-modal-tabs" role="tablist" aria-label="${escapeHtml(title)} views"><div class="game-modal-tab-item"><button class="game-modal-tab active" type="button" role="tab" aria-selected="true" data-modal-tab="demo">Demo</button><button class="game-modal-tab-reload" type="button" data-modal-reload="demo" aria-label="Reload Demo" title="Reload Demo">↻</button><button class="game-modal-tab-open" type="button" data-modal-open-url="${escapeHtml(card.dataset.launchUrl || '')}" data-modal-open-label="Demo" aria-label="Open Demo in a separate window" title="Open Demo in a separate window">↗</button></div>${card.dataset.integrationUrl ? '<div class="game-modal-tab-item"><button class="game-modal-tab" type="button" role="tab" aria-selected="false" data-modal-tab="integration">Integration</button><button class="game-modal-tab-reload" type="button" data-modal-reload="integration" aria-label="Reload Integration" title="Reload Integration">↻</button><button class="game-modal-tab-open" type="button" data-modal-open-url="' + escapeHtml(card.dataset.integrationUrl) + '" data-modal-open-label="Integration" aria-label="Open Integration in a separate window" title="Open Integration in a separate window">↗</button></div>' : ''}${card.dataset.configurationUrl ? '<div class="game-modal-tab-item"><button class="game-modal-tab" type="button" role="tab" aria-selected="false" data-modal-tab="configuration">Configuration</button><button class="game-modal-tab-reload" type="button" data-modal-reload="configuration" aria-label="Reload Configuration" title="Reload Configuration">↻</button><button class="game-modal-tab-open" type="button" data-modal-open-url="' + escapeHtml(card.dataset.configurationUrl) + '" data-modal-open-label="Configuration" aria-label="Open Configuration in a separate window" title="Open Configuration in a separate window">↗</button></div>' : ''}${card.dataset.broadcastReceiverUrl ? '<div class="game-modal-tab-item"><button class="game-modal-tab" type="button" role="tab" aria-selected="false" data-modal-tab="broadcast">Broadcast Receiver</button><button class="game-modal-tab-reload" type="button" data-modal-reload="broadcast" aria-label="Reload Broadcast Receiver" title="Reload Broadcast Receiver">↻</button><button class="game-modal-tab-open" type="button" data-modal-open-url="' + escapeHtml(card.dataset.broadcastReceiverUrl) + '" data-modal-open-label="Broadcast Receiver" aria-label="Open Broadcast Receiver in a separate window" title="Open Broadcast Receiver in a separate window">↗</button></div>' : ''}</div><div class="window-controls"><button class="window-fullscreen" type="button" aria-label="Enter fullscreen" title="Enter fullscreen">⛶</button><button class="window-collapse" type="button" aria-label="Collapse window" title="Collapse window" aria-expanded="true">−</button><button class="window-close" type="button" aria-label="Close game" title="Close game">×</button></div></div><div class="game-modal-content"><div class="game-launch-frame game-modal-panel" data-modal-panel="demo" role="tabpanel" aria-label="Demo"></div><div class="game-modal-external-frame game-modal-panel" data-modal-panel="external" role="tabpanel" hidden></div></div>`;

        win.querySelectorAll('.game-modal-tab-open').forEach(button => {
            button.addEventListener('click', event => {
                event.preventDefault();
                event.stopPropagation();
                const url = button.dataset.modalOpenUrl;
                const label = button.dataset.modalOpenLabel;
                if (!url) {
                    toast(`This game has no ${label} URL.`);
                    return;
                }
                openCustomLinkModal({ name: `${title} · ${label}`, url });
            });
        });

        const modalTabs = [...win.querySelectorAll('.game-modal-tab')];
        const externalPanel = win.querySelector('.game-modal-external-frame');
        const demoPanel = win.querySelector('[data-modal-panel="demo"]');
        const modalTabURLs = {
            integration: card.dataset.integrationUrl,
            configuration: card.dataset.configurationUrl,
            broadcast: card.dataset.broadcastReceiverUrl
        };
        let externalFrame = null;
        function selectModalTab(selected, forceReload = false) {
            const tab = modalTabs.find(item => item.dataset.modalTab === selected);
            if (!tab) return;
            modalTabs.forEach(item => {
                const active = item === tab;
                item.classList.toggle('active', active);
                item.setAttribute('aria-selected', String(active));
            });
            demoPanel.hidden = selected !== 'demo';
            externalPanel.hidden = selected === 'demo';
            if (selected === 'demo') {
                if (forceReload) launchDemo();
                return;
            }
            const url = modalTabURLs[selected];
            if (!url) return;
            if (!externalFrame || externalFrame.dataset.modalTab !== selected) {
                externalFrame = document.createElement('iframe');
                externalFrame.dataset.modalTab = selected;
                configureGameFrame(externalFrame, `${title} ${tab.textContent.trim()}`);
                externalPanel.replaceChildren(externalFrame);
                externalFrame.src = url;
            } else if (forceReload) {
                externalFrame.src = url;
            }
        }
        modalTabs.forEach(tab => tab.addEventListener('click', () => selectModalTab(tab.dataset.modalTab)));
        win.querySelectorAll('.game-modal-tab-reload').forEach(button => {
            button.addEventListener('click', event => {
                event.preventDefault();
                event.stopPropagation();
                selectModalTab(button.dataset.modalReload, true);
            });
        });

        const collapseButton = win.querySelector('.window-collapse');
        collapseButton.addEventListener('click', () => {
            const collapsed = win.classList.toggle('modal-collapsed');
            collapseButton.textContent = collapsed ? '+' : '−';
            collapseButton.setAttribute('aria-expanded', String(!collapsed));
            collapseButton.setAttribute('aria-label', collapsed ? 'Expand window' : 'Collapse window');
            collapseButton.title = collapsed ? 'Expand window' : 'Collapse window';
        });
        win.querySelector('.window-close').addEventListener('click', () => closeWindow(title));
        const fullscreenButton = win.querySelector('.window-fullscreen');
        fullscreenButton.addEventListener('click', () => {
            const entering = !win.classList.contains('modal-fullscreen');
            if (entering) {
                expandWindowIfCollapsed(win);
                collapseOtherWindows(win);
                win._preFullscreen = { left: win.style.left, top: win.style.top, width: win.style.width, height: win.style.height, maxHeight: win.style.maxHeight };
                const toolbar = document.getElementById('workspaceToolbar');
                const toolbarBottom = toolbar ? toolbar.getBoundingClientRect().bottom : 56;
                win.style.setProperty('--fullscreen-top', Math.max(72, Math.ceil(toolbarBottom + 12)) + 'px');
                win.classList.add('modal-fullscreen');
                fullscreenButton.setAttribute('aria-label', 'Exit fullscreen');
                fullscreenButton.title = 'Exit fullscreen';
            } else {
                restoreOtherWindowStates(win);
                win.classList.remove('modal-fullscreen');
                win.style.removeProperty('--fullscreen-top');
                const prev = win._preFullscreen || {};
                for (const key of ['left', 'top', 'width', 'height', 'maxHeight']) win.style[key] = prev[key] || '';
                fullscreenButton.setAttribute('aria-label', 'Enter fullscreen');
                fullscreenButton.title = 'Enter fullscreen';
            }
            focusWindow(win);
        });

        function launchDemo() {
            const launchUrl = card.dataset.launchUrl;
            const frameHost = win.querySelector('.game-launch-frame');
            if (!launchUrl) {
                toast('This game has no demo launch URL.');
                return;
            }
            const countdownFrame = document.createElement('iframe');
            configureGameFrame(countdownFrame, `${title} demo launch countdown`);

            let gameFrame = null, gameLoaded = false, countdownFinished = false, swapped = false;
            const cleanup = () => window.removeEventListener('message', onLaunchMessage);
            const fitLaunchFrames = () => {
                frameHost.style.width = '100%'; frameHost.style.height = ''; frameHost.style.flex = '1 1 auto';
                for (const frame of [countdownFrame, gameFrame]) if (frame) { frame.style.width = '100%'; frame.style.height = '100%'; }
            };
            const swapToGame = () => {
                if (swapped || !gameFrame || !gameLoaded || !countdownFinished) return;
                swapped = true; cleanup(); countdownFrame.remove();
                gameFrame.classList.remove('rr-game-preload'); gameFrame.title = `${title} demo game`;
            };
            const onLaunchMessage = event => {
                if (event.origin !== location.origin || event.source !== countdownFrame.contentWindow || !event.data) return;
                if (event.data.type === 'rr-game-preload' && typeof event.data.target === 'string') {
                    let target; try { target = new URL(event.data.target); } catch { return; }
                    if (!['http:', 'https:'].includes(target.protocol) || gameFrame) return;
                    gameFrame = document.createElement('iframe');
                    configureGameFrame(gameFrame, `${title} demo game (preloading)`);
                    gameFrame.className = 'rr-game-preload'; fitLaunchFrames();
                    gameFrame.addEventListener('load', () => { gameLoaded = true; swapToGame(); }, { once: true });
                    frameHost.appendChild(gameFrame); gameFrame.src = target.href;
                } else if (event.data.type === 'rr-countdown-complete') { countdownFinished = true; swapToGame(); }
            };
            window.addEventListener('message', onLaunchMessage);
            countdownFrame.src = launchUrl;
            frameHost.replaceChildren(countdownFrame); fitLaunchFrames();
            win.classList.add('launching-game'); win.classList.remove('demo-expanded', 'demo-compact');
            if (autoArrangeEnabled) requestAnimationFrame(autoArrangeWindows);
        }

        win.addEventListener('pointerdown', () => focusWindow(win));
        makeDraggable(win, win.querySelector('.window-bar'));
        gameWorkspace.appendChild(win);
        openWindows.set(title, win);
        gameWorkspace.classList.add('open');
        updateOpenGameCount();
        focusWindow(win);
        if (autoArrangeEnabled) requestAnimationFrame(autoArrangeWindows);
        launchDemo();
    }
    function collapseOtherWindows(activeWindow) {
        activeWindow._otherWindowStates = [];

        openWindows.forEach(win => {
            if (win === activeWindow) return;

            const state = {
                window: win,
                collapsed: win.classList.contains('modal-collapsed'),
                fullscreen: win.classList.contains('modal-fullscreen')
            };
            activeWindow._otherWindowStates.push(state);

            win.classList.remove('modal-fullscreen');
            win.classList.add('modal-collapsed');

            const collapse = win.querySelector('.window-collapse');
            if (collapse) {
                collapse.textContent = '+';
                collapse.setAttribute('aria-expanded', 'false');
                collapse.setAttribute('aria-label', 'Expand window');
                collapse.title = 'Expand window';
            }

            const fullscreen = win.querySelector('.window-fullscreen');
            if (fullscreen) {
                fullscreen.setAttribute('aria-label', 'Enter fullscreen');
                fullscreen.title = 'Enter fullscreen';
            }
        });
    }

    function restoreOtherWindowStates(activeWindow) {
        const states = activeWindow._otherWindowStates || [];

        states.forEach(({ window: win, collapsed, fullscreen }) => {
            if (!win || !win.isConnected) return;

            win.classList.toggle('modal-collapsed', collapsed);
            win.classList.toggle('modal-fullscreen', fullscreen);

            const collapse = win.querySelector('.window-collapse');
            if (collapse) {
                collapse.textContent = collapsed ? '+' : '−';
                collapse.setAttribute('aria-expanded', String(!collapsed));
                collapse.setAttribute('aria-label', collapsed ? 'Expand window' : 'Collapse window');
                collapse.title = collapsed ? 'Expand window' : 'Collapse window';
            }

            const fullscreenButton = win.querySelector('.window-fullscreen');
            if (fullscreenButton) {
                fullscreenButton.setAttribute('aria-label', fullscreen ? 'Exit fullscreen' : 'Enter fullscreen');
                fullscreenButton.title = fullscreen ? 'Exit fullscreen' : 'Enter fullscreen';
            }
        });

        activeWindow._otherWindowStates = [];
    }

    function expandWindowIfCollapsed(win) {
        if (!win.classList.contains('modal-collapsed')) return;
        win.classList.remove('modal-collapsed');
        const collapse = win.querySelector('.window-collapse');
        if (collapse) {
            collapse.textContent = '−';
            collapse.setAttribute('aria-expanded', 'true');
            collapse.setAttribute('aria-label', 'Collapse window');
            collapse.title = 'Collapse window';
        }
    }

    function autoArrangeWindows() {
        const wins = [...openWindows.values()];
        if (!wins.length)
            return;
        const mobile = innerWidth <= 700;
        wins.forEach(win => {
            win.classList.remove('modal-fullscreen', 'dragging');
            const fs = win.querySelector('.window-fullscreen');
            if (fs) {
                fs.setAttribute('aria-label', 'Enter fullscreen');
                fs.title = 'Enter fullscreen';
            }
            win._preFullscreen = null;
            win.style.position = mobile ? 'relative' : 'absolute';
            win.style.transform = 'none';
            win.style.resize = 'both';
            win.style.minWidth = win.classList.contains('launching-game') ? '290px' : '0';
            win.style.minHeight = win.classList.contains('launching-game') ? '240px' : '0';
            win.style.maxWidth = 'none';
            win.style.maxHeight = 'none';
            win.style.margin = '0';
            // Launched games remain manually resizable. Allow the modal to scroll
            // only when its contents exceed the resized viewport.
            win.style.overflow = 'auto';
            win.classList.add('auto-arranged');
        });
        if (mobile) {
            gameWorkspace.style.overflowY = 'auto';
            wins.forEach((win, i) => { win.style.left = ''; win.style.top = ''; win.style.width = '100%'; win.style.height = win.classList.contains('launching-game') ? '78vh' : 'auto'; win.style.maxHeight = 'none'; win.style.zIndex = ++zCounter; });
            return;
        }
        gameWorkspace.style.overflow = 'hidden';
        const margin = 16, gap = 12, toolbarH = 56, sidebarW = 244;
        const usableW = Math.max(280, innerWidth - sidebarW - margin * 2);
        const usableH = Math.max(260, innerHeight - margin * 2 - toolbarH);
        // Prefer a balanced grid: four windows become a 2×2 layout, not 3+1.
        const cols = Math.ceil(Math.sqrt(wins.length));
        const rows = Math.ceil(wins.length / cols);
        const cellW = Math.floor((usableW - gap * (cols - 1)) / cols);
        const cellH = Math.floor((usableH - gap * (rows - 1)) / rows);
        wins.forEach((win, i) => {
            const col = i % cols, row = Math.floor(i / cols);
            win.style.left = (sidebarW + margin + col * (cellW + gap)) + 'px';
            win.style.top = (margin + toolbarH + row * (cellH + gap)) + 'px';
            win.style.width = cellW + 'px';
            win.style.height = cellH + 'px';
            win.style.maxHeight = cellH + 'px';
            win.style.zIndex = ++zCounter;
        });
    }
    document.getElementById('autoArrangeGames').addEventListener('click', () => {
        autoArrangeEnabled = !autoArrangeEnabled;
        updateAutoArrangeSwitch();
        if (autoArrangeEnabled) {
            autoArrangeWindows();
            toast('Auto arrange enabled');
        }
        else {
            openWindows.forEach(win => { win.classList.remove('auto-arranged'); win.style.position = 'absolute'; win.style.maxWidth = ''; win.style.maxHeight = ''; win.style.resize = ''; win.style.overflow = ''; win.style.margin = ''; win.style.minWidth = ''; win.style.minHeight = ''; win.style.transform = ''; });
            gameWorkspace.style.overflow = '';
            gameWorkspace.style.overflowY = '';
            toast('Auto arrange disabled');
        }
    });
    updateAutoArrangeSwitch();
    window.addEventListener('resize', () => {
        if (autoArrangeEnabled)
            autoArrangeWindows();
    });
    function focusWindow(win) {
        if (!win)
            return;
        document.querySelectorAll('#gameWorkspace .game-modal').forEach(w => w.classList.remove('focused'));
        win.classList.add('focused');
        win.style.zIndex = ++zCounter;
    }
    function closeWindow(title) {
        const win = openWindows.get(title);
        if (!win)
            return;
        win.remove();
        openWindows.delete(title);
        updateOpenGameCount();
        if (openWindows.size === 0) {
            gameWorkspace.classList.remove('open');
            gameWorkspace.style.overflow = '';
            gameWorkspace.style.overflowY = '';
            return;
        }
        if (autoArrangeEnabled)
            requestAnimationFrame(autoArrangeWindows);
    }
    function makeDraggable(win, bar) {
        let sx = 0, sy = 0, ox = 0, oy = 0, drag = false;
        bar.addEventListener('pointerdown', e => {
            if (innerWidth <= 700 || e.target.closest('button'))
                return;
            drag = true;
            win.classList.add('dragging');
            focusWindow(win);
            sx = e.clientX;
            sy = e.clientY;
            ox = win.offsetLeft;
            oy = win.offsetTop;
            bar.setPointerCapture(e.pointerId);
        });
        bar.addEventListener('pointermove', e => {
            if (!drag)
                return;
            const x = Math.max(0, Math.min(innerWidth - win.offsetWidth, ox + e.clientX - sx));
            const y = Math.max(0, Math.min(innerHeight - 80, oy + e.clientY - sy));
            win.style.left = x + 'px';
            win.style.top = y + 'px';
        });
        const stopDrag = () => {
            if (!drag)
                return;
            drag = false;
            win.classList.remove('dragging');
        };
        bar.addEventListener('pointerup', stopDrag);
        bar.addEventListener('pointercancel', stopDrag);
        bar.addEventListener('lostpointercapture', stopDrag);
    }
    document.addEventListener('keydown', e => {
        if (e.key === 'Escape' && openWindows.size && !e.defaultPrevented) {
            const [topmostKey] = [...openWindows.entries()]
                .sort((a, b) => (+b[1].style.zIndex) - (+a[1].style.zIndex))[0] || [];
            if (topmostKey !== undefined) {
                e.preventDefault();
                closeWindow(topmostKey);
            }
        }
    });
    // Decorative demo jackpot ticker
    let jackpot = 2485390;
    setInterval(() => { jackpot += Math.floor(Math.random() * 8) + 1; const jackpotValue = document.getElementById('jackpotValue'); if (jackpotValue) jackpotValue.textContent = 'GC ' + jackpot.toLocaleString('en-US'); }, 2400);
    initWorkspaceSidebarToggle();
    updatePagingToggle();
    renderHomepageCustomLinks();

})();
