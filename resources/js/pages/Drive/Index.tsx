import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Head, router, usePage } from '@inertiajs/react';
import type { Breadcrumb, FileItem, FolderItem, Paginator, SharedPageProps } from '../../types';
import { AppShell, type ViewMode } from '../../components/AppShell';
import { ToastProvider, useToast } from '../../components/Toast';
import { ContextMenu, type MenuItem } from '../../components/ContextMenu';
import { GridCard, ListHead, ListRow, actionMenuItems, type DriveItem } from '../../components/FileViews';
import {
    DeleteDialog,
    MoveDialog,
    NewFolderDialog,
    RenameDialog,
    type DriveTarget,
} from '../../components/FileDialogs';
import { ShareDialog } from '../../components/ShareDialog';
import { PreviewModal } from '../../components/PreviewModal';
import { UploadQueue } from '../../components/UploadQueue';
import { Button, EmptyState, Pagination, SectionHeader } from '../../components/ui';
import { Icon } from '../../components/Icons';
import { createUpload, uploadFile, type UploadTask } from '../../lib/upload';

interface FolderPageProps {
    title: string;
    folder: FolderItem | null;
    breadcrumbs: Breadcrumb[];
    files: Paginator<FileItem>;
    folders: Paginator<FolderItem>;
}

type DialogState =
    | { kind: 'new-folder' }
    | { kind: 'rename'; target: DriveTarget }
    | { kind: 'move'; target: DriveTarget }
    | { kind: 'delete'; target: DriveTarget }
    | { kind: 'share'; target: DriveTarget }
    | { kind: 'preview'; file: FileItem }
    | null;

type ContextMenuState = { x: number; y: number; item: DriveItem } | null;

function itemKey(item: DriveItem) {
    return item.kind === 'file' ? `file-${item.file.id}` : `folder-${item.folder.id}`;
}

function readView(): ViewMode {
    try {
        return window.localStorage.getItem('vd-view') === 'list' ? 'list' : 'grid';
    } catch {
        return 'grid';
    }
}

