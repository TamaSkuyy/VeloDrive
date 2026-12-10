import { createContext, useCallback, useContext, useMemo, useRef, useState, type ReactNode } from 'react';
import { Icon } from './Icons';

interface Toast {
    id: number;
    message: string;
}

interface ToastContextValue {
    toast: (message: string) => void;
}

const ToastContext = createContext<ToastContextValue | null>(null);

export function ToastProvider({ children }: { children: ReactNode }) {
    const [toasts, setToasts] = useState<Toast[]>([]);
    const nextId = useRef(0);

    const toast = useCallback((message: string) => {
        nextId.current += 1;
        const id = nextId.current;
        setToasts((current) => [...current, { id, message }]);
        window.setTimeout(() => {
            setToasts((current) => current.filter((item) => item.id !== id));
        }, 2400);
    }, []);

    const value = useMemo(() => ({ toast }), [toast]);

    return (
        <ToastContext.Provider value={value}>
            {children}
            <div className="vd-toast-host" aria-live="polite" aria-atomic="false">
                {toasts.map((item) => (
                    <div key={item.id} className="vd-toast" role="status">
                        <Icon name="check" size={16} />
                        {item.message}
                    </div>
                ))}
            </div>
        </ToastContext.Provider>
    );
}

export function useToast(): ToastContextValue {
    const context = useContext(ToastContext);

    return context ?? { toast: () => undefined };
}
