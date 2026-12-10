import { useState } from 'react';
import type { UploadTask } from '../lib/upload';
import { Icon } from './Icons';
import { fileKind, formatBytes, iconForKind, tintBackgroundFor, tintFor } from '../lib/format';

interface UploadQueueProps {
    tasks: UploadTask[];
    onRetry: (task: UploadTask) => void;
    onDismiss: (taskId: string) => void;
    onClose: () => void;
}

export function UploadQueue({ tasks, onRetry, onDismiss, onClose }: UploadQueueProps) {
    const [collapsed, setCollapsed] = useState(false);

    if (tasks.length === 0) {
        return null;
    }

    const active = tasks.filter((task) => task.status === 'queued' || task.status === 'uploading');
    const done = tasks.filter((task) => task.status === 'done');
    const failed = tasks.filter((task) => task.status === 'error');

    const title =
        active.length > 0
            ? `Uploading ${Math.min(done.length + 1, tasks.length)} of ${tasks.length}`
            : failed.length > 0
              ? 'Some uploads failed'
              : 'Upload complete';

    return (
        <aside className="vd-upload" aria-label="Upload progress">
            <button
                type="button"
                className="vd-upload-head"
                aria-expanded={!collapsed}
                onClick={() => setCollapsed((value) => !value)}
            >
                <span className="vd-body min-w-0 flex-1 truncate text-left font-medium">{title}</span>
                <Icon name={collapsed ? 'chevron-up' : 'chevron-down'} size={18} />
                {active.length === 0 ? (
                    <span
                        className="vd-icon-btn vd-icon-btn-sm"
                        role="button"
                        tabIndex={0}
                        aria-label="Close upload panel"
                        onClick={(event) => {
                            event.stopPropagation();
                            onClose();
                        }}
                        onKeyDown={(event) => {
                            if (event.key === 'Enter' || event.key === ' ') {
                                event.stopPropagation();
                                onClose();
                            }
                        }}
                    >
                        <Icon name="x" size={16} />
                    </span>
                ) : null}
            </button>

            {collapsed ? null : (
                <div className="vd-upload-body">
                    {tasks.map((task) => {
                        const doneTask = task.status === 'done';
                        const failedTask = task.status === 'error';

                        return (
                            <div key={task.id} className="vd-upload-row">
                                <span
                                    className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md"
                                    style={{
                                        background: tintBackgroundFor(task.name, ''),
                                        color: tintFor(task.name, ''),
                                    }}
                                >
                                    <Icon name={iconForKind(fileKind(task.name, '').key)} size={16} />
                                </span>
                                <span className="min-w-0 flex-1">
                                    <span className="vd-body block truncate">{task.name}</span>
                                    {failedTask ? (
                                        <span className="vd-upload-error">{task.error ?? 'Upload failed'}</span>
                                    ) : (
                                        <span className="vd-upload-bar" aria-hidden="true">
                                            <span
                                                className={`vd-progress ${failedTask ? 'vd-progress-danger' : ''}`}
                                                style={{ width: `${task.progress}%` }}
                                            />
                                        </span>
                                    )}
                                </span>
                                <span className="vd-caption vd-nums w-[64px] text-right">
                                    {doneTask ? formatBytes(task.size) : failedTask ? 'Failed' : `${task.progress}%`}
                                </span>
                                {failedTask ? (
                                    <button
                                        type="button"
                                        className="vd-caption font-medium"
                                        style={{ color: 'var(--vd-accent)' }}
                                        onClick={() => onRetry(task)}
                                    >
                                        Retry
                                    </button>
                                ) : (
                                    <button
                                        type="button"
                                        className="vd-icon-btn vd-icon-btn-sm"
                                        aria-label={`Dismiss ${task.name}`}
                                        onClick={() => onDismiss(task.id)}
                                    >
                                        <Icon name="x" size={15} />
                                    </button>
                                )}
                            </div>
                        );
                    })}
                </div>
            )}
        </aside>
    );
}
