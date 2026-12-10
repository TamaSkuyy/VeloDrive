export type Theme = 'light' | 'dark';

const storageKey = 'vd-theme';

export function currentTheme(): Theme {
    return document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light';
}

export function applyTheme(theme: Theme): void {
    document.documentElement.dataset.theme = theme;
    try {
        localStorage.setItem(storageKey, theme);
    } catch {
        // Storage is unavailable in some private modes; the page still themes itself.
    }
}

export function toggleTheme(): Theme {
    const next: Theme = currentTheme() === 'dark' ? 'light' : 'dark';
    applyTheme(next);

    return next;
}
