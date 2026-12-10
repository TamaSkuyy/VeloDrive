import { useState } from 'react';
import { Head } from '@inertiajs/react';
import { BrandMark, Button } from '../../components/ui';
import { Icon } from '../../components/Icons';
import { fileKind, formatBytes, formatExpiry, iconForKind, tintBackgroundFor, tintFor } from '../../lib/format';

interface PublicFile {
    id: number;
    original_name: string;
    mime_type: string;
    size: number;
    created_at: string;
}

interface PublicShareProps {
    expired: boolean;
    token?: string;
    role?: string;
    expiresAt?: string | null;
    owner?: { name: string };
    file?: PublicFile;
}

export default function PublicShare({ expired, token, role, expiresAt, owner, file }: PublicShareProps) {
    const [showPreview, setShowPreview] = useState(false);

    if (expired || file === undefined || token === undefined) {
        return (
            <>
                <Head title="Link unavailable" />
                <div className="vd-auth min-h-screen">
                    <div className="vd-auth-brand">
                        <BrandMark size={26} />
                        <span className="vd-brand-name">VeloDrive</span>
                    </div>
                    <div className="flex min-h-screen w-full items-center justify-center px-6">
                        <div className="vd-dialog w-full max-w-[520px] text-center">
                            <span className="vd-badge mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full">
                                <Icon name="lock" size={22} />
                            </span>
                            <h1 className="vd-heading">This link isn’t available</h1>
                            <p className="vd-body mt-2">It may have expired or been revoked by the owner.</p>
                        </div>
                    </div>
                </div>
            </>
        );
    }

    const kind = fileKind(file.original_name, file.mime_type);
    const isImage = file.mime_type.startsWith('image/');
    const downloadUrl = `/shared/${token}/download`;

    return (
        <>
            <Head title={file.original_name} />
            <div className="min-h-screen" style={{ background: 'var(--vd-canvas)' }}>
                <header className="flex h-14 items-center justify-between px-6">
                    <span className="flex items-center gap-2">
                        <BrandMark size={24} />
                        <span className="vd-brand-name">VeloDrive</span>
                    </span>
                    <span className="vd-caption">Shared by {owner?.name ?? 'someone'}</span>
                </header>

                <main className="flex justify-center px-6 pt-[12vh]">
                    <div className="vd-dialog w-full max-w-[520px] text-center">
                        <span
                            className="mx-auto mb-5 flex h-16 w-16 items-center justify-center rounded-2xl"
                            style={{
                                background: tintBackgroundFor(file.original_name, file.mime_type),
                                color: tintFor(file.original_name, file.mime_type),
                            }}
                        >
                            <Icon name={iconForKind(kind.key)} size={30} />
                        </span>

                        <h1 className="vd-heading break-words">{file.original_name}</h1>
                        <p className="vd-caption mt-1">
                            {kind.label} · {formatBytes(file.size)}
                        </p>

                        {showPreview ? (
                            <img className="vd-public-preview" src={downloadUrl} alt={file.original_name} />
                        ) : null}

                        <div className="mt-6 flex flex-col gap-2">
                            <a
                                className="vd-btn vd-btn-primary vd-btn-block"
                                href={downloadUrl}
                                download={file.original_name}
                            >
                                <Icon name="download" size={18} />
                                Download
                            </a>
                            {isImage ? (
                                <Button
                                    variant="secondary"
                                    block
                                    icon={showPreview ? 'eye-off' : 'eye'}
                                    onClick={() => setShowPreview((value) => !value)}
                                >
                                    {showPreview ? 'Hide preview' : 'Preview'}
                                </Button>
                            ) : null}
                        </div>

                        <p className="vd-caption mt-5 flex items-center justify-center gap-1.5">
                            <Icon name="clock" size={14} />
                            {expiresAt
                                ? formatExpiry(expiresAt)
                                : `Anyone with the link can ${role === 'editor' ? 'edit' : 'view'} this file.`}
                        </p>
                    </div>
                </main>
            </div>
        </>
    );
}
