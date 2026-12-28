import { useEffect, useMemo, useState } from 'react';

type Game = {
    name: string;
    descr?: string;
    badge?: string;
    tags?: string[];
    symbol?: string;
    id: string;
    thumbnail_url?: string;
    default_thumbnail_url?: string;
};

const PAGE_SIZE = 12;
const LAUNCH_ORIGIN = 'https://casino.dev.seqr.link';

export default function Welcome() {
    const [games, setGames] = useState<Game[]>([]);
    const [query, setQuery] = useState('');
    const [filter, setFilter] = useState<'all' | 'new' | 'favorites'>('all');
    const [favorites, setFavorites] = useState<string[]>(() => {
        try { return JSON.parse(localStorage.getItem('royalReelsFavorites') || '[]'); } catch { return []; }
    });
    const [page, setPage] = useState(1);
    const [slim, setSlim] = useState(false);
    const [theme, setTheme] = useState(() => localStorage.getItem('royalReelsTheme') || 'neon');
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');

    useEffect(() => {
        let active = true;
        fetch('/casino/games.json')
            .then((response) => { if (!response.ok) throw new Error('Catalog could not be loaded'); return response.json(); })
            .then((data: Game[]) => { if (active) setGames(data); })
            .catch((reason: Error) => { if (active) setError(reason.message); })
            .finally(() => { if (active) setLoading(false); });
        return () => { active = false; };
    }, []);

    useEffect(() => {
        try { localStorage.setItem('royalReelsFavorites', JSON.stringify(favorites)); } catch { /* storage may be unavailable */ }
    }, [favorites]);

    useEffect(() => {
        try { localStorage.setItem('royalReelsTheme', theme); } catch { /* storage may be unavailable */ }
        document.documentElement.dataset.lobbyTheme = theme;
    }, [theme]);

    const filtered = useMemo(() => games.filter((game) => {
        const matchesQuery = game.name.toLowerCase().includes(query.trim().toLowerCase());
        const isNew = game.tags?.some((tag) => tag.toLowerCase() === 'new') || Boolean(game.badge);
        return matchesQuery && (filter === 'all' || (filter === 'new' ? isNew : favorites.includes(game.name)));
    }), [games, query, filter, favorites]);

    const totalPages = Math.max(1, Math.ceil(filtered.length / PAGE_SIZE));
    const visible = filtered.slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE);

    useEffect(() => { setPage(1); }, [query, filter]);

    function toggleFavorite(name: string) {
        setFavorites((current) => current.includes(name) ? current.filter((item) => item !== name) : [...current, name]);
    }

    function launch(game: Game) {
        window.open(`${LAUNCH_ORIGIN}/g:${encodeURIComponent(game.id)}?mode=demo`, '_blank', 'noopener,noreferrer');
    }

    function shuffle() {
        const next = [...filtered].sort(() => Math.random() - 0.5).slice(0, PAGE_SIZE);
        setGames((current) => [...next, ...current.filter((game) => !next.some((item) => item.id === game.id))]);
        setFilter('all');
        setQuery('');
        setPage(1);
    }

    return (
        <main className="lobby-shell">
            <header className="lobby-header">
                <a className="lobby-brand" href="/" aria-label="Royal Reels home">
                    <span className="lobby-brand-mark">♛</span><span>ROYAL <b>REELS</b></span>
                </a>
                <div className="lobby-header-actions">
                    <label className="lobby-search"><span aria-hidden="true">⌕</span><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search games..." aria-label="Search games" /></label>
                    <select aria-label="Page theme" value={theme} onChange={(event) => setTheme(event.target.value)}>
                        <option value="neon">Neon</option><option value="dark">Dark</option><option value="light">Light</option><option value="sunset">Sunset</option><option value="waterfall">Waterfall</option>
                    </select>
                </div>
            </header>

            <section className="lobby-hero">
                <div className="lobby-hero-copy">
                    <span className="lobby-eyebrow">THE ROYAL COLLECTION</span>
                    <h1>Find your next<br /><em>big adventure.</em></h1>
                    <p>Explore the collection, discover new releases and launch a demo in one click.</p>
                    <button className="lobby-primary" onClick={() => document.getElementById('game-catalog')?.scrollIntoView({ behavior: 'smooth' })}>Explore games <span>→</span></button>
                </div>
                <div className="lobby-hero-art" aria-hidden="true"><div className="lobby-orbit" /><div className="lobby-crown">♛</div><span className="lobby-coin coin-a">✦</span><span className="lobby-coin coin-b">♜</span><span className="lobby-coin coin-c">♦</span></div>
            </section>

            <section className="lobby-catalog" id="game-catalog">
                <div className="lobby-section-heading"><div><span className="lobby-eyebrow">CHOOSE YOUR GAME</span><h2>Game lobby <small>{filtered.length} games</small></h2></div><button className={slim ? 'lobby-tool active' : 'lobby-tool'} onClick={() => setSlim(!slim)} aria-pressed={slim}>▤ Slim view</button></div>
                <div className="lobby-toolbar">
                    <div className="lobby-tabs" role="tablist" aria-label="Game categories">
                        <button className={filter === 'all' ? 'active' : ''} onClick={() => setFilter('all')}>▦ All games</button>
                        <button className={filter === 'new' ? 'active' : ''} onClick={() => setFilter('new')}>✦ New</button>
                        <button className={filter === 'favorites' ? 'active' : ''} onClick={() => setFilter('favorites')}>♡ Favourites <span>{favorites.length}</span></button>
                    </div>
                    <button className="lobby-tool" onClick={shuffle}>⟳ Random spin</button>
                </div>

                {loading && <div className="lobby-state">Loading game catalog…</div>}
                {error && <div className="lobby-state lobby-error">{error}</div>}
                {!loading && !error && visible.length === 0 && <div className="lobby-state">No games match your search.</div>}
                <div className={slim ? 'lobby-grid slim' : 'lobby-grid'}>
                    {visible.map((game) => (
                        <article className="lobby-game-card" key={game.id}>
                            <button className="lobby-favorite" onClick={() => toggleFavorite(game.name)} aria-label={favorites.includes(game.name) ? `Remove ${game.name} from favourites` : `Add ${game.name} to favourites`} aria-pressed={favorites.includes(game.name)}>{favorites.includes(game.name) ? '♥' : '♡'}</button>
                            <button className="lobby-game-launch" onClick={() => launch(game)} aria-label={`Play ${game.name} demo`}>
                                <div className="lobby-game-image"><img src={game.thumbnail_url || game.default_thumbnail_url || '/casino/default.svg'} alt="" loading="lazy" onError={(event) => { event.currentTarget.src = game.default_thumbnail_url || '/casino/default.svg'; }} /><span className="lobby-play">▶</span>{game.badge && <span className="lobby-badge">{game.badge}</span>}</div>
                                <div className="lobby-game-info"><strong>{game.name.replace(/([a-z])([A-Z])/g, '$1 $2')}</strong><span>{game.descr || 'Casino game'}</span></div>
                            </button>
                        </article>
                    ))}
                </div>
                {totalPages > 1 && <nav className="lobby-pagination" aria-label="Game pages"><button disabled={page === 1} onClick={() => setPage(page - 1)}>←</button><span>Page {page} of {totalPages}</span><button disabled={page === totalPages} onClick={() => setPage(page + 1)}>→</button></nav>}
            </section>
            <footer className="lobby-footer"><span>ROYAL REELS</span><span>Demo games · For entertainment purposes</span></footer>
        </main>
    );
}
