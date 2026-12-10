import type { ReactNode } from 'react';
import { BrandMark } from './ui';

interface AuthLayoutProps {
    headline: string;
    blurb: string;
    children: ReactNode;
}

export function AuthLayout({ headline, blurb, children }: AuthLayoutProps) {
    return (
        <div className="vd-auth">
            <aside className="vd-auth-brand">
                <div className="vd-auth-brand-top">
                    <BrandMark size={30} />
                    <span className="vd-brand-name">VeloDrive</span>
                </div>
                <div className="vd-auth-copy">
                    <h1 className="vd-display">{headline}</h1>
                    <p className="vd-body mt-4 max-w-[400px]">{blurb}</p>
                </div>
                <p className="vd-caption">Secure by default · Files stay yours</p>
            </aside>
            <main className="vd-auth-panel">{children}</main>
        </div>
    );
}
