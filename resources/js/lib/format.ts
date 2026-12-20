import type { IconName } from '../components/Icons';
import type { FileItem, FileKind } from '../types';

const byteUnits = ['B', 'KB', 'MB', 'GB', 'TB'];

export function formatBytes(bytes: number): string {
    if (!Number.isFinite(bytes) || bytes <= 0) {
        return '0 B';
    }

    let value = bytes;
    let unit = 0;
    while (value >= 1024 && unit < byteUnits.length - 1) {
        value /= 1024;
        unit += 1;
    }

    const rounded = value >= 100 || unit === 0 ? Math.round(value) : Math.round(value * 10) / 10;

    return `${rounded} ${byteUnits[unit]}`;
}

function startOfDay(date: Date): number {
    return new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
}

export function formatModified(iso: string, now = new Date()): string {
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) {
        return '';
    }

    const days = Math.round((startOfDay(now) - startOfDay(date)) / 86_400_000);
    const time = date.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit', hour12: false });

    if (days === 0) {
        return `Today, ${time}`;
    }
    if (days === 1) {
        return 'Yesterday';
    }
    if (days > 1 && days < 7) {
        return `${days} days ago`;
    }

    return date.toLocaleDateString(undefined, {
        month: 'short',
        day: 'numeric',
        year: date.getFullYear() === now.getFullYear() ? undefined : 'numeric',
    });
}

export function formatExpiry(iso: string | null): string {
    if (!iso) {
        return 'Link never expires.';
    }

    const date = new Date(iso);
    const days = Math.ceil((date.getTime() - Date.now()) / 86_400_000);
    if (days <= 0) {
        return 'This link has expired.';
    }
    if (days === 1) {
        return 'This link expires in 1 day.';
    }

    return `This link expires in ${days} days.`;
}

export function formatShareExpiry(iso: string | null): string {
    if (!iso) {
        return 'Never';
    }

    const days = Math.ceil((new Date(iso).getTime() - Date.now()) / 86_400_000);
    if (days <= 0) {
        return 'Expired';
    }
    if (days === 1) {
        return 'Expires in 1 day';
    }

    return `Expires in ${days} days`;
}

const extensionLabels: Record<string, string> = {
    jpg: 'JPG',
    jpeg: 'JPEG',
    png: 'PNG',
    gif: 'GIF',
    webp: 'WebP',
    bmp: 'BMP',
    pdf: 'PDF',
    txt: 'Text',
    csv: 'CSV',
    md: 'Markdown',
    json: 'JSON',
    doc: 'Word',
    docx: 'Word',
    xls: 'Excel',
    xlsx: 'Excel',
    ppt: 'PowerPoint',
    pptx: 'PowerPoint',
    zip: 'ZIP',
    mp3: 'MP3',
    mp4: 'MP4',
};

export function extensionOf(name: string): string {
    const index = name.lastIndexOf('.');

    return index === -1 ? '' : name.slice(index + 1).toLowerCase();
}

export function fileKind(name: string, mime: string): FileKind {
    const extension = extensionOf(name);

    if (mime.startsWith('image/')) {
        return { key: 'image', label: extensionLabels[extension] ?? 'Image' };
    }
    if (mime.startsWith('video/')) {
        return { key: 'video', label: extensionLabels[extension] ?? 'Video' };
    }
    if (mime.startsWith('audio/')) {
        return { key: 'audio', label: extensionLabels[extension] ?? 'Audio' };
    }
    if (mime === 'application/pdf') {
        return { key: 'pdf', label: 'PDF' };
    }
    if (extension === 'zip') {
        return { key: 'archive', label: 'ZIP' };
    }
    if (mime.startsWith('text/') || ['md', 'csv', 'json'].includes(extension)) {
        return { key: 'text', label: extensionLabels[extension] ?? 'Text' };
    }

    return { key: 'file', label: extensionLabels[extension] ?? 'File' };
}

export function describeFile(file: FileItem): string {
    return `${fileKind(file.original_name, file.mime_type).label} · ${formatBytes(file.size)}`;
}

export function iconForKind(kind: FileKind['key']): IconName {
    switch (kind) {
        case 'image':
            return 'photo';
        case 'video':
            return 'film';
        case 'audio':
            return 'music';
        case 'pdf':
            return 'document';
        case 'text':
            return 'document-text';
        case 'archive':
            return 'archive';
        default:
            return 'document';
    }
}

export function fileIconName(file: FileItem): IconName {
    return iconForKind(fileKind(file.original_name, file.mime_type).key);
}

export function tintFor(name: string, mime: string): string {
    const kind = mime === '' ? 'folder' : fileKind(name, mime).key;

    return `var(--vd-tint-${kind})`;
}

export function tintBackgroundFor(name: string, mime: string): string {
    const kind = mime === '' ? 'folder' : fileKind(name, mime).key;

    return `var(--vd-tint-${kind}-bg)`;
}

export function initials(name: string): string {
    const parts = name.trim().split(/\s+/).slice(0, 2);
    if (parts.length === 0 || parts[0] === '') {
        return '?';
    }

    return parts.map((part) => part[0]?.toUpperCase() ?? '').join('');
}

export function groupByDay<T>(items: T[], modified: (item: T) => string): { label: string; items: T[] }[] {
    const now = new Date();
    const groups: { label: string; items: T[] }[] = [
        { label: 'Today', items: [] },
        { label: 'Yesterday', items: [] },
        { label: 'Earlier', items: [] },
    ];

    for (const item of items) {
        const date = new Date(modified(item));
        const days = Math.round((startOfDay(now) - startOfDay(date)) / 86_400_000);
        if (days <= 0) {
            groups[0].items.push(item);
        } else if (days === 1) {
            groups[1].items.push(item);
        } else {
            groups[2].items.push(item);
        }
    }

    return groups.filter((group) => group.items.length > 0);
}
