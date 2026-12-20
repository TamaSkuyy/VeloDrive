import { useCallback, useEffect, useRef, useState } from 'react';
import { usePage } from '@inertiajs/react';
import type { ShareItem, SharedPageProps } from '../types';
import { Icon } from './Icons';
import { Avatar, Button, Field, TextInput } from './ui';
import { Dialog } from './Dialog';
import { useToast } from './Toast';
import { RequestError, encodeQuery, request } from '../lib/api';
import { formatExpiry } from '../lib/format';
import type { DriveTarget } from './FileDialogs';

interface Person {
    id: number;
    name: string;
    email: string;
}

interface ShareDialogProps {
    target: DriveTarget;
    onClose: () => void;
}

function targetName(target: DriveTarget) {
    return target.kind === 'file' ? target.file.original_name : target.folder.name;
}

function targetMeta(target: DriveTarget) {
    if (target.kind === 'file') {
        return 'file';
    }

    return 'folder';
}

function matchesTarget(share: ShareItem, target: DriveTarget) {
    return target.kind === 'file' ? share.file_id === target.file.id : share.folder_id === target.folder.id;
}

function PublicLinkField({ url, onCopy }: { url: string; onCopy: () => void }) {
    return (
        <div className="flex gap-2">
            <TextInput readOnly value={url} onFocus={(event) => event.currentTarget.select()} aria-label="Share link" />
            <Button variant="secondary" icon="link" onClick={onCopy}>
                Copy
            </Button>
        </div>
    );
}

