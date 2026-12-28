import { useEffect, useRef } from 'react';

const ASSET_ROOT = '/royal-reels';

export default function Welcome() {
    const host = useRef<HTMLDivElement>(null);

    useEffect(() => {
        let cancelled = false;
        const addedScripts: HTMLScriptElement[] = [];
        const style = document.createElement('link');
        style.rel = 'stylesheet';
        style.href = `${ASSET_ROOT}/styles.css`;
        style.dataset.royalReels = 'styles';
        document.head.appendChild(style);

        const loadScript = (src: string) => new Promise<void>((resolve, reject) => {
            const script = document.createElement('script');
            script.src = src;
            script.async = false;
            script.onload = () => resolve();
            script.onerror = () => reject(new Error(`Unable to load ${src}`));
            addedScripts.push(script);
            document.body.appendChild(script);
        });

        (async () => {
            try {
                const response = await fetch(`${ASSET_ROOT}/lobby.html`);
                if (!response.ok) throw new Error('Unable to load the Royal Reels lobby markup');
                const markup = await response.text();
                if (cancelled || !host.current) return;
                host.current.innerHTML = markup;
                try {
                    const theme = localStorage.getItem('royalReelsTheme') || 'neon';
                    document.body.dataset.theme = theme;
                    document.documentElement.style.colorScheme = theme === 'light' ? 'light' : 'dark';
                } catch { document.body.dataset.theme = 'neon'; }
                await loadScript(`${ASSET_ROOT}/js/i18n.js`);
                await loadScript(`${ASSET_ROOT}/js/app.js`);
                await loadScript(`${ASSET_ROOT}/js/theme-controller.js`);
            } catch (error) {
                if (!cancelled && host.current) {
                    host.current.textContent = error instanceof Error ? error.message : 'Unable to initialize the lobby';
                }
            }
        })();

        return () => {
            cancelled = true;
            addedScripts.forEach((script) => script.remove());
            style.remove();
            if (host.current) host.current.replaceChildren();
            delete document.body.dataset.theme;
        };
    }, []);

    return <div ref={host} id="royal-reels-root" />;
}
