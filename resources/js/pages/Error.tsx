import { BrandMark } from '../components/ui';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-screen flex-col" style={{ background: 'var(--vd-canvas)' }}>
            <header className="flex h-14 items-center gap-2 px-6">
                <BrandMark size={24} />
                <span className="vd-brand-name">VeloDrive</span>
            </header>
            <main className="flex flex-1 items-center justify-center px-6">
                <div className="vd-dialog w-full max-w-[420px] text-center">
                    <p
                        className="vd-nums"
                        style={{ fontSize: 40, fontWeight: 700, letterSpacing: '-0.03em', color: 'var(--vd-ink-3)' }}
                    >
                        {error.status}
                    </p>
                    <h1 className="vd-heading mt-2">This page couldn’t load</h1>
                    <p className="vd-body mt-2">{error.message}</p>
                    <div className="mt-6 flex justify-center gap-2">
                        <a className="vd-btn vd-btn-primary" href="/drive">
                            Back to My Drive
                        </a>
                    </div>
                </div>
            </main>
        </div>
    );
}
