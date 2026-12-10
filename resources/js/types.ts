export interface User {
    id: number;
    name: string;
    email: string;
}

export interface FolderItem {
    id: number;
    user_id: number;
    parent_id: number | null;
    name: string;
    created_at: string;
    updated_at: string;
}

export interface FileItem {
    id: number;
    folder?: FolderItem | null;
    user_id: number;
    folder_id: number | null;
    original_name: string;
    mime_type: string;
    size: number;
    created_at: string;
    updated_at: string;
}

export type ShareRole = 'viewer' | 'editor';

export interface ShareItem {
    id: number;
    user_id: number;
    file_id: number | null;
    folder_id: number | null;
    grantee_id: number | null;
    token: string | null;
    role: ShareRole;
    expires_at: string | null;
    user?: User;
    grantee?: User;
    file?: FileItem;
    folder?: FolderItem;
}

export interface Breadcrumb {
    id: number;
    name: string;
}

export interface StorageUsage {
    used: number;
    limit: number;
}

export interface Paginator<T> {
    current_page: number;
    data: T[];
    last_page?: number;
    per_page: number;
    total?: number;
    next_page_url: string | null;
    prev_page_url: string | null;
}

export interface SharedPageProps {
    [key: string]: unknown;

    name: string;
    status: string | null;
    auth: { user: User | null };
    storage: StorageUsage;
    sharedCount: number;
}

export interface ValidationErrors {
    [field: string]: string;
}

export interface FileKind {
    key: 'folder' | 'image' | 'video' | 'audio' | 'pdf' | 'text' | 'archive' | 'file';
    label: string;
}
