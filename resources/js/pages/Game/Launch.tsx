import { useEffect, useState } from 'react';

type LaunchProps = {
    url: string;
};

const themes = {
    dark: {
        page: '#09090f',
        panel: '#13131e',
        accent: '#f7d27a',
        text: '#ffffff',
        muted: '#c7bdcf',
        line: '#ffffff24',
        background: 'radial-gradient(ellipse at 50% -20%, #3d2057 0, #15101f 34%, #09090f 70%)',
        colorScheme: 'dark',
    },
    light: {
        page: '#f4f1ea',
        panel: '#fffdf8',
        accent: '#97651c',
        text: '#24212a',
        muted: '#716c79',
        line: '#4b3c292e',
        background: 'radial-gradient(ellipse at 50% -20%, #e7d6ef 0, #f7f2e9 48%, #eeeae2 100%)',
        colorScheme: 'light',
    },
    neon: {
        page: '#080512',
        panel: '#130d25',
        accent: '#55f7ff',
        text: '#f7f2ff',
        muted: '#b2a5d1',
        line: '#55f7ff38',
        background: 'radial-gradient(ellipse at 50% -15%, #3b1260 0, #10071f 44%, #05040b 100%)',
        colorScheme: 'dark',
    },
    clear: {
        page: '#0c2025',
        panel: '#14353bd9',
        accent: '#b8fff2',
        text: '#efffff',
        muted: '#b4d6d8',
        line: '#b8fff244',
        background: 'linear-gradient(135deg, #0b242c, #1b4b51 48%, #132b3d)',
        colorScheme: 'dark',
    },
    granite: {
        page: '#17191c',
        panel: '#262a2f',
        accent: '#e2e5e8',
        text: '#f0f1f2',
        muted: '#b0b5bc',
        line: '#e0e5eb22',
        background: 'radial-gradient(ellipse at 50% -20%, #51565e 0, #25292e 40%, #141619 100%)',
        colorScheme: 'dark',
    },
    sunset: {
        page: '#21101d',
        panel: '#301728',
        accent: '#ffc078',
        text: '#fff5ec',
        muted: '#d9b3bd',
        line: '#ffb18d30',
        background: 'radial-gradient(ellipse at 50% -20%, #a9445d 0, #3b1835 42%, #1a101e 100%)',
        colorScheme: 'dark',
    },
    waterfall: {
        page: '#071a29',
        panel: '#0f2a3b',
        accent: '#8ee8ff',
        text: '#effaff',
        muted: '#a9cbd8',
        line: '#8ee8ff2b',
        background: 'radial-gradient(ellipse at 50% -20%, #1d6d83 0, #103246 40%, #071723 100%)',
        colorScheme: 'dark',
    },
} as const;

type ThemeName = keyof typeof themes;

function readSelectedTheme(): ThemeName {
    if (typeof window === 'undefined') return 'neon';

    try {
        const saved = window.localStorage.getItem('royalReelsTheme');
        return saved && saved in themes ? (saved as ThemeName) : 'neon';
    } catch {
        return 'neon';
    }
}

