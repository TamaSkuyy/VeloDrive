import { useEffect, useId, useRef, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { Button, IconButton } from './ui';

interface DialogProps {
    title: string;
    description?: string;
    wide?: boolean;
    onClose: () => void;
    children: ReactNode;
    footer?: ReactNode;
}

const focusableSelector =
    'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

export function Dialog({ title, description, wide, onClose, children, footer }: DialogProps) {
    const panelRef = useRef<HTMLDivElement>(null);
    const titleId = useId();

    useEffect(() => {
        const previous = document.activeElement as HTMLElement | null;
        const panel = panelRef.current;
        const focusable = panel?.querySelectorAll<HTMLElement>(focusableSelector);
        focusable?.[0]?.focus();

        function onKeyDown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                event.stopPropagation();
                onClose();

                return;
            }
            if (event.key !== 'Tab' || !panel) {
                return;
            }

            const items = Array.from(panel.querySelectorAll<HTMLElement>(focusableSelector)).filter(
                (item) => item.offsetParent !== null,
            );
            if (items.length === 0) {
                return;
            }

            const first = items[0];
            const last = items[items.length - 1];
            if (event.shiftKey && document.activeElement === first) {
                event.preventDefault();
                last.focus();
            } else if (!event.shiftKey && document.activeElement === last) {
                event.preventDefault();
                first.focus();
            }
        }

        document.addEventListener('keydown', onKeyDown, true);
        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';

        return () => {
            document.removeEventListener('keydown', onKeyDown, true);
            document.body.style.overflow = previousOverflow;
            previous?.focus();
        };
    }, [onClose]);

    return createPortal(
        <div
            className="vd-overlay"
            onMouseDown={(event) => {
                if (event.target === event.currentTarget) {
                    onClose();
                }
            }}
        >
            <div
                ref={panelRef}
                className={`vd-dialog ${wide ? '' : 'vd-dialog-sm'}`}
                role="dialog"
                aria-modal="true"
                aria-labelledby={titleId}
            >
                <div className="vd-dialog-head">
                    <div className="min-w-0 flex-1">
                        <h2 id={titleId} className="vd-heading">
                            {title}
                        </h2>
                        {description ? <p className="vd-caption mt-1">{description}</p> : null}
                    </div>
                    <IconButton icon="x" label="Close" onClick={onClose} small />
                </div>
                <div className="vd-dialog-body">{children}</div>
                {footer ? <div className="vd-dialog-foot">{footer}</div> : null}
            </div>
        </div>,
        document.body,
    );
}

export function ConfirmDialog({
    title,
    description,
    confirmLabel,
    danger,
    pending,
    onConfirm,
    onClose,
}: {
    title: string;
    description: string;
    confirmLabel: string;
    danger?: boolean;
    pending?: boolean;
    onConfirm: () => void;
    onClose: () => void;
}) {
    return (
        <Dialog
            title={title}
            onClose={onClose}
            footer={
                <>
                    <Button variant="ghost" onClick={onClose} disabled={pending}>
                        Cancel
                    </Button>
                    <Button variant={danger ? 'danger' : 'primary'} onClick={onConfirm} disabled={pending}>
                        {pending ? 'Working…' : confirmLabel}
                    </Button>
                </>
            }
        >
            <p className="vd-body text-[var(--vd-ink-2)]">{description}</p>
        </Dialog>
    );
}

export function PromptDialog({
    title,
    label,
    defaultValue = '',
    confirmLabel,
    error,
    pending,
    onSubmit,
    onClose,
}: {
    title: string;
    label: string;
    defaultValue?: string;
    confirmLabel: string;
    error?: string | null;
    pending?: boolean;
    onSubmit: (value: string) => void;
    onClose: () => void;
}) {
    const inputRef = useRef<HTMLInputElement>(null);

    return (
        <Dialog
            title={title}
            onClose={onClose}
            footer={
                <>
                    <Button variant="ghost" onClick={onClose} disabled={pending}>
                        Cancel
                    </Button>
                    <Button
                        variant="primary"
                        onClick={() => inputRef.current?.form?.requestSubmit()}
                        disabled={pending}
                    >
                        {pending ? 'Saving…' : confirmLabel}
                    </Button>
                </>
            }
        >
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    const value = inputRef.current?.value.trim() ?? '';
                    if (value !== '') {
                        onSubmit(value);
                    }
                }}
            >
                <div className="vd-field">
                    <label className="vd-label" htmlFor="prompt-value">
                        {label}
                    </label>
                    <input
                        ref={inputRef}
                        id="prompt-value"
                        className={`vd-input ${error ? 'vd-input-invalid' : ''}`}
                        defaultValue={defaultValue}
                        autoComplete="off"
                        spellCheck={false}
                        autoFocus
                        onFocus={(event) => {
                            const dot = event.currentTarget.value.lastIndexOf('.');
                            event.currentTarget.setSelectionRange(0, dot > 0 ? dot : event.currentTarget.value.length);
                        }}
                    />
                    {error ? (
                        <p className="vd-field-error" role="alert">
                            {error}
                        </p>
                    ) : null}
                </div>
            </form>
        </Dialog>
    );
}
