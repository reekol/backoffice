type LaunchProps = {
    url: string;
};

export default function Launch({ url }: LaunchProps) {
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
        </main>
    );
}
