import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react';
import { Link, router, usePage } from '@inertiajs/react';
import type { Breadcrumb, FileItem, FolderItem, SharedPageProps } from '../types';
import { Icon } from './Icons';
import { Avatar, BrandMark, Segmented, StorageMeter } from './ui';
import { useToast } from './Toast';
import { currentTheme, toggleTheme } from '../lib/theme';
import { encodeQuery, request } from '../lib/api';
import { fileIconName, fileKind, formatBytes, tintBackgroundFor, tintFor } from '../lib/format';

export type ViewMode = 'grid' | 'list';

interface AppShellProps {
    current: 'drive' | 'shared' | 'recent';
    breadcrumbs?: Breadcrumb[];
    title?: string;
    view?: ViewMode;
    onViewChange?: (view: ViewMode) => void;
    onUpload?: () => void;
    onNewFolder?: () => void;
    children: ReactNode;
}

const navItems = [
    { key: 'drive', href: '/drive', label: 'My Drive', icon: 'folder' },
    { key: 'shared', href: '/shared-with-me', label: 'Shared with me', icon: 'users' },
    { key: 'recent', href: '/recent', label: 'Recent', icon: 'clock' },
] as const;

interface SearchResults {
    files: FileItem[];
    folders: FolderItem[];
}

function highlight(text: string, query: string) {
    const trimmed = query.trim();
    if (trimmed === '') {
        return text;
    }

    const index = text.toLowerCase().indexOf(trimmed.toLowerCase());
    if (index === -1) {
        return text;
    }

    return (
        <>
            {text.slice(0, index)}
            <mark>{text.slice(index, index + trimmed.length)}</mark>
            {text.slice(index + trimmed.length)}
        </>
    );
}

function SearchOverlay({ onClose }: { onClose: () => void }) {
    const [query, setQuery] = useState('');
    const [results, setResults] = useState<SearchResults>({ files: [], folders: [] });
    const [loading, setLoading] = useState(false);
    const inputRef = useRef<HTMLInputElement>(null);

    useEffect(() => {
        inputRef.current?.focus();
    }, []);

    useEffect(() => {
        const trimmed = query.trim();
        if (trimmed === '') {
            setResults({ files: [], folders: [] });
            setLoading(false);

            return;
        }

        setLoading(true);
        const controller = new AbortController();
        const timer = window.setTimeout(async () => {
            try {
                const params = encodeQuery({ all: true, q: trimmed });
                const [files, folders] = await Promise.all([
                    request<{ data: FileItem[] }>('GET', `/files${params}`),
                    request<{ data: FolderItem[] }>('GET', `/folders${params}`),
                ]);
                if (!controller.signal.aborted) {
                    setResults({ files: files.data.slice(0, 5), folders: folders.data.slice(0, 3) });
                }
            } catch {
                // A failed lookup leaves the previous results on screen.
            } finally {
                if (!controller.signal.aborted) {
                    setLoading(false);
                }
            }
        }, 250);

        return () => {
            controller.abort();
            window.clearTimeout(timer);
        };
    }, [query]);

    useEffect(() => {
        function onKey(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                onClose();
            }
        }
        document.addEventListener('keydown', onKey);

        return () => document.removeEventListener('keydown', onKey);
    }, [onClose]);

    const hasResults = results.files.length > 0 || results.folders.length > 0;

    return (
        <div
            className="vd-overlay items-start justify-center pt-[12vh]"
            onMouseDown={(event) => {
                if (event.target === event.currentTarget) {
                    onClose();
                }
            }}
        >
            <div
                className="vd-dialog vd-search-panel w-full max-w-[640px]"
                role="dialog"
                aria-modal="true"
                aria-label="Search"
            >
                <div className="vd-search" style={{ width: '100%' }}>
                    <Icon name="search" size={18} />
                    <input
                        ref={inputRef}
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        placeholder="Search files and folders"
                        aria-label="Search files and folders"
                    />
                    {loading ? <span className="vd-caption">Searching…</span> : null}
                </div>

                {query.trim() === '' ? (
                    <p className="vd-caption mt-4">Type to search across your drive.</p>
                ) : hasResults ? (
                    <>
                        {results.folders.length > 0 ? (
                            <div className="vd-search-group">
                                <p className="vd-micro">Folders</p>
                                {results.folders.map((folder) => (
                                    <button
                                        key={`folder-${folder.id}`}
                                        type="button"
                                        className="vd-search-hit"
                                        onClick={() => {
                                            onClose();
                                            router.get(`/drive/${folder.id}`);
                                        }}
                                    >
                                        <span
                                            className="inline-flex h-8 w-8 items-center justify-center rounded-md"
                                            style={{
                                                background: 'var(--vd-tint-folder-bg)',
                                                color: 'var(--vd-tint-folder)',
                                            }}
                                        >
                                            <Icon name="folder" size={17} />
                                        </span>
                                        <span className="vd-body">{highlight(folder.name, query)}</span>
                                    </button>
                                ))}
                            </div>
                        ) : null}

                        {results.files.length > 0 ? (
                            <div className="vd-search-group">
                                <p className="vd-micro">Files</p>
                                {results.files.map((file) => (
                                    <button
                                        key={`file-${file.id}`}
                                        type="button"
                                        className="vd-search-hit"
                                        onClick={() => {
                                            onClose();
                                            router.get(file.folder_id === null ? '/drive' : `/drive/${file.folder_id}`);
                                        }}
                                    >
                                        <span
                                            className="inline-flex h-8 w-8 items-center justify-center rounded-md"
                                            style={{
                                                background: tintBackgroundFor(file.original_name, file.mime_type),
                                                color: tintFor(file.original_name, file.mime_type),
                                            }}
                                        >
                                            <Icon name={fileIconName(file)} size={17} />
                                        </span>
                                        <span className="vd-body">{highlight(file.original_name, query)}</span>
                                        <span className="vd-hit-loc vd-nums">
                                            {fileKind(file.original_name, file.mime_type).label} ·{' '}
                                            {formatBytes(file.size)}
                                        </span>
                                    </button>
                                ))}
                            </div>
                        ) : null}
                    </>
                ) : loading ? null : (
                    <p className="vd-caption mt-4">No results for “{query.trim()}”.</p>
                )}

                <p className="vd-caption mt-6 pb-2">
                    Press <kbd>Esc</kbd> to close
                </p>
            </div>
        </div>
    );
}

