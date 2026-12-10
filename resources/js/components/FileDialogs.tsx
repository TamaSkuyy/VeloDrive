import { useEffect, useMemo, useState } from 'react';
import { router } from '@inertiajs/react';
import type { FileItem, FolderItem, Paginator } from '../types';
import { Icon } from './Icons';
import { Button, Field, TextInput } from './ui';
import { ConfirmDialog, Dialog } from './Dialog';
import { useToast } from './Toast';
import { RequestError, request } from '../lib/api';

function refreshDrive() {
    router.reload({
        only: ['files', 'folders', 'breadcrumbs', 'folder', 'title', 'storage'],
    });
}

function errorMessage(cause: unknown, field: string, fallback: string) {
    if (cause instanceof RequestError) {
        return cause.errors?.[field] ?? cause.message;
    }

    return fallback;
}

export type DriveTarget = { kind: 'file'; file: FileItem } | { kind: 'folder'; folder: FolderItem };

function targetName(target: DriveTarget) {
    return target.kind === 'file' ? target.file.original_name : target.folder.name;
}

interface NewFolderDialogProps {
    parentId: number | null;
    onClose: () => void;
}

export function NewFolderDialog({ parentId, onClose }: NewFolderDialogProps) {
    const [name, setName] = useState('');
    const [error, setError] = useState<string | null>(null);
    const [pending, setPending] = useState(false);

    async function submit() {
        if (name.trim() === '') {
            setError('Enter a folder name.');

            return;
        }

        setPending(true);
        try {
            await request('POST', '/folders', { name: name.trim(), parent_id: parentId });
            refreshDrive();
            onClose();
        } catch (cause) {
            setError(errorMessage(cause, 'name', 'The folder could not be created.'));
        } finally {
            setPending(false);
        }
    }

    return (
        <Dialog
            title="New folder"
            onClose={onClose}
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button onClick={submit} disabled={pending} icon="folder-plus">
                        {pending ? 'Creating…' : 'Create folder'}
                    </Button>
                </>
            }
        >
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    void submit();
                }}
            >
                <Field label="Name" error={error ?? undefined} hint="You can rename it later.">
                    {(id) => (
                        <TextInput
                            id={id}
                            value={name}
                            autoFocus
                            invalid={error !== null}
                            onChange={(event) => {
                                setName(event.target.value);
                                setError(null);
                            }}
                            placeholder="Untitled folder"
                        />
                    )}
                </Field>
            </form>
        </Dialog>
    );
}

interface RenameDialogProps {
    target: DriveTarget;
    onClose: () => void;
}

export function RenameDialog({ target, onClose }: RenameDialogProps) {
    const initial = targetName(target);
    const [name, setName] = useState(initial);
    const [error, setError] = useState<string | null>(null);
    const [pending, setPending] = useState(false);

    async function submit() {
        const value = name.trim();
        if (value === '') {
            setError('Enter a name.');

            return;
        }
        if (value === initial) {
            onClose();

            return;
        }

        setPending(true);
        const url = target.kind === 'file' ? `/files/${target.file.id}` : `/folders/${target.folder.id}`;
        const body = target.kind === 'file' ? { original_name: value } : { name: value };

        try {
            await request('PATCH', url, body);
            refreshDrive();
            onClose();
        } catch (cause) {
            setError(
                errorMessage(cause, target.kind === 'file' ? 'original_name' : 'name', 'The name could not be saved.'),
            );
        } finally {
            setPending(false);
        }
    }

    return (
        <Dialog
            title={target.kind === 'file' ? 'Rename file' : 'Rename folder'}
            onClose={onClose}
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button onClick={submit} disabled={pending}>
                        {pending ? 'Saving…' : 'Save'}
                    </Button>
                </>
            }
        >
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    void submit();
                }}
            >
                <Field label="Name" error={error ?? undefined}>
                    {(id) => (
                        <TextInput
                            id={id}
                            value={name}
                            autoFocus
                            invalid={error !== null}
                            onFocus={(event) => event.currentTarget.select()}
                            onChange={(event) => {
                                setName(event.target.value);
                                setError(null);
                            }}
                        />
                    )}
                </Field>
            </form>
        </Dialog>
    );
}

interface MoveDialogProps {
    target: DriveTarget;
    onClose: () => void;
}

interface TreeOption {
    id: number;
    name: string;
    depth: number;
}

function collectSubtree(folders: FolderItem[], rootId: number) {
    const excluded = new Set<number>([rootId]);
    let changed = true;

    while (changed) {
        changed = false;
        for (const folder of folders) {
            if (folder.parent_id !== null && excluded.has(folder.parent_id) && !excluded.has(folder.id)) {
                excluded.add(folder.id);
                changed = true;
            }
        }
    }

    return excluded;
}

