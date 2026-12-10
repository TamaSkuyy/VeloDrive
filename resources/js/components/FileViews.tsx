import type { MouseEvent } from 'react';
import type { FileItem, FolderItem } from '../types';
import { Icon } from './Icons';
import { fileIconName, fileKind, formatBytes, formatModified, tintBackgroundFor, tintFor } from '../lib/format';

export type DriveItem = { kind: 'file'; file: FileItem } | { kind: 'folder'; folder: FolderItem };

interface CommonProps {
    item: DriveItem;
    selected: boolean;
    onOpen: (item: DriveItem) => void;
    onSelect: (item: DriveItem) => void;
    onMenu: (item: DriveItem, event: MouseEvent<HTMLElement>) => void;
}

function itemName(item: DriveItem): string {
    return item.kind === 'file' ? item.file.original_name : item.folder.name;
}

function itemTint(item: DriveItem): { color: string; background: string } {
    if (item.kind === 'folder') {
        return { color: 'var(--vd-tint-folder)', background: 'var(--vd-tint-folder-bg)' };
    }

    return {
        color: tintFor(item.file.original_name, item.file.mime_type),
        background: tintBackgroundFor(item.file.original_name, item.file.mime_type),
    };
}

function itemIcon(item: DriveItem): string {
    return item.kind === 'folder' ? 'folder' : fileIconName(item.file);
}

function itemSubtitle(item: DriveItem): string {
    if (item.kind === 'folder') {
        return 'Folder';
    }
    const kind = fileKind(item.file.original_name, item.file.mime_type);

    return `${kind.label} · ${formatBytes(item.file.size)}`;
}

export function GridCard({ item, selected, onOpen, onSelect, onMenu }: CommonProps) {
    const tint = itemTint(item);

    return (
        <div
            className={`vd-card group ${selected ? 'is-selected' : ''}`}
            role="button"
            tabIndex={0}
            aria-label={itemName(item)}
            aria-pressed={selected}
            onClick={() => onSelect(item)}
            onDoubleClick={() => onOpen(item)}
            onKeyDown={(event) => {
                if (event.key === 'Enter' || event.key === ' ') {
                    event.preventDefault();
                    onOpen(item);
                }
            }}
            onContextMenu={(event) => {
                event.preventDefault();
                onMenu(item, event);
            }}
        >
            <div className="vd-card-thumb" style={{ background: tint.background }}>
                <Icon name={itemIcon(item)} size={44} strokeWidth={1.4} style={{ color: tint.color }} />
            </div>
            <button
                type="button"
                className="vd-card-menu"
                aria-label={`Actions for ${itemName(item)}`}
                onClick={(event) => {
                    event.stopPropagation();
                    onMenu(item, event);
                }}
            >
                <Icon name="more" size={16} strokeWidth={2.4} />
            </button>
            <div className="vd-card-meta">
                <span className="vd-card-name">{itemName(item)}</span>
                <span className="vd-card-sub vd-nums">{itemSubtitle(item)}</span>
            </div>
        </div>
    );
}

export function ListHead({ showLocation }: { showLocation: boolean }) {
    return (
        <div className="vd-list-head">
            <span className="vd-micro">Name</span>
            {showLocation ? <span className="vd-micro vd-cell-location">Location</span> : null}
            <span className="vd-micro vd-cell-size">Size</span>
            <span className="vd-micro vd-cell-modified">Modified</span>
            <span className="sr-only">Actions</span>
        </div>
    );
}

interface ListRowProps extends CommonProps {
    location?: string;
}

export function ListRow({ item, selected, location, onOpen, onSelect, onMenu }: ListRowProps) {
    const tint = itemTint(item);
    const size = item.kind === 'folder' ? '—' : formatBytes(item.file.size);
    const modified = item.kind === 'file' ? formatModified(item.file.updated_at) : '—';

    return (
        <div
            className={`vd-row ${selected ? 'is-selected' : ''}`}
            role="button"
            tabIndex={0}
            aria-pressed={selected}
            onClick={() => onSelect(item)}
            onDoubleClick={() => onOpen(item)}
            onKeyDown={(event) => {
                if (event.key === 'Enter' || event.key === ' ') {
                    event.preventDefault();
                    onOpen(item);
                }
            }}
            onContextMenu={(event) => {
                event.preventDefault();
                onMenu(item, event);
            }}
        >
            <div className="vd-row-name">
                <span
                    className="inline-flex h-7 w-7 flex-shrink-0 items-center justify-center rounded-md"
                    style={{ background: tint.background, color: tint.color }}
                >
                    <Icon name={itemIcon(item)} size={17} strokeWidth={1.7} />
                </span>
                <span>{itemName(item)}</span>
            </div>
            {location !== undefined ? <span className="vd-row-cell vd-cell-location">{location}</span> : null}
            <span className="vd-row-cell vd-nums vd-cell-size">{size}</span>
            <span className="vd-row-cell vd-nums vd-cell-modified">{modified}</span>
            <div className="vd-row-actions">
                <button
                    type="button"
                    className="vd-icon-btn vd-icon-btn-sm"
                    aria-label={`Actions for ${itemName(item)}`}
                    onClick={(event) => {
                        event.stopPropagation();
                        onMenu(item, event);
                    }}
                >
                    <Icon name="more" size={16} strokeWidth={2.4} />
                </button>
            </div>
        </div>
    );
}

export function actionMenuItems(
    item: DriveItem,
    handlers: {
        onOpen: (item: DriveItem) => void;
        onPreview: (item: DriveItem) => void;
        onRename: (item: DriveItem) => void;
        onMove: (item: DriveItem) => void;
        onShare: (item: DriveItem) => void;
        onDownload: (item: DriveItem) => void;
        onDelete: (item: DriveItem) => void;
    },
) {
    const isFile = item.kind === 'file';

    return [
        { label: 'Open', icon: 'document', onSelect: () => handlers.onOpen(item) },
        ...(isFile ? [{ label: 'Preview', icon: 'eye', onSelect: () => handlers.onPreview(item) }] : []),
        { label: 'Rename', icon: 'pencil', shortcut: 'F2', onSelect: () => handlers.onRename(item) },
        { label: 'Move…', icon: 'move', onSelect: () => handlers.onMove(item) },
        { label: 'Share…', icon: 'share', onSelect: () => handlers.onShare(item) },
        ...(isFile
            ? [
                  {
                      label: 'Download',
                      icon: 'download',
                      onSelect: () => handlers.onDownload(item),
                  },
              ]
            : []),
        { label: 'Delete', icon: 'trash', danger: true, onSelect: () => handlers.onDelete(item) },
    ];
}