export default function Launch({ url }: LaunchProps) {
    const [countdown, setCountdown] = useState(3);
    const [iframeLoaded, setIframeLoaded] = useState(false);
    const [themeName, setThemeName] = useState<ThemeName>(readSelectedTheme);
    const ready = countdown === 0 && iframeLoaded;
    const theme = themes[themeName];

    useEffect(() => {
        const timer = window.setInterval(() => {
            setCountdown((current) => Math.max(0, current - 1));
        }, 1000);

        return () => window.clearInterval(timer);
    }, []);

    useEffect(() => {
        const syncTheme = () => setThemeName(readSelectedTheme());
        window.addEventListener('storage', syncTheme);
        window.addEventListener('pageshow', syncTheme);

        return () => {
            window.removeEventListener('storage', syncTheme);
            window.removeEventListener('pageshow', syncTheme);
        };
    }, []);

    useEffect(() => {
        document.documentElement.style.background = theme.background;
        document.documentElement.style.colorScheme = theme.colorScheme;
        document.body.style.background = theme.background;
        document.body.style.color = theme.text;
    }, [theme]);

    return (
        <main
            style={{
                position: 'fixed',
                inset: 0,
                width: '100vw',
                height: '100vh',
                margin: 0,
                padding: 0,
                overflow: 'hidden',
                background: theme.background,
                color: theme.text,
            }}
        >
            <style>{`
                @keyframes launch-countdown-drain {
                    from { stroke-dashoffset: 0; }
                    to { stroke-dashoffset: 301.6; }
                }
                @keyframes launch-spinner {
                    to { transform: rotate(360deg); }
                }
                .launch-countdown-ring {
                    display: block;
                    width: 116px;
                    height: 116px;
                    overflow: visible;
                    transform: rotate(-90deg);

                }
                .launch-countdown-progress {
                    stroke-dasharray: 301.6;
                    stroke-dashoffset: 0;
                    animation: launch-countdown-drain 3s linear forwards;
                }
                .launch-loading-ring {
                    transform-origin: center;
                    animation: launch-spinner 1.15s linear infinite;
                }
                @media (prefers-reduced-motion: reduce) {
                    .launch-countdown-progress { animation-duration: 3s; }
                    .launch-loading-ring { animation-duration: 2.5s; }
                }
            `}</style>
            <iframe
                title="Game"
                src={url}
                onLoad={() => setIframeLoaded(true)}
                sandbox="allow-downloads allow-forms allow-modals allow-orientation-lock allow-pointer-lock allow-popups allow-popups-to-escape-sandbox allow-presentation allow-same-origin allow-scripts allow-storage-access-by-user-activation allow-top-navigation allow-top-navigation-by-user-activation allow-top-navigation-to-custom-protocols"
                allow="accelerometer *; autoplay *; camera *; clipboard-read *; clipboard-write *; display-capture *; encrypted-media *; fullscreen *; gamepad *; geolocation *; gyroscope *; hid *; idle-detection *; magnetometer *; microphone *; midi *; payment *; picture-in-picture *; publickey-credentials-get *; screen-wake-lock *; serial *; usb *; web-share *; xr-spatial-tracking *"
                allowFullScreen
                referrerPolicy="no-referrer"
                style={{
                    display: 'block',
                    width: '100%',
                    height: '100%',
                    border: 0,
                    margin: 0,
                    padding: 0,
                    background: theme.page,
                    visibility: countdown > 0 ? 'hidden' : 'visible',
                }}
            />
            {!ready && (
                <div
                    role="status"
                    aria-live="polite"
                    style={{
                        position: 'absolute',
                        inset: 0,
                        zIndex: 1,
                        display: 'flex',
                        flexDirection: 'column',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 20,
                        background: theme.background,
                        color: theme.text,
                        fontFamily: 'Inter, ui-sans-serif, system-ui, sans-serif',
                    }}
                >
                    <div
                        style={{
                            position: 'relative',
                            display: 'grid',
                            placeItems: 'center',
                            width: 116,
                            height: 116,
                            borderRadius: '50%',
                            background: `radial-gradient(circle, ${theme.panel} 0%, ${theme.page} 72%)`,
                            boxShadow: `0 0 0 1px ${theme.line}, inset 0 1px 0 #ffffff12, 0 12px 42px #0003`,
                        }}
                    >
                        <svg
                            className="launch-countdown-ring"
                            viewBox="0 0 108 108"
                            aria-hidden="true"
                            style={{ filter: `drop-shadow(0 0 16px ${theme.accent}40)` }}
                        >
                            <circle cx="54" cy="54" r="48" fill="none" stroke={theme.line} strokeWidth="2.5" />
                            {countdown > 0 ? (
                                <circle
                                    className="launch-countdown-progress"
                                    cx="54"
                                    cy="54"
                                    r="48"
                                    fill="none"
                                    stroke={theme.accent}
                                    strokeWidth="2.5"
                                    strokeLinecap="round"
                                />
                            ) : (
                                <circle
                                    className="launch-loading-ring"
                                    cx="54"
                                    cy="54"
                                    r="48"
                                    fill="none"
                                    stroke={theme.accent}
                                    strokeWidth="2.5"
                                    strokeLinecap="round"
                                    strokeDasharray="78 224"
                                />
                            )}
                        </svg>
                        <span
                            style={{
                                position: 'absolute',
                                fontSize: 38,
                                fontWeight: 600,
                                lineHeight: 1,
                                letterSpacing: '-0.06em',
                                fontVariantNumeric: 'tabular-nums',
                                color: theme.text,
                                textShadow: `0 0 24px ${theme.accent}55`,
                            }}
                        >
                            {countdown > 0 ? countdown : '…'}
                        </span>
                    </div>
                    <div style={{ textAlign: 'center' }}>
                        <div
                            style={{
                                fontSize: 11,
                                fontWeight: 700,
                                letterSpacing: '0.2em',
                                textTransform: 'uppercase',
                                color: theme.accent,
                            }}
                        >
                            {countdown > 0 ? 'Preparing game' : 'Loading game'}
                        </div>
                        <div style={{ marginTop: 7, fontSize: 12, color: theme.muted }}>
                            {countdown > 0 ? 'Your game is getting ready' : 'Almost there'}
                        </div>
                    </div>
                </div>
            )}
        </main>
    );
}
