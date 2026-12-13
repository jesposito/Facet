import { test, expect } from '@playwright/test';
import { createShareLink } from '../src/lib/share-links';
import { DEFAULT_SECTION_ORDER, SECTION_DEFS, getItemLabel } from '../src/lib/admin/sections';
import {
	getProviderIcon,
	getThumbnailUrl,
	isReplaceable,
	isSelectableForBulk,
	isVideo,
	type MediaItem
} from '../src/lib/admin/media';

test('the homepage and both Facet editors start with the same section order and labels', () => {
	expect(DEFAULT_SECTION_ORDER).toEqual([
		'experience',
		'projects',
		'education',
		'certifications',
		'awards',
		'skills',
		'posts',
		'talks',
		'testimonials',
		'contacts'
	]);
	expect(SECTION_DEFS.contacts.collection).toBe('contact_methods');
	expect(getItemLabel('experience', { title: 'Tutor', company: 'University' })).toBe(
		'Tutor at University'
	);
	expect(getItemLabel('awards', { title: 'Fellowship', issuer: 'Museum' })).toBe(
		'Fellowship (Museum)'
	);
	expect(getItemLabel('custom:example', { id: 'example' })).toBe('example');
});

test('only a referenced upload can be replaced and external media use provider thumbnails', () => {
	const upload: MediaItem = {
		collection: 'uploads',
		collection_id: 'library',
		record_id: '1',
		field: 'image',
		filename: 'x.png',
		url: '/x.png',
		mime: 'image/png',
		size: 1,
		uploaded_at: ''
	};
	expect(isReplaceable(upload)).toBe(true);
	expect(getThumbnailUrl(upload)).toBe('/x.png');
	expect(isReplaceable({ ...upload, collection: 'posts' })).toBe(false);
	expect(isSelectableForBulk({ ...upload, orphan: true })).toBe(false);
	const video = {
		...upload,
		external: true,
		mime: '',
		provider: 'YouTube',
		thumbnail_url: '/preview'
	};
	expect(isReplaceable(video)).toBe(false);
	expect(getProviderIcon(video)).toBe('youtube');
	expect(isVideo(video)).toBe(true);
	expect(getThumbnailUrl(video)).toBe('/preview');
});

test.describe('share links', () => {
	const originalFetch = globalThis.fetch;
	test.afterEach(() => {
		globalThis.fetch = originalFetch;
	});
	const request = { viewId: 'facet', name: '', expiresAt: '', maxUses: null };
	test('blank limits and optional fields use the API defaults', async () => {
		globalThis.fetch = async (url, options) => {
			expect(url).toBe('/api/share/generate');
			expect(options?.method).toBe('POST');
			expect(new Headers(options?.headers).get('Authorization')).toBe('Bearer owner');
			expect(JSON.parse(String(options?.body))).toEqual({ view_id: 'facet', max_uses: 0 });
			return Response.json({ token: 'once', id: 'unused' });
		};
		expect(await createShareLink(request, 'owner', 'Failed')).toEqual({ token: 'once' });
	});
	test('a named link keeps its expiry and use count', async () => {
		const expiresAt = '2034-02-01T00:00:00.000Z';
		globalThis.fetch = async (_, options) => {
			expect(JSON.parse(String(options?.body))).toEqual({
				view_id: 'facet',
				max_uses: 3,
				expires_at: expiresAt,
				name: 'Interview'
			});
			return Response.json({ token: 'once' });
		};
		await createShareLink(
			{ ...request, expiresAt, maxUses: 3, name: 'Interview' },
			'owner',
			'Failed'
		);
	});
	test('a missing token or a rejected request cannot produce a usable link', async () => {
		globalThis.fetch = async () => Response.json({ id: 'incomplete' });
		await expect(createShareLink(request, 'owner', 'Failed')).rejects.toThrow('Failed');
		globalThis.fetch = async () => Response.json({ error: 'Invalid expiry' }, { status: 400 });
		await expect(createShareLink(request, 'owner', 'Failed')).rejects.toThrow('Invalid expiry');
	});
});