function DrivePage({ title, folder, breadcrumbs, files, folders }: FolderPageProps) {
    const { toast } = useToast();
    const { auth } = usePage<SharedPageProps>().props;
    const authId = auth.user?.id ?? null;
    const isOwner = folder === null || folder.user_id === authId;
    const [view, setView] = useState<ViewMode>(readView);
    const [selected, setSelected] = useState<string | null>(null);
    const [menu, setMenu] = useState<ContextMenuState>(null);
    const [dialog, setDialog] = useState<DialogState>(null);
    const [dragging, setDragging] = useState(false);
    const [tasks, setTasks] = useState<UploadTask[]>([]);
    const inputRef = useRef<HTMLInputElement>(null);
    const queueRef = useRef<UploadTask[]>([]);
    const runningRef = useRef(0);

    const items: DriveItem[] = useMemo(
        () => [
            ...folders.data.map((entry): DriveItem => ({ kind: 'folder', folder: entry })),
            ...files.data.map((entry): DriveItem => ({ kind: 'file', file: entry })),
        ],
        [files.data, folders.data],
    );

    const selectedItem = items.find((item) => itemKey(item) === selected) ?? null;
    const rootName = folder === null ? 'My Drive' : folder.name;
    const location = breadcrumbs.map((crumb) => crumb.name).join(' / ') || 'My Drive';

    const changeView = useCallback((next: ViewMode) => {
        setView(next);
        try {
            window.localStorage.setItem('vd-view', next);
        } catch {
            // Storage can be unavailable (private mode); the view still changes in memory.
        }
    }, []);

    function ownsItem(item: DriveItem): boolean {
        return item.kind === 'file' ? item.file.user_id === authId : item.folder.user_id === authId;
    }

    function open(item: DriveItem) {
        if (item.kind === 'folder') {
            router.get(`/drive/${item.folder.id}`);

            return;
        }

        setDialog({ kind: 'preview', file: item.file });
    }

    function reload() {
        router.reload({ only: ['files', 'folders', 'breadcrumbs', 'folder', 'title', 'storage'] });
    }

    function setTask(id: string, patch: Partial<UploadTask>) {
        setTasks((previous) => previous.map((task) => (task.id === id ? { ...task, ...patch } : task)));
    }

    const pumpQueue = useCallback(() => {
        while (runningRef.current < 3 && queueRef.current.length > 0) {
            const task = queueRef.current.shift();
            if (task === undefined) {
                return;
            }
            runningRef.current += 1;
            setTask(task.id, { status: 'uploading' });
            void uploadFile(task, {
                onProgress: (id, progress) => setTask(id, { progress }),
                onDone: (id) => {
                    setTask(id, { status: 'done', progress: 100 });
                    runningRef.current -= 1;
                    reload();
                    pumpQueue();
                },
                onError: (id, message) => {
                    setTask(id, { status: 'error', error: message });
                    runningRef.current -= 1;
                    pumpQueue();
                },
            });
        }
    }, []);

    const startUploads = useCallback(
        (picked: File[]) => {
            if (!isOwner || picked.length === 0) {
                return;
            }
            const created = picked.map((file) => createUpload(file, folder?.id ?? null));
            setTasks((previous) => [...created, ...previous]);
            queueRef.current = [...queueRef.current, ...created];
            pumpQueue();
        },
        [folder?.id, isOwner, pumpQueue],
    );

    useEffect(() => {
        function onKey(event: KeyboardEvent) {
            const target = event.target as HTMLElement | null;
            if (
                target !== null &&
                (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable)
            ) {
                return;
            }

            if (dialog !== null) {
                return;
            }

            if (event.key === 'Escape') {
                setSelected(null);

                return;
            }

            if (event.key === 'F2' && selectedItem !== null) {
                event.preventDefault();
                setDialog({ kind: 'rename', target: toTarget(selectedItem) });

                return;
            }

            if ((event.key === 'Delete' || event.key === 'Backspace') && selectedItem !== null) {
                event.preventDefault();
                setDialog({ kind: 'delete', target: toTarget(selectedItem) });

                return;
            }

            if (event.altKey && event.key === 'ArrowUp') {
                event.preventDefault();
                const parent = breadcrumbs.length > 1 ? breadcrumbs[breadcrumbs.length - 2] : null;
                router.get(parent === null ? '/drive' : `/drive/${parent.id}`);
            }
        }
        document.addEventListener('keydown', onKey);

        return () => document.removeEventListener('keydown', onKey);
    }, [breadcrumbs, dialog, selected, selectedItem]);

    function toTarget(item: DriveItem): DriveTarget {
        return item.kind === 'file' ? { kind: 'file', file: item.file } : { kind: 'folder', folder: item.folder };
    }

    const menuItems: MenuItem[] =
        menu === null
            ? []
            : actionMenuItems(
                  menu.item,
                  {
                      onOpen: (item) => open(item),
                      onPreview: (item) => {
                          if (item.kind === 'file') {
                              setDialog({ kind: 'preview', file: item.file });
                          }
                      },
                      onRename: (item) => setDialog({ kind: 'rename', target: toTarget(item) }),
                      onMove: (item) => setDialog({ kind: 'move', target: toTarget(item) }),
                      onShare: (item) => setDialog({ kind: 'share', target: toTarget(item) }),
                      onDownload: (item) => {
                          if (item.kind === 'file') {
                              window.open(`/files/${item.file.id}`, '_self');
                          }
                      },
                      onDelete: (item) => setDialog({ kind: 'delete', target: toTarget(item) }),
                  },
                  { owner: menu !== null && ownsItem(menu.item) },
              );

    const currentPage = files.current_page;
    const previewPrev = dialog?.kind === 'preview' ? previousFile(dialog.file, files.data) : null;
    const previewNext = dialog?.kind === 'preview' ? nextFile(dialog.file, files.data) : null;

    return (
        <>
            <Head title={title} />
            <AppShell
                current="drive"
                breadcrumbs={breadcrumbs}
                title={title}
                view={view}
                onViewChange={changeView}
                onUpload={isOwner ? () => inputRef.current?.click() : undefined}
                onNewFolder={isOwner ? () => setDialog({ kind: 'new-folder' }) : undefined}
            >
                <div
                    className="relative flex min-h-full flex-col gap-7"
                    onDragOver={(event) => {
                        if (isOwner && event.dataTransfer.types.includes('Files')) {
                            event.preventDefault();
                            setDragging(true);
                        }
                    }}
                    onDragLeave={(event) => {
                        if (
                            event.currentTarget === event.target ||
                            !event.currentTarget.contains(event.relatedTarget as Node)
                        ) {
                            setDragging(false);
                        }
                    }}
                    onDrop={(event) => {
                        event.preventDefault();
                        setDragging(false);
                        if (isOwner) {
                            startUploads(Array.from(event.dataTransfer.files));
                        }
                    }}
                >
                    <input
                        ref={inputRef}
                        type="file"
                        multiple
                        className="hidden"
                        aria-hidden="true"
                        tabIndex={-1}
                        onChange={(event) => {
                            startUploads(Array.from(event.target.files ?? []));
                            event.target.value = '';
                        }}
                    />

                    <div>
                        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                            <h1 className="vd-title">{rootName}</h1>
                            <p className="vd-caption vd-nums">
                                {folders.total} {folders.total === 1 ? 'folder' : 'folders'} · {files.total}{' '}
                                {files.total === 1 ? 'file' : 'files'}
                            </p>
                        </div>
                    </div>

                    {items.length === 0 ? (
                        <EmptyState
                            icon="folder"
                            title={folder === null ? 'Your drive is empty' : 'This folder is empty'}
                            description={
                                !isOwner
                                    ? 'Nothing has been added to this folder yet.'
                                    : folder === null
                                      ? 'Upload files or create a folder to get started.'
                                      : 'Upload files into this folder to get started.'
                            }
                        >
                            {isOwner ? (
                                <>
                                    <Button onClick={() => inputRef.current?.click()} icon="upload">
                                        Upload files
                                    </Button>
                                    <Button
                                        variant="secondary"
                                        onClick={() => setDialog({ kind: 'new-folder' })}
                                        icon="folder-plus"
                                    >
                                        New folder
                                    </Button>
                                </>
                            ) : null}
                        </EmptyState>
                    ) : (
                        <div className="flex flex-col gap-7">
                            {folders.data.length > 0 ? (
                                <section aria-label="Folders">
                                    <SectionHeader title="Folders" />
                                    {view === 'grid' ? (
                                        <div className="vd-grid">
                                            {folders.data.map((entry) => {
                                                const item: DriveItem = { kind: 'folder', folder: entry };

                                                return (
                                                    <GridCard
                                                        key={itemKey(item)}
                                                        item={item}
                                                        selected={selected === itemKey(item)}
                                                        onOpen={() => open(item)}
                                                        onSelect={() => setSelected(itemKey(item))}
                                                        onMenu={(target, event) => {
                                                            setSelected(itemKey(target));
                                                            setMenu({
                                                                x: event.clientX,
                                                                y: event.clientY,
                                                                item: target,
                                                            });
                                                        }}
                                                    />
                                                );
                                            })}
                                        </div>
                                    ) : (
                                        <div className="vd-list">
                                            <ListHead showLocation />
                                            {folders.data.map((entry) => {
                                                const item: DriveItem = { kind: 'folder', folder: entry };

                                                return (
                                                    <ListRow
                                                        key={itemKey(item)}
                                                        item={item}
                                                        selected={selected === itemKey(item)}
                                                        onOpen={() => open(item)}
                                                        onSelect={() => setSelected(itemKey(item))}
                                                        location={location}
                                                        onMenu={(target, event) => {
                                                            setSelected(itemKey(target));
                                                            setMenu({
                                                                x: event.clientX,
                                                                y: event.clientY,
                                                                item: target,
                                                            });
                                                        }}
                                                    />
                                                );
                                            })}
                                        </div>
                                    )}
                                </section>
                            ) : null}

                            {files.data.length > 0 ? (
                                <section aria-label="Files">
                                    <SectionHeader title="Files">
                                        <label className="vd-sort">
                                            <select
                                                className="vd-sort-select"
                                                aria-label="Sort files"
                                                value={new URL(window.location.href).searchParams.get('sort') ?? 'name'}
                                                onChange={(event) => {
                                                    const params = new URLSearchParams(window.location.search);
                                                    if (event.target.value === 'recent') {
                                                        params.set('sort', 'recent');
                                                    } else {
                                                        params.delete('sort');
                                                    }
                                                    const query = params.toString();
                                                    router.get(
                                                        `${window.location.pathname}${query === '' ? '' : `?${query}`}`,
                                                        {},
                                                        { preserveState: true },
                                                    );
                                                }}
                                            >
                                                <option value="name">Name</option>
                                                <option value="recent">Last modified</option>
                                            </select>
                                            <Icon name="chevron-down" size={15} />
                                        </label>
                                    </SectionHeader>
                                    {view === 'grid' ? (
                                        <div className="vd-grid">
                                            {files.data.map((entry) => {
                                                const item: DriveItem = { kind: 'file', file: entry };

                                                return (
                                                    <GridCard
                                                        key={itemKey(item)}
                                                        item={item}
                                                        selected={selected === itemKey(item)}
                                                        onOpen={() => open(item)}
                                                        onSelect={() => setSelected(itemKey(item))}
                                                        onMenu={(target, event) => {
                                                            setSelected(itemKey(target));
                                                            setMenu({
                                                                x: event.clientX,
                                                                y: event.clientY,
                                                                item: target,
                                                            });
                                                        }}
                                                    />
                                                );
                                            })}
                                        </div>
                                    ) : (
                                        <div className="vd-list">
                                            <ListHead showLocation />
                                            {files.data.map((entry) => {
                                                const item: DriveItem = { kind: 'file', file: entry };

                                                return (
                                                    <ListRow
                                                        key={itemKey(item)}
                                                        item={item}
                                                        selected={selected === itemKey(item)}
                                                        onOpen={() => open(item)}
                                                        onSelect={() => setSelected(itemKey(item))}
                                                        location={location}
                                                        onMenu={(target, event) => {
                                                            setSelected(itemKey(target));
                                                            setMenu({
                                                                x: event.clientX,
                                                                y: event.clientY,
                                                                item: target,
                                                            });
                                                        }}
                                                    />
                                                );
                                            })}
                                        </div>
                                    )}
                                    <Pagination
                                        page={currentPage}
                                        lastPage={files.last_page ?? 1}
                                        nextUrl={files.next_page_url}
                                        prevUrl={files.prev_page_url}
                                        onPage={(page) => {
                                            const params = new URLSearchParams(window.location.search);
                                            if (page <= 1) {
                                                params.delete('page');
                                            } else {
                                                params.set('page', String(page));
                                            }
                                            const query = params.toString();
                                            router.get(
                                                `${window.location.pathname}${query === '' ? '' : `?${query}`}`,
                                                {},
                                                { preserveState: true },
                                            );
                                        }}
                                    />
                                </section>
                            ) : null}

                            {files.total !== 0 && files.data.length === 0 && currentPage > 1 ? (
                                <div className="vd-empty">
                                    <p className="vd-body">No files on this page.</p>
                                    <Button variant="secondary" onClick={() => router.get('/drive')}>
                                        Back to page one
                                    </Button>
                                </div>
                            ) : null}
                        </div>
                    )}

                    {dragging && isOwner ? (
                        <div className="vd-dropzone" aria-hidden="true">
                            <span className="vd-dropzone-icon">
                                <Icon name="cloud-upload" size={30} />
                            </span>
                            <p className="vd-body font-medium">Drop to upload to {rootName}</p>
                            <p className="vd-caption">Files up to 50 MB each</p>
                        </div>
                    ) : null}
                </div>

                <UploadQueue
                    tasks={tasks}
                    onRetry={(task) => {
                        const retried: UploadTask = { ...task, status: 'queued', progress: 0, error: null };
                        setTask(task.id, { status: 'queued', progress: 0, error: null });
                        queueRef.current = [...queueRef.current, retried];
                        pumpQueue();
                    }}
                    onDismiss={(id) => setTasks((previous) => previous.filter((task) => task.id !== id))}
                    onClose={() => {
                        setTasks([]);
                        toast('Uploads cleared');
                    }}
                />

                <ContextMenu
                    state={menu === null ? null : { x: menu.x, y: menu.y, items: menuItems }}
                    onClose={() => setMenu(null)}
                />

                {dialog?.kind === 'new-folder' ? (
                    <NewFolderDialog parentId={folder?.id ?? null} onClose={() => setDialog(null)} />
                ) : null}
                {dialog?.kind === 'rename' ? (
                    <RenameDialog target={dialog.target} onClose={() => setDialog(null)} />
                ) : null}
                {dialog?.kind === 'move' ? <MoveDialog target={dialog.target} onClose={() => setDialog(null)} /> : null}
                {dialog?.kind === 'delete' ? (
                    <DeleteDialog target={dialog.target} onClose={() => setDialog(null)} />
                ) : null}
                {dialog?.kind === 'share' ? (
                    <ShareDialog target={dialog.target} onClose={() => setDialog(null)} />
                ) : null}
                {dialog?.kind === 'preview' ? (
                    <PreviewModal
                        file={dialog.file}
                        onClose={() => setDialog(null)}
                        onPrevious={
                            previewPrev === null ? undefined : () => setDialog({ kind: 'preview', file: previewPrev })
                        }
                        onNext={
                            previewNext === null ? undefined : () => setDialog({ kind: 'preview', file: previewNext })
                        }
                    />
                ) : null}
            </AppShell>
        </>
    );
}

function previousFile(current: FileItem, files: FileItem[]) {
    const index = files.findIndex((file) => file.id === current.id);

    return index > 0 ? files[index - 1] : null;
}

function nextFile(current: FileItem, files: FileItem[]) {
    const index = files.findIndex((file) => file.id === current.id);

    return index >= 0 && index < files.length - 1 ? files[index + 1] : null;
}

export default function Index(props: FolderPageProps) {
    return (
        <ToastProvider>
            <DrivePage {...props} />
        </ToastProvider>
    );
}
