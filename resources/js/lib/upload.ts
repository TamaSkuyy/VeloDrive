import type { FileItem, ValidationErrors } from '../types';
import { jsonRequestHeaders } from './api';

export type UploadStatus = 'queued' | 'uploading' | 'done' | 'error';

export interface UploadTask {
    id: string;
    name: string;
    size: number;
    progress: number;
    status: UploadStatus;
    error: string | null;
    file: File;
    folderId: number | null;
}

export const maxUploadBytes = 50 * 1024 * 1024;

let nextId = 0;

export function createUpload(file: File, folderId: number | null): UploadTask {
    nextId += 1;

    return {
        id: `upload-${nextId}`,
        name: file.name,
        size: file.size,
        progress: 0,
        status: 'queued',
        error: null,
        file,
        folderId,
    };
}

interface UploadOptions {
    onProgress: (id: string, progress: number) => void;
    onDone: (id: string, file: FileItem) => void;
    onError: (id: string, message: string, errors?: ValidationErrors) => void;
}

export function uploadFile(task: UploadTask, options: UploadOptions): Promise<void> {
    return new Promise((resolve) => {
        const form = new FormData();
        form.append('file', task.file, task.name);
        if (task.folderId !== null) {
            form.append('folder_id', String(task.folderId));
        }

        const xhr = new XMLHttpRequest();
        xhr.open('POST', '/files');
        xhr.setRequestHeader('Accept', 'application/json');
        xhr.setRequestHeader('X-Requested-With', 'XMLHttpRequest');
        const headers = jsonRequestHeaders();
        if (headers['X-CSRF-TOKEN']) {
            xhr.setRequestHeader('X-CSRF-TOKEN', headers['X-CSRF-TOKEN']);
        }

        xhr.upload.onprogress = (event) => {
            if (event.lengthComputable) {
                options.onProgress(task.id, Math.round((event.loaded / event.total) * 100));
            }
        };

        xhr.onload = () => {
            if (xhr.status >= 200 && xhr.status < 300) {
                try {
                    options.onDone(task.id, JSON.parse(xhr.responseText) as FileItem);
                } catch {
                    options.onError(task.id, 'The upload finished but the response could not be read.');
                }

                resolve();

                return;
            }

            let message = 'Upload failed.';
            let errors: ValidationErrors | undefined;
            try {
                const payload = JSON.parse(xhr.responseText) as { message?: string; errors?: ValidationErrors };
                message = payload.errors?.file ?? payload.errors?.folder_id ?? payload.message ?? message;
                errors = payload.errors;
            } catch {
                // Keep the generic message when the body is not JSON.
            }
            options.onError(task.id, message, errors);
            resolve();
        };

        xhr.onerror = () => {
            options.onError(task.id, 'The connection dropped before the upload finished.');
            resolve();
        };

        xhr.send(form);
    });
}