function buildTree(folders: FolderItem[]): TreeOption[] {
    const byParent = new Map<number | null, FolderItem[]>();
    for (const folder of folders) {
        const siblings = byParent.get(folder.parent_id) ?? [];
        siblings.push(folder);
        byParent.set(folder.parent_id, siblings);
    }

    const result: TreeOption[] = [];
    function walk(parentId: number | null, depth: number) {
        const children = [...(byParent.get(parentId) ?? [])].sort((a, b) =>
            a.name.localeCompare(b.name, undefined, { sensitivity: 'base' }),
        );
        for (const child of children) {
            result.push({ id: child.id, name: child.name, depth });
            walk(child.id, depth + 1);
        }
    }
    walk(null, 0);

    return result;
}

export function MoveDialog({ target, onClose }: MoveDialogProps) {
    const [folders, setFolders] = useState<FolderItem[] | null>(null);
    const [selected, setSelected] = useState<number | null>(
        target.kind === 'file' ? target.file.folder_id : target.folder.parent_id,
    );
    const [error, setError] = useState<string | null>(null);
    const [pending, setPending] = useState(false);

    useEffect(() => {
        let cancelled = false;
        async function load() {
            const all: FolderItem[] = [];
            let page = 1;
            let next: string | null = '/folders?all=true';

            while (next !== null && page <= 20) {
                const result: Paginator<FolderItem> = await request('GET', next);
                all.push(...result.data);
                next = result.next_page_url;
                page += 1;
            }

            if (!cancelled) {
                setFolders(all);
            }
        }
        load().catch(() => {
            if (!cancelled) {
                setError('Folders could not be loaded.');
                setFolders([]);
            }
        });

        return () => {
            cancelled = true;
        };
    }, []);

    const options = useMemo(() => {
        if (folders === null) {
            return [];
        }
        const excluded = target.kind === 'folder' ? collectSubtree(folders, target.folder.id) : new Set<number>();

        return buildTree(folders).filter((option) => !excluded.has(option.id));
    }, [folders, target]);

    async function submit() {
        setPending(true);
        const url = target.kind === 'file' ? `/files/${target.file.id}` : `/folders/${target.folder.id}`;
        const body = target.kind === 'file' ? { folder_id: selected } : { parent_id: selected };

        try {
            await request('PATCH', url, body);
            refreshDrive();
            onClose();
        } catch (cause) {
            setError(
                errorMessage(cause, target.kind === 'file' ? 'folder_id' : 'parent_id', 'The item could not be moved.'),
            );
        } finally {
            setPending(false);
        }
    }

    return (
        <Dialog
            title={`Move “${targetName(target)}”`}
            description="Choose a destination folder."
            onClose={onClose}
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button onClick={submit} disabled={pending || folders === null}>
                        {pending ? 'Moving…' : 'Move here'}
                    </Button>
                </>
            }
        >
            <div className="vd-move-tree" role="listbox" aria-label="Destination folder">
                <button
                    type="button"
                    role="option"
                    aria-selected={selected === null}
                    className={`vd-move-row ${selected === null ? 'is-selected' : ''}`}
                    onClick={() => {
                        setSelected(null);
                        setError(null);
                    }}
                >
                    <Icon name="folder" size={17} />
                    My Drive
                </button>
                {folders === null ? (
                    <p className="vd-caption px-2 py-3">Loading folders…</p>
                ) : (
                    options.map((option) => (
                        <button
                            key={option.id}
                            type="button"
                            role="option"
                            aria-selected={selected === option.id}
                            className={`vd-move-row ${selected === option.id ? 'is-selected' : ''}`}
                            style={{ paddingLeft: 14 + option.depth * 18 }}
                            onClick={() => {
                                setSelected(option.id);
                                setError(null);
                            }}
                        >
                            <Icon name="folder" size={17} />
                            <span className="truncate">{option.name}</span>
                        </button>
                    ))
                )}
            </div>
            {error ? (
                <p className="vd-field-error mt-2" role="alert">
                    {error}
                </p>
            ) : null}
        </Dialog>
    );
}

interface DeleteDialogProps {
    target: DriveTarget;
    onClose: () => void;
}

export function DeleteDialog({ target, onClose }: DeleteDialogProps) {
    const [pending, setPending] = useState(false);
    const { toast } = useToast();

    async function submit() {
        setPending(true);
        const url = target.kind === 'file' ? `/files/${target.file.id}` : `/folders/${target.folder.id}`;

        try {
            await request('DELETE', url);
            refreshDrive();
            onClose();
        } catch {
            toast('The item could not be deleted.');
        } finally {
            setPending(false);
        }
    }

    return (
        <ConfirmDialog
            title={`Delete “${targetName(target)}”?`}
            description={
                target.kind === 'folder'
                    ? 'Everything inside this folder will be permanently deleted. This can’t be undone.'
                    : 'This file will be permanently deleted. This can’t be undone.'
            }
            confirmLabel={target.kind === 'folder' ? 'Delete folder' : 'Delete file'}
            danger
            pending={pending}
            onConfirm={submit}
            onClose={onClose}
        />
    );
}
