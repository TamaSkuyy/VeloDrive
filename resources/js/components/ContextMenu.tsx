import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Icon, type IconName } from './Icons';

export interface MenuItem {
    label: string;
    icon: IconName;
    shortcut?: string;
    danger?: boolean;
    disabled?: boolean;
    onSelect: () => void;
}

interface MenuState {
    x: number;
    y: number;
    items: MenuItem[];
}

interface ContextMenuProps {
    state: MenuState | null;
    onClose: () => void;
}

export function ContextMenu({ state, onClose }: ContextMenuProps) {
    const ref = useRef<HTMLDivElement>(null);
    const [position, setPosition] = useState<{ left: number; top: number } | null>(null);

    useLayoutEffect(() => {
        if (!state) {
            setPosition(null);

            return;
        }

        const menu = ref.current;
        const width = menu?.offsetWidth ?? 224;
        const height = menu?.offsetHeight ?? state.items.length * 34 + 12;
        const left = Math.min(state.x, window.innerWidth - width - 8);
        const top = Math.min(state.y, window.innerHeight - height - 8);
        setPosition({ left: Math.max(8, left), top: Math.max(8, top) });
    }, [state]);

    useEffect(() => {
        if (!state) {
            return;
        }

        function items(): HTMLButtonElement[] {
            if (!ref.current) {
                return [];
            }

            return Array.from(ref.current.querySelectorAll<HTMLButtonElement>('.vd-menu-item:not(:disabled)'));
        }

        function handlePointer(event: MouseEvent) {
            if (ref.current && !ref.current.contains(event.target as Node)) {
                onClose();
            }
        }

        function handleKey(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                event.preventDefault();
                onClose();

                return;
            }

            const buttons = items();
            if (buttons.length === 0) {
                return;
            }

            const index = buttons.indexOf(document.activeElement as HTMLButtonElement);
            let next = -1;
            if (event.key === 'ArrowDown') {
                next = index < 0 ? 0 : (index + 1) % buttons.length;
            } else if (event.key === 'ArrowUp') {
                next = index <= 0 ? buttons.length - 1 : index - 1;
            } else if (event.key === 'Home') {
                next = 0;
            } else if (event.key === 'End') {
                next = buttons.length - 1;
            }

            if (next >= 0) {
                event.preventDefault();
                buttons[next]?.focus();
            }
        }

        document.addEventListener('mousedown', handlePointer, true);
        document.addEventListener('keydown', handleKey, true);
        window.addEventListener('blur', onClose);
        window.addEventListener('resize', onClose);
        window.addEventListener('scroll', onClose, true);

        const frame = requestAnimationFrame(() => items()[0]?.focus());

        return () => {
            cancelAnimationFrame(frame);
            document.removeEventListener('mousedown', handlePointer, true);
            document.removeEventListener('keydown', handleKey, true);
            window.removeEventListener('blur', onClose);
            window.removeEventListener('resize', onClose);
            window.removeEventListener('scroll', onClose, true);
        };
    }, [state, onClose]);

    if (!state) {
        return null;
    }

    return createPortal(
        <div
            ref={ref}
            className="vd-menu"
            role="menu"
            style={
                position
                    ? { left: position.left, top: position.top }
                    : { visibility: 'hidden', left: state.x, top: state.y }
            }
            onContextMenu={(event) => event.preventDefault()}
        >
            {state.items.map((item) => (
                <button
                    key={item.label}
                    type="button"
                    role="menuitem"
                    className={`vd-menu-item ${item.danger ? 'is-danger' : ''}`}
                    disabled={item.disabled}
                    onClick={() => {
                        onClose();
                        item.onSelect();
                    }}
                >
                    <Icon name={item.icon} size={17} />
                    {item.label}
                    {item.shortcut ? <span className="vd-menu-shortcut">{item.shortcut}</span> : null}
                </button>
            ))}
        </div>,
        document.body,
    );
}
