import { useEffect, useState } from 'react';

type LaunchProps = {
    url: string;
};

export default function Launch({ url }: LaunchProps) {
    const [countdown, setCountdown] = useState(3);
    const [iframeLoaded, setIframeLoaded] = useState(false);
    const ready = countdown === 0 && iframeLoaded;

    useEffect(() => {
        const timer = window.setInterval(() => {
            setCountdown((current) => Math.max(0, current - 1));
        }, 1000);

        return () => window.clearInterval(timer);
    }, []);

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
                        alignItems: 'center',
                        justifyContent: 'center',
                        background: '#000',
                        color: '#fff',
                        fontFamily: 'sans-serif',
                        fontSize: 'clamp(2rem, 8vw, 5rem)',
                        fontWeight: 600,
                    }}
                >
                    {countdown > 0 ? countdown : 'Loading…'}
                </div>
            )}
        </main>
    );
}
