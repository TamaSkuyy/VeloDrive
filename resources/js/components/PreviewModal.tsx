import { useEffect, useRef, useState } from 'react';
import type { FileItem } from '../types';
import { Icon } from './Icons';
import { fileIconName, fileKind, formatBytes, formatModified, tintBackgroundFor, tintFor } from '../lib/format';

interface PreviewModalProps {
    file: FileItem;
    onClose: () => void;
    onPrevious?: () => void;
    onNext?: () => void;
}

function isImage(file: FileItem) {
    return file.mime_type.startsWith('image/');
}

function isPdf(file: FileItem) {
    return file.mime_type === 'application/pdf';
}

function isVideo(file: FileItem) {
    return file.mime_type.startsWith('video/');
}

function isAudio(file: FileItem) {
    return file.mime_type.startsWith('audio/');
}

function isText(file: FileItem) {
    return file.mime_type.startsWith('text/') || file.mime_type === 'application/json';
}

function previewSrc(file: FileItem) {
    return `/files/${file.id}?inline=1`;
}

function TextPreview({ file }: { file: FileItem }) {
    const [content, setContent] = useState<string | null>(null);
    const [failed, setFailed] = useState(false);

    useEffect(() => {
        let cancelled = false;

        fetch(previewSrc(file), { credentials: 'same-origin' })
            .then((response) => {
                if (!response.ok) {
                    throw new Error(String(response.status));
                }

                return response.text();
            })
            .then((text) => {
                if (!cancelled) {
                    setContent(text.slice(0, 20000));
                }
            })
            .catch(() => {
                if (!cancelled) {
                    setFailed(true);
                }
            });

        return () => {
            cancelled = true;
        };
    }, [file.id]);

    if (failed) {
        return <p className="vd-body">This file can’t be previewed. Download it instead.</p>;
    }

    if (content === null) {
        return <p className="vd-caption">Loading preview…</p>;
    }

    return <pre className="vd-preview-text">{content}</pre>;
}

export function PreviewModal({ file, onClose, onPrevious, onNext }: PreviewModalProps) {
    const kind = fileKind(file.original_name, file.mime_type);
    const rootRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        rootRef.current?.focus();
    }, []);

    useEffect(() => {
        function onKey(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                onClose();
            }
            if (event.key === 'ArrowLeft' && onPrevious) {
                onPrevious();
            }
            if (event.key === 'ArrowRight' && onNext) {
                onNext();
            }
        }
        document.addEventListener('keydown', onKey);

        return () => document.removeEventListener('keydown', onKey);
    }, [onClose, onPrevious, onNext]);

    useEffect(() => {
        const previous = document.body.style.overflow;
        document.body.style.overflow = 'hidden';

        return () => {
            document.body.style.overflow = previous;
        };
    }, []);

    return (
        <div
            ref={rootRef}
            className="vd-preview"
            role="dialog"
            aria-modal="true"
            aria-label={`Preview of ${file.original_name}`}
            tabIndex={-1}
            onClick={(event) => {
                if (event.target === event.currentTarget) {
                    onClose();
                }
            }}
        >
            <header className="vd-preview-bar">
                <span
                    className="inline-flex h-9 w-9 items-center justify-center rounded-lg"
                    style={{
                        background: tintBackgroundFor(file.original_name, file.mime_type),
                        color: tintFor(file.original_name, file.mime_type),
                    }}
                >
                    <Icon name={fileIconName(file)} size={19} />
                </span>
                <span className="min-w-0 flex-1">
                    <span className="vd-body block truncate font-medium">{file.original_name}</span>
                    <span className="vd-caption block">
                        {formatBytes(file.size)} · {kind.label} · {formatModified(file.updated_at)}
                    </span>
                </span>
                <a
                    className="vd-btn vd-btn-secondary vd-btn-sm"
                    href={`/files/${file.id}`}
                    download={file.original_name}
                >
                    <Icon name="download" size={17} />
                    Download
                </a>
                <button
                    type="button"
                    className="vd-icon-btn vd-icon-btn-sm"
                    aria-label="Close preview"
                    onClick={onClose}
                >
                    <Icon name="x" size={20} />
                </button>
            </header>

            <button
                type="button"
                className="vd-preview-nav is-left"
                aria-label="Previous file"
                onClick={onPrevious}
                disabled={!onPrevious}
            >
                <Icon name="chevron-left" size={22} />
            </button>

            <div
                className="vd-preview-stage"
                onClick={(event) => {
                    if (event.target === event.currentTarget) {
                        onClose();
                    }
                }}
            >
                {isImage(file) ? (
                    <img className="vd-preview-media" src={previewSrc(file)} alt={file.original_name} />
                ) : isPdf(file) ? (
                    <iframe
                        className="vd-preview-media vd-preview-frame"
                        src={previewSrc(file)}
                        title={file.original_name}
                        onLoad={(event) => {
                            // The embedded PDF viewer takes keyboard focus; hand it
                            // back so Escape still closes the preview.
                            event.currentTarget.blur();
                            rootRef.current?.focus();
                        }}
                    />
                ) : isVideo(file) ? (
                    <video className="vd-preview-video" src={previewSrc(file)} controls playsInline preload="metadata">
                        Your browser can’t play this video. Download it to watch it.
                    </video>
                ) : isAudio(file) ? (
                    <div className="vd-preview-audio">
                        <span
                            className="vd-preview-audio-art"
                            style={{
                                background: tintBackgroundFor(file.original_name, file.mime_type),
                                color: tintFor(file.original_name, file.mime_type),
                            }}
                        >
                            <Icon name={fileIconName(file)} size={56} />
                        </span>
                        <audio className="vd-preview-audio-player" src={previewSrc(file)} controls preload="metadata">
                            Your browser can’t play this audio. Download it to listen.
                        </audio>
                    </div>
                ) : isText(file) ? (
                    <TextPreview file={file} />
                ) : (
                    <div className="vd-preview-fallback">
                        <span
                            className="inline-flex h-20 w-20 items-center justify-center rounded-2xl"
                            style={{
                                background: tintBackgroundFor(file.original_name, file.mime_type),
                                color: tintFor(file.original_name, file.mime_type),
                            }}
                        >
                            <Icon name={fileIconName(file)} size={38} />
                        </span>
                        <p className="vd-body">
                            No preview for this {kind.label.toLowerCase()} file. Download it to open it.
                        </p>
                        <a className="vd-btn vd-btn-primary" href={`/files/${file.id}`} download={file.original_name}>
                            <Icon name="download" size={18} />
                            Download
                        </a>
                    </div>
                )}
            </div>

            <button
                type="button"
                className="vd-preview-nav is-right"
                aria-label="Next file"
                onClick={onNext}
                disabled={!onNext}
            >
                <Icon name="chevron-right" size={22} />
            </button>
        </div>
    );
}