function AccountMenu({ onClose }: { onClose: () => void }) {
    const { auth } = usePage<SharedPageProps>().props;
    const { toast } = useToast();
    const [theme, setTheme] = useState(currentTheme());

    return (
        <div
            className="vd-menu"
            style={{ position: 'absolute', bottom: 56, left: 0, width: 232 }}
            role="menu"
            onMouseDown={(event) => event.stopPropagation()}
        >
            <div className="px-2 py-1.5">
                <p className="vd-body truncate font-medium">{auth.user?.name}</p>
                <p className="vd-caption truncate">{auth.user?.email}</p>
            </div>
            <div className="vd-menu-sep" />
            <button
                type="button"
                className="vd-menu-item"
                role="menuitem"
                onClick={() => {
                    const next = toggleTheme();
                    setTheme(next);
                    toast(next === 'dark' ? 'Dark appearance on' : 'Light appearance on');
                }}
            >
                <Icon name={theme === 'dark' ? 'sun' : 'moon'} size={17} />
                {theme === 'dark' ? 'Light appearance' : 'Dark appearance'}
            </button>
            <button
                type="button"
                className="vd-menu-item"
                role="menuitem"
                onClick={() => {
                    onClose();
                    router.post('/logout');
                }}
            >
                <Icon name="arrow-left" size={17} />
                Sign out
            </button>
        </div>
    );
}

