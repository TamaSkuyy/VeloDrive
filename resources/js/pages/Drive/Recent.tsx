import { useMemo } from 'react';
import { Head } from '@inertiajs/react';
import type { FileItem, Paginator } from '../../types';
import { AppShell } from '../../components/AppShell';
import { ToastProvider } from '../../components/Toast';
import { EmptyState, SectionHeader } from '../../components/ui';
import { ListHead, ListRow, type DriveItem } from '../../components/FileViews';
import { groupByDay } from '../../lib/format';

interface RecentPageProps {
    files: Paginator<FileItem>;
}

function RecentPage({ files }: RecentPageProps) {
    const groups = useMemo(() => groupByDay(files.data, (file) => file.updated_at), [files.data]);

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
                                <SectionHeader title={group.label} meta={`${group.items.length} files`} />
                                <div className="vd-list">
                                    <ListHead showLocation />
                                    {group.items.map((file) => {
                                        const item: DriveItem = { kind: 'file', file };

                                        return (
                                            <ListRow
                                                key={file.id}
                                                item={item}
                                                selected={false}
                                                location={file.folder?.name ?? 'My Drive'}
                                                onOpen={() => window.open(`/files/${file.id}`, '_self')}
                                                onSelect={() => undefined}
                                                onMenu={() => undefined}
                                            />
                                        );
                                    })}
                                </div>
                            </section>
                        ))}
                    </div>
                )}
            </AppShell>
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
