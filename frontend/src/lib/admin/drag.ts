import type { dndzone } from 'svelte-dnd-action';

// The browser loads the action after mount. Keep its options and event types
// available to the template while the module is loading.
export const inactiveZone: typeof dndzone = () => ({ update() {}, destroy() {} });
export const loadDragActions = () => import('svelte-dnd-action');
export type DragTriggers = typeof import('svelte-dnd-action').TRIGGERS;
