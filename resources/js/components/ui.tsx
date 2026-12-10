import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode } from 'react';
import { forwardRef, useId } from 'react';
import { Link } from '@inertiajs/react';
import { Icon } from './Icons';
import { initials, formatBytes } from '../lib/format';
import type { StorageUsage } from '../types';

type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger';

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    small?: boolean;
    block?: boolean;
    icon?: string;
}

export function Button({ variant = 'primary', small, block, icon, className = '', children, ...props }: ButtonProps) {
    const classes = ['vd-btn', `vd-btn-${variant}`];
    if (small) classes.push('vd-btn-sm');
    if (block) classes.push('vd-btn-block');

    return (
        <button type={props.type ?? 'button'} className={`${classes.join(' ')} ${className}`} {...props}>
            {icon ? <Icon name={icon} size={small ? 16 : 18} /> : null}
            {children}
        </button>
    );
}

interface IconButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    icon: string;
    label: string;
    size?: number;
    small?: boolean;
}

export function IconButton({ icon, label, size = 20, small, className = '', ...props }: IconButtonProps) {
    return (
        <button
            type="button"
            aria-label={label}
            title={label}
            className={`vd-icon-btn ${small ? 'vd-icon-btn-sm' : ''} ${className}`}
            {...props}
        >
            <Icon name={icon} size={size} />
        </button>
    );
}

interface FieldProps {
    label?: string;
    error?: string | null;
    hint?: string;
    children: (id: string) => ReactNode;
}

export function Field({ label, error, hint, children }: FieldProps) {
    const id = useId();

    return (
        <div className="vd-field">
            {label ? (
                <label className="vd-label" htmlFor={id}>
                    {label}
                </label>
            ) : null}
            {children(id)}
            {error ? (
                <p className="vd-field-error" role="alert">
                    {error}
                </p>
            ) : hint ? (
                <p className="vd-caption">{hint}</p>
            ) : null}
        </div>
    );
}

interface TextInputProps extends InputHTMLAttributes<HTMLInputElement> {
    invalid?: boolean;
}

export const TextInput = forwardRef<HTMLInputElement, TextInputProps>(function TextInput(
    { invalid, className = '', ...props },
    ref,
) {
    return (
        <input
            ref={ref}
            className={`vd-input ${invalid ? 'vd-input-invalid' : ''} ${className}`}
            aria-invalid={invalid || undefined}
            {...props}
        />
    );
});

export function Avatar({ name, size = 32 }: { name: string; size?: number }) {
    return (
        <span
            className="vd-avatar"
            style={{ height: size, width: size, fontSize: Math.round(size / 2.6) }}
            aria-hidden="true"
        >
            {initials(name)}
        </span>
    );
}

export function SectionHeader({ title, meta, children }: { title: string; meta?: string; children?: ReactNode }) {
    return (
        <div className="vd-section-head">
            <div className="flex items-baseline gap-3">
                <h2 className="vd-micro">{title}</h2>
                {meta ? <span className="vd-caption vd-nums">{meta}</span> : null}
            </div>
            {children}
        </div>
    );
}

export function EmptyState({
    icon = 'folder',
    title,
    description,
    children,
}: {
    icon?: string;
    title: string;
    description?: string;
    children?: ReactNode;
}) {
    return (
        <div className="vd-empty">
            <span className="vd-empty-art">
                <Icon name={icon} size={40} strokeWidth={1.4} />
            </span>
            <h3 className="vd-heading">{title}</h3>
            {description ? <p className="vd-caption">{description}</p> : null}
            {children ? <div className="mt-3 flex items-center gap-3">{children}</div> : null}
        </div>
    );
}

export function StorageMeter({ storage }: { storage: StorageUsage }) {
    const percent = storage.limit > 0 ? Math.min(100, (storage.used / storage.limit) * 100) : 0;

    return (
        <div className="flex flex-col gap-2">
            <div className="flex items-baseline justify-between">
                <span className="vd-caption">Storage</span>
                <span className="vd-caption vd-nums">
                    {formatBytes(storage.used)} of {formatBytes(storage.limit)}
                </span>
            </div>
            <div
                className="vd-storage-bar"
                role="progressbar"
                aria-label="Storage used"
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={Math.round(percent)}
            >
                <span style={{ width: `${percent}%` }} />
            </div>
        </div>
    );
}

export function Segmented({
    value,
    onChange,
    options,
}: {
    value: string;
    onChange: (value: string) => void;
    options: { value: string; icon: string; label: string }[];
}) {
    return (
        <div className="vd-segmented" role="group" aria-label="View">
            {options.map((option) => (
                <button
                    key={option.value}
                    type="button"
                    className={value === option.value ? 'is-active' : ''}
                    aria-label={option.label}
                    aria-pressed={value === option.value}
                    title={option.label}
                    onClick={() => onChange(option.value)}
                >
                    <Icon name={option.icon} size={17} />
                </button>
            ))}
        </div>
    );
}

export function Pagination({
    page,
    lastPage,
    nextUrl,
    prevUrl,
    onPage,
}: {
    page: number;
    lastPage: number;
    nextUrl: string | null;
    prevUrl: string | null;
    onPage: (page: number) => void;
}) {
    if (lastPage <= 1) {
        return null;
    }

    return (
        <nav className="vd-pager" aria-label="Pagination">
            <button className="vd-btn vd-btn-ghost vd-btn-sm" onClick={() => onPage(page - 1)} disabled={!prevUrl}>
                <Icon name="chevron-left" size={16} /> Previous
            </button>
            <span className="vd-caption vd-nums">
                Page {page} of {lastPage}
            </span>
            <button className="vd-btn vd-btn-ghost vd-btn-sm" onClick={() => onPage(page + 1)} disabled={!nextUrl}>
                Next <Icon name="chevron-right" size={16} />
            </button>
        </nav>
    );
}

export function BrandMark({ size = 26 }: { size?: number }) {
    return (
        <span
            className="inline-flex items-center justify-center rounded-md text-white"
            style={{
                height: size,
                width: size,
                background: 'linear-gradient(135deg, #2b8dff, #0057d9)',
                fontSize: Math.round(size * 0.55),
                fontWeight: 700,
            }}
            aria-hidden="true"
        >
            V
        </span>
    );
}

export function InertiaLink({
    href,
    className,
    children,
    ...props
}: {
    href: string;
    className?: string;
    children: ReactNode;
}) {
    return (
        <Link href={href} className={className} {...props}>
            {children}
        </Link>
    );
}
