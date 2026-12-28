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
                height: '100dvh',
                margin: 0,
                padding: 0,
                overflow: 'hidden',
                background: '#000',
            }}
        >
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
        </main>
    );
}
