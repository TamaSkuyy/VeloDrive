import { Head, router } from '@inertiajs/react';
import type { ShareItem, Paginator } from '../../types';
import { AppShell } from '../../components/AppShell';
import { ToastProvider } from '../../components/Toast';
import { Avatar, Button, EmptyState, Pagination } from '../../components/ui';
import { Icon } from '../../components/Icons';
import { describeFile, fileKind, formatShareExpiry, iconForKind, tintBackgroundFor, tintFor } from '../../lib/format';

interface SharedPageProps {
    shares: Paginator<ShareItem>;
}

function ShareRow({ share }: { share: ShareItem }) {
    const folder = share.folder;
    const file = share.file;
    const name = folder?.name ?? file?.original_name ?? 'Untitled';
    const background = folder
        ? 'var(--vd-tint-folder-bg)'
        : tintBackgroundFor(file?.original_name ?? '', file?.mime_type ?? '');
    const color = folder ? 'var(--vd-tint-folder)' : tintFor(file?.original_name ?? '', file?.mime_type ?? '');

    return (
        <div className="vd-row" style={{ gridTemplateColumns: 'minmax(0,1fr) 180px 120px 120px 132px' }}>
            <div className="vd-row-name">
                <span
                    className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-md"
                    style={{ background, color }}
                >
                    <Icon
                        name={
                            folder
                                ? 'folder'
                                : iconForKind(fileKind(file?.original_name ?? '', file?.mime_type ?? '').key)
                        }
                        size={18}
                    />
                </span>
                <span className="min-w-0">
                    <span className="vd-body block truncate font-medium">{name}</span>
                    <span className="vd-caption block truncate">
                        {folder ? 'Folder' : file ? describeFile(file) : 'File'}
                    </span>
                </span>
            </div>
            <div className="vd-row-cell">
                <span className="flex items-center gap-2">
                    <Avatar name={share.user?.name ?? 'Owner'} size={24} />
                    <span className="truncate">{share.user?.name ?? 'Owner'}</span>
                </span>
            </div>
            <div className="vd-row-cell">
                <span className={`vd-badge ${share.role === 'editor' ? 'vd-badge-accent' : ''}`}>
                    {share.role === 'editor' ? 'Editor' : 'Viewer'}
                </span>
            </div>
            <div className="vd-row-cell vd-nums">{formatShareExpiry(share.expires_at)}</div>
            <div className="vd-row-actions">
                {folder ? (
                    <Button variant="secondary" small onClick={() => router.get(`/drive/${folder.id}`)}>
                        Open
                    </Button>
                ) : file ? (
                    <Button
                        variant="secondary"
                        small
                        icon="download"
                        onClick={() => window.open(`/files/${file.id}`, '_self')}
                    >
                        Download
                    </Button>
                ) : null}
            </div>
        </div>
    );
}

function SharedPage({ shares }: SharedPageProps) {
    return (
        <>
            <Head title="Shared with me" />
            <AppShell current="shared" title="Shared with me">
                {shares.data.length === 0 ? (
                    <EmptyState
                        icon="users"
                        title="Nothing shared with you yet"
                        description="Files and folders other people share with you will appear here."
                    />
                ) : (
                    <>
                        <div className="vd-list">
                            <div
                                className="vd-list-head"
                                style={{ gridTemplateColumns: 'minmax(0,1fr) 180px 120px 120px 132px' }}
                            >
                                <span className="vd-micro">Name</span>
                                <span className="vd-micro">Shared by</span>
                                <span className="vd-micro">Access</span>
                                <span className="vd-micro">Expires</span>
                                <span className="sr-only">Actions</span>
                            </div>
                            {shares.data.map((share) => (
                                <ShareRow key={share.id} share={share} />
                            ))}
                        </div>
                        <Pagination
                            page={shares.current_page}
                            lastPage={shares.last_page ?? 1}
                            nextUrl={shares.next_page_url}
                            prevUrl={shares.prev_page_url}
                            onPage={(page) => router.get(`/shared-with-me?page=${page}`, {}, { preserveState: true })}
                        />
                    </>
                )}
            </AppShell>
        </>
    );
}

export default function Shared(props: SharedPageProps) {
    return (
        <ToastProvider>
            <SharedPage {...props} />
        </ToastProvider>
    );
}
