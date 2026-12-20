import { useCallback, useMemo, useState } from 'react';
import { Head } from '@inertiajs/react';
import type { FileItem, Paginator } from '../../types';
import { AppShell } from '../../components/AppShell';
import { ToastProvider } from '../../components/Toast';
import { EmptyState, SectionHeader } from '../../components/ui';
import { ListHead, ListRow, type DriveItem } from '../../components/FileViews';
import { ContextMenu, type MenuItem } from '../../components/ContextMenu';
import { PreviewModal } from '../../components/PreviewModal';
import { groupByDay } from '../../lib/format';

interface RecentPageProps {
    files: Paginator<FileItem>;
}

interface MenuState {
    x: number;
    y: number;
    file: FileItem;
}

function RecentPage({ files }: RecentPageProps) {
    const groups = useMemo(() => groupByDay(files.data, (file) => file.updated_at), [files.data]);
    const [preview, setPreview] = useState<FileItem | null>(null);
    const [selected, setSelected] = useState<number | null>(null);
    const [menu, setMenu] = useState<MenuState | null>(null);
    const closeMenu = useCallback(() => setMenu(null), []);

    const menuItems: MenuItem[] = [];
    if (menu !== null) {
        const { file } = menu;
        menuItems.push(
            { label: 'Open', icon: 'eye', onSelect: () => setPreview(file) },
            { label: 'Preview', icon: 'eye', onSelect: () => setPreview(file) },
            { label: 'Download', icon: 'download', onSelect: () => window.open(`/files/${file.id}`, '_self') },
        );
    }

    return (
        <>
            <Head title="Recent" />
            <AppShell current="recent" title="Recent">
                {files.data.length === 0 ? (
                    <EmptyState
                        icon="clock"
                        title="Nothing recent"
                        description="Files you open or update will show up here."
                    />
                ) : (
                    <div className="flex flex-col gap-7">
                        {groups.map((group) => (
                            <section key={group.label} aria-label={group.label}>
                                <SectionHeader
                                    title={group.label}
                                    meta={`${group.items.length} ${group.items.length === 1 ? 'file' : 'files'}`}
                                />
                                <div className="vd-list">
                                    <ListHead showLocation />
                                    {group.items.map((file) => {
                                        const item: DriveItem = { kind: 'file', file };

                                        return (
                                            <ListRow
                                                key={file.id}
                                                item={item}
                                                selected={selected === file.id}
                                                location={file.folder?.name ?? 'My Drive'}
                                                onOpen={() => setPreview(file)}
                                                onSelect={() => setSelected(file.id)}
                                                onMenu={(_, event) => {
                                                    setSelected(file.id);
                                                    setMenu({ x: event.clientX, y: event.clientY, file });
                                                }}
                                            />
                                        );
                                    })}
                                </div>
                            </section>
                        ))}
                    </div>
                )}
            </AppShell>
            {preview !== null ? <PreviewModal file={preview} onClose={() => setPreview(null)} /> : null}
            <ContextMenu
                state={menu === null ? null : { x: menu.x, y: menu.y, items: menuItems }}
                onClose={closeMenu}
            />
        </>
    );
}

export default function Recent(props: RecentPageProps) {
    return (
        <ToastProvider>
            <RecentPage {...props} />
        </ToastProvider>
    );
}
