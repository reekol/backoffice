import { useEffect, useState } from 'react';

type LaunchProps = {
    id: string;
};

type LaunchTargetResponse = {
    url?: string;
};

export default function Launch({ id }: LaunchProps) {
    const [url, setUrl] = useState<string | null>(null);
    const [error, setError] = useState(false);

    useEffect(() => {
        const controller = new AbortController();

        void (async () => {
            try {
                const response = await fetch(`/api/launch-target/${encodeURIComponent(id)}`, {
                    signal: controller.signal,
                    headers: { Accept: 'application/json' },
                });
                if (!response.ok) throw new Error('Unable to launch game');

                const result = (await response.json()) as LaunchTargetResponse;
                if (!result.url) throw new Error('Missing game launch URL');
                setUrl(result.url);
            } catch {
                if (!controller.signal.aborted) setError(true);
            }
        })();

        return () => controller.abort();
    }, [id]);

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
                background: '#000',
            }}
        >
            {url ? (
                <iframe
                    title="Game"
                    src={url}
                    allow="autoplay; fullscreen; gamepad"
                    allowFullScreen
                    referrerPolicy="no-referrer"
                    style={{
                        display: 'block',
                        width: '100%',
                        height: '100%',
                        border: 0,
                        margin: 0,
                        padding: 0,
                    }}
                />
            ) : (
                <div
                    role="status"
                    style={{
                        display: 'grid',
                        width: '100%',
                        height: '100%',
                        placeItems: 'center',
                        color: '#fff',
                        fontFamily: 'sans-serif',
                    }}
                >
                    {error ? 'Unable to launch game' : 'Loading game…'}
                </div>
            )}
        </main>
    );
}