export function ShareDialog({ target, onClose }: ShareDialogProps) {
    const { auth } = usePage<SharedPageProps>().props;
    const { toast } = useToast();
    const [tab, setTab] = useState<'people' | 'link'>('people');
    const [shares, setShares] = useState<ShareItem[] | null>(null);
    const [query, setQuery] = useState('');
    const [people, setPeople] = useState<Person[]>([]);
    const [grantee, setGrantee] = useState<Person | null>(null);
    const [role, setRole] = useState<'viewer' | 'editor'>('viewer');
    const [expiry, setExpiry] = useState<'never' | '7' | '30'>('never');
    const [error, setError] = useState<string | null>(null);
    const [pending, setPending] = useState(false);
    const searchTimer = useRef<number | null>(null);

    const resource = {
        resource_type: targetMeta(target),
        resource_id: target.kind === 'file' ? target.file.id : target.folder.id,
    };

    const loadShares = useCallback(async () => {
        try {
            const result = await request<{ data: ShareItem[] }>('GET', '/shared?owner=true');
            setShares(result.data.filter((share) => matchesTarget(share, target)));
        } catch {
            setShares([]);
        }
    }, [target]);

    useEffect(() => {
        void loadShares();
    }, [loadShares]);

    useEffect(() => {
        if (searchTimer.current !== null) {
            window.clearTimeout(searchTimer.current);
        }
        const trimmed = query.trim();
        if (trimmed === '') {
            setPeople([]);

            return;
        }

        searchTimer.current = window.setTimeout(() => {
            request<Person[]>('GET', `/users${encodeQuery({ q: trimmed })}`)
                .then((result) => setPeople(result))
                .catch(() => setPeople([]));
        }, 200);

        return () => {
            if (searchTimer.current !== null) {
                window.clearTimeout(searchTimer.current);
            }
        };
    }, [query]);

    const linkShare = shares?.find((share) => share.grantee_id === null);
    const linkUrl = linkShare?.token ? `${window.location.origin}/shared/${linkShare.token}` : null;

    async function addShare() {
        if (grantee === null) {
            setError('Choose someone to share with.');

            return;
        }

        setPending(true);
        setError(null);
        try {
            await request('POST', '/shares', { ...resource, grantee_id: grantee.id, role, expires_at: null });
            setGrantee(null);
            setQuery('');
            setPeople([]);
            await loadShares();
            toast(`Shared with ${grantee.name}`);
        } catch (cause) {
            if (cause instanceof RequestError) {
                const errors = cause.errors ?? {};
                setError(errors.grantee_id ?? errors.resource_id ?? cause.message);
            } else {
                setError('The share could not be created.');
            }
        } finally {
            setPending(false);
        }
    }

    async function createLink() {
        setPending(true);
        setError(null);
        try {
            const days = expiry === 'never' ? null : Number(expiry);
            const expiresAt = days === null ? null : new Date(Date.now() + days * 24 * 60 * 60 * 1000).toISOString();
            await request('POST', '/shares', { ...resource, grantee_id: null, role: 'viewer', expires_at: expiresAt });
            await loadShares();
            toast('Link created');
        } catch (cause) {
            if (cause instanceof RequestError) {
                setError(cause.errors?.expires_at ?? cause.errors?.role ?? cause.errors?.resource_id ?? cause.message);
            } else {
                setError('The link could not be created.');
            }
        } finally {
            setPending(false);
        }
    }

    async function copyLink(url: string) {
        try {
            await navigator.clipboard.writeText(url);
            toast('Link copied');
        } catch {
            toast('Copy the link from the field');
        }
    }

    async function removeShare(share: ShareItem) {
        try {
            await request('DELETE', `/shares/${share.id}`);
            await loadShares();
            toast('Access removed');
        } catch {
            toast('The share could not be removed');
        }
    }

    const granteePeople = (shares ?? []).filter((share) => share.grantee !== undefined && share.grantee !== null);

    return (
        <Dialog
            title={`Share “${targetName(target)}”`}
            description="People with access can view or edit this item."
            onClose={onClose}
            footer={
                <Button variant="secondary" onClick={onClose}>
                    Done
                </Button>
            }
        >
            <div className="vd-tabs" role="tablist" aria-label="Share options">
                <button
                    type="button"
                    role="tab"
                    id="share-tab-people"
                    aria-selected={tab === 'people'}
                    aria-controls="share-panel-people"
                    tabIndex={tab === 'people' ? 0 : -1}
                    className={`vd-tab ${tab === 'people' ? 'is-active' : ''}`}
                    onClick={() => setTab('people')}
                    onKeyDown={(event) => {
                        if (event.key === 'ArrowRight' || event.key === 'ArrowLeft') {
                            event.preventDefault();
                            const next = tab === 'people' ? 'link' : 'people';
                            setTab(next);
                            requestAnimationFrame(() => document.getElementById(`share-tab-${next}`)?.focus());
                        }
                    }}
                >
                    People
                </button>
                <button
                    type="button"
                    role="tab"
                    id="share-tab-link"
                    aria-selected={tab === 'link'}
                    aria-controls="share-panel-link"
                    tabIndex={tab === 'link' ? 0 : -1}
                    className={`vd-tab ${tab === 'link' ? 'is-active' : ''}`}
                    onClick={() => setTab('link')}
                    onKeyDown={(event) => {
                        if (event.key === 'ArrowRight' || event.key === 'ArrowLeft') {
                            event.preventDefault();
                            const next = tab === 'link' ? 'people' : 'link';
                            setTab(next);
                            requestAnimationFrame(() => document.getElementById(`share-tab-${next}`)?.focus());
                        }
                    }}
                >
                    Link
                </button>
            </div>

            {tab === 'people' ? (
                <div role="tabpanel" id="share-panel-people" aria-labelledby="share-tab-people">
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
                        <div className="min-w-0 flex-1">
                            <Field label="Add people by email">
                                {(id) => (
                                    <div className="relative">
                                        <TextInput
                                            id={id}
                                            value={grantee !== null ? grantee.email : query}
                                            placeholder="Search your users by name or email"
                                            autoComplete="off"
                                            onChange={(event) => {
                                                setGrantee(null);
                                                setQuery(event.target.value);
                                                setError(null);
                                            }}
                                        />
                                    </div>
                                )}
                            </Field>
                        </div>
                        <div className="flex items-end gap-2">
                            <label className="vd-field">
                                <span className="vd-label">Role</span>
                                <select
                                    className="vd-input"
                                    value={role}
                                    onChange={(event) => setRole(event.target.value === 'editor' ? 'editor' : 'viewer')}
                                >
                                    <option value="viewer">Viewer</option>
                                    <option value="editor">Editor</option>
                                </select>
                            </label>
                            <Button onClick={addShare} disabled={pending || grantee === null}>
                                Share
                            </Button>
                        </div>
                    </div>

                    {people.length > 0 && grantee === null ? (
                        <div className="vd-people-list mt-2" aria-label="People results">
                            {people.map((person) => (
                                <button
                                    key={person.id}
                                    type="button"
                                    className="vd-menu-item"
                                    onClick={() => {
                                        setGrantee(person);
                                        setPeople([]);
                                    }}
                                >
                                    <Avatar name={person.name} size={24} />
                                    <span className="min-w-0 flex-1">
                                        <span className="vd-body block truncate">{person.name}</span>
                                        <span className="vd-caption block truncate">{person.email}</span>
                                    </span>
                                </button>
                            ))}
                        </div>
                    ) : null}

                    {error ? (
                        <p className="vd-field-error mt-2" role="alert">
                            {error}
                        </p>
                    ) : null}

                    <div className="mt-5">
                        <div className="vd-share-row">
                            <Avatar name={auth.user?.name ?? 'You'} size={36} />
                            <span className="min-w-0 flex-1">
                                <span className="vd-body block truncate font-medium">{auth.user?.name} (you)</span>
                                <span className="vd-caption block truncate">{auth.user?.email}</span>
                            </span>
                            <span className="vd-caption">Owner</span>
                        </div>

                        {shares === null ? (
                            <p className="vd-caption py-3">Loading people…</p>
                        ) : granteePeople.length === 0 ? (
                            <p className="vd-caption py-3">Not shared with anyone yet.</p>
                        ) : (
                            granteePeople.map((share) => (
                                <div key={share.id} className="vd-share-row">
                                    <Avatar name={share.grantee?.name ?? 'Guest'} size={36} />
                                    <span className="min-w-0 flex-1">
                                        <span className="vd-body block truncate font-medium">
                                            {share.grantee?.name}
                                        </span>
                                        <span className="vd-caption block truncate">{share.grantee?.email}</span>
                                    </span>
                                    <span className="vd-caption">{share.role === 'editor' ? 'Editor' : 'Viewer'}</span>
                                    <button
                                        type="button"
                                        className="vd-icon-btn vd-icon-btn-sm"
                                        aria-label={`Remove access for ${share.grantee?.name}`}
                                        onClick={() => removeShare(share)}
                                    >
                                        <Icon name="x" size={16} />
                                    </button>
                                </div>
                            ))
                        )}
                    </div>
                </div>
            ) : (
                <div role="tabpanel" id="share-panel-link" aria-labelledby="share-tab-link">
                    {linkUrl !== null ? (
                        <div className="flex flex-col gap-3">
                            <PublicLinkField url={linkUrl} onCopy={() => copyLink(linkUrl)} />
                            <p className="vd-caption">
                                Anyone with the link can view this {targetMeta(target)}.{' '}
                                {linkShare?.expires_at ? formatExpiry(linkShare.expires_at) : ''}
                            </p>
                        </div>
                    ) : (
                        <div className="flex flex-col gap-3">
                            <p className="vd-body">Create a link anyone can use to view this {targetMeta(target)}.</p>
                            <div className="flex flex-col gap-3 sm:flex-row">
                                <label className="vd-field min-w-0 flex-1">
                                    <span className="vd-label">Link expiry</span>
                                    <select
                                        className="vd-input"
                                        value={expiry}
                                        onChange={(event) => setExpiry(event.target.value as 'never' | '7' | '30')}
                                    >
                                        <option value="never">Never</option>
                                        <option value="7">7 days</option>
                                        <option value="30">30 days</option>
                                    </select>
                                </label>
                            </div>
                            <div>
                                <Button onClick={createLink} disabled={pending} icon="link">
                                    {pending ? 'Creating…' : 'Create link'}
                                </Button>
                            </div>
                        </div>
                    )}
                    {error ? (
                        <p className="vd-field-error mt-2" role="alert">
                            {error}
                        </p>
                    ) : null}
                </div>
            )}
        </Dialog>
    );
}
