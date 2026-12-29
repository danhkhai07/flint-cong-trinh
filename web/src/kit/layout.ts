import type { App } from '../shared/types.gen';

// 'side' keeps the menu on the left, 'top' puts it in a bar above the page with the filters of a list on the left.
export type Layout = 'side' | 'top';
/** The word for each layout in the address of the demo (?bo-cuc=). */
export const WORDS: Record<string, Layout> = { trai: 'side', ngang: 'top' };

let layout: Layout = 'side';
export const layoutNow = () => layout;
export const topMenu = () => layout === 'top';
export function setLayout(config: Pick<App, 'layout'>) { layout = config.layout === 'top' ? 'top' : 'side'; document.documentElement.dataset.layout = layout; }
