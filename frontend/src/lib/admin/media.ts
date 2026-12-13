export type MediaUsageItem = {
	collection: string;
	record_id: string;
	title: string;
	slug?: string;
};

export type MediaTag = {
	id: string;
	name: string;
	color?: string;
};

export type MediaItem = {
	collection: string;
	collection_id: string;
	record_id: string;
	field: string;
	filename: string;
	url: string;
	size: number;
	mime: string;
	width?: number;
	height?: number;
	uploaded_at: string;
	relative_path?: string;
	orphan?: boolean;
	display_name?: string;
	alt_text?: string;
	description?: string;
	record_label?: string;
	thumbnail_url?: string;
	collection_key?: string;
	external?: boolean;
	provider?: string;
	embed_url?: string;
	usage_count?: number;
	used_by?: MediaUsageItem[];
	tags?: MediaTag[];
};

const providerIcons = new Set([
	'youtube',
	'vimeo',
	'spotify',
	'soundcloud',
	'loom',
	'codepen',
	'figma'
]);

export function getProviderIcon(item: MediaItem): string {
	const provider = item.provider?.toLowerCase();
	if (item.external && provider && providerIcons.has(provider)) return provider;
	if (item.mime?.startsWith('image/')) return 'image';
	if (item.mime?.startsWith('video/')) return 'video';
	if (item.mime?.startsWith('audio/')) return 'music';
	return item.external ? 'globe' : 'file';
}

export function getThumbnailUrl(item: MediaItem): string {
	return item.thumbnail_url || (item.mime?.startsWith('image/') ? item.url : '') || '';
}

export function hasThumbnail(item: MediaItem): boolean {
	return !!getThumbnailUrl(item);
}

// Check if item is a video type
export function isVideo(item: MediaItem): boolean {
	if (item.mime?.startsWith('video/')) return true;
	const provider = (item.provider || '').toLowerCase();
	return ['youtube', 'vimeo', 'loom'].includes(provider);
}

// Check if item supports editing (all non-orphan media can have display names)
export function isEditable(item: MediaItem): boolean {
	return !item.orphan;
}

// Check if item supports in-place replacement. Only uploads-collection library
// files have a stable library URL that content records reference, so only those
// can be replaced-and-repointed everywhere they are used in one step.
export function isReplaceable(item: MediaItem): boolean {
	return !item.orphan && !item.external && item.collection === 'uploads';
}

export type MediaStats = {
	referencedFiles: number;
	referencedSize: number;
	orphanFiles: number;
	orphanSize: number;
	totalFiles: number;
	totalSize: number;
	storageFiles: number;
	storageSize: number;
};

// Check if an item is selectable for bulk operations (any non-orphan item with a record_id)
export function isSelectableForBulk(item: MediaItem): boolean {
	return !item.orphan && !!item.record_id;
}