export function AppShell({
    current,
    breadcrumbs,
    title,
    view = 'grid',
    onViewChange,
    onUpload,
    onNewFolder,
    children,
}: AppShellProps) {
    const { auth, storage, sharedCount, status } = usePage<SharedPageProps>().props;
    const [searchOpen, setSearchOpen] = useState(false);
    const [accountOpen, setAccountOpen] = useState(false);
    const [mobileNav, setMobileNav] = useState(false);
    const { toast } = useToast();

    useEffect(() => {
        if (status) {
            toast(status);
        }
    }, [status, toast]);

    useEffect(() => {
        function onKey(event: KeyboardEvent) {
            if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
                event.preventDefault();
                setSearchOpen(true);
            }
        }
        document.addEventListener('keydown', onKey);

        return () => document.removeEventListener('keydown', onKey);
    }, []);

    const closeAccount = useCallback(() => setAccountOpen(false), []);

    useEffect(() => {
        if (!accountOpen) {
            return;
        }
        const close = () => setAccountOpen(false);
        document.addEventListener('mousedown', close);

        return () => document.removeEventListener('mousedown', close);
    }, [accountOpen]);

    return (
        <div className="vd-shell">
            <aside className={`vd-sidebar ${mobileNav ? 'is-open' : ''}`} aria-label="Primary">
                <div className="vd-brand">
                    <BrandMark />
                    <span className="vd-brand-name">VeloDrive</span>
                </div>

                <nav className="vd-nav">
                    {navItems.map((item) => (
                        <Link
                            key={item.key}
                            href={item.href}
                            className={`vd-nav-item ${current === item.key ? 'is-active' : ''}`}
                            aria-current={current === item.key ? 'page' : undefined}
                        >
                            <Icon name={item.icon} size={18} />
                            {item.label}
                            {item.key === 'shared' && sharedCount > 0 ? (
                                <span className="vd-nav-count">{sharedCount}</span>
                            ) : null}
                        </Link>
                    ))}
                </nav>

                <div className="vd-sidebar-foot">
                    <StorageMeter storage={storage} />
                    <div className="relative">
                        <button
                            type="button"
                            className="vd-account"
                            aria-haspopup="menu"
                            aria-expanded={accountOpen}
                            onClick={(event) => {
                                event.stopPropagation();
                                setAccountOpen((open) => !open);
                            }}
                        >
                            <Avatar name={auth.user?.name ?? 'Guest'} />
                            <span className="min-w-0 flex-1">
                                <span className="vd-body block truncate font-medium">{auth.user?.name}</span>
                                <span className="vd-caption block truncate">{auth.user?.email}</span>
                            </span>
                            <Icon name="chevron-up" size={16} />
                        </button>
                        {accountOpen ? <AccountMenu onClose={closeAccount} /> : null}
                    </div>
                </div>
            </aside>

            {mobileNav ? (
                <div
                    className="fixed inset-0 z-[62] bg-black/40 md:hidden"
                    onClick={() => setMobileNav(false)}
                    aria-hidden="true"
                />
            ) : null}

            <div className="vd-main">
                <header className="vd-topbar">
                    <button
                        type="button"
                        className="vd-icon-btn vd-hamburger"
                        aria-label="Open navigation"
                        onClick={() => setMobileNav(true)}
                    >
                        <Icon name="menu" size={22} />
                    </button>

                    {breadcrumbs && breadcrumbs.length > 0 ? (
                        <nav className="vd-crumbs" aria-label="Breadcrumb">
                            <Link href="/drive" className="vd-crumb">
                                My Drive
                            </Link>
                            {breadcrumbs.map((crumb, index) => {
                                const last = index === breadcrumbs.length - 1;

                                return (
                                    <span key={crumb.id} className="flex min-w-0 items-center gap-1">
                                        <Icon name="chevron-right" size={14} className="vd-crumb-sep" />
                                        {last ? (
                                            <span className="vd-crumb is-current" aria-current="page">
                                                {crumb.name}
                                            </span>
                                        ) : (
                                            <Link href={`/drive/${crumb.id}`} className="vd-crumb">
                                                {crumb.name}
                                            </Link>
                                        )}
                                    </span>
                                );
                            })}
                        </nav>
                    ) : (
                        <h1 className="vd-crumbs">
                            <span className="vd-crumb is-current">{title ?? 'My Drive'}</span>
                        </h1>
                    )}

                    <div className="vd-topbar-spacer" />

                    <button type="button" className="vd-search" onClick={() => setSearchOpen(true)}>
                        <Icon name="search" size={17} />
                        <span className="flex-1 truncate text-left">Search files and folders</span>
                        <kbd className="vd-caption hidden lg:inline">⌘K</kbd>
                    </button>

                    {onViewChange ? (
                        <Segmented
                            value={view}
                            onChange={(next) => onViewChange(next as ViewMode)}
                            options={[
                                { value: 'grid', icon: 'grid', label: 'Grid view' },
                                { value: 'list', icon: 'list', label: 'List view' },
                            ]}
                        />
                    ) : null}

                    {onNewFolder ? (
                        <button
                            type="button"
                            className="vd-icon-btn hidden sm:inline-flex"
                            aria-label="New folder"
                            title="New folder"
                            onClick={onNewFolder}
                        >
                            <Icon name="folder-plus" size={20} />
                        </button>
                    ) : null}

                    {onUpload ? (
                        <button type="button" className="vd-btn vd-btn-primary" onClick={onUpload}>
                            <Icon name="upload" size={18} />
                            <span className="hidden sm:inline">Upload</span>
                        </button>
                    ) : null}
                </header>

                <main className="vd-content">{children}</main>
            </div>

            <nav className="vd-tabbar" aria-label="Primary">
                {navItems.map((item) => (
                    <Link
                        key={item.key}
                        href={item.href}
                        className={current === item.key ? 'is-active' : ''}
                        aria-current={current === item.key ? 'page' : undefined}
                    >
                        <Icon name={item.icon} size={20} />
                        {item.label}
                    </Link>
                ))}
            </nav>

            {searchOpen ? <SearchOverlay onClose={() => setSearchOpen(false)} /> : null}
        </div>
    );
}
