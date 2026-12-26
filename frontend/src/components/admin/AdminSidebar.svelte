<script lang="ts">
	import { onMount } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import { t } from 'svelte-i18n';
	import { adminSidebarOpen, sidebarSectionStates, sidebarFacetsVersion } from '$lib/stores';
	import { collection } from '$lib/stores/demo';
	import { testimonialsStore, refreshTestimonialsPendingCount } from '$lib/stores/testimonials';
	import { hasFeature } from '$lib/stores/plan';
	import { siteFeatures } from '$lib/stores/features';
	import {
		newVersionAvailable,
		isCheckingVersion,
		checkForNewVersion,
		forceVersionCheck
	} from '$lib/stores/version';

	const appVersion = __APP_VERSION__;

	const hasAnalytics = hasFeature('basic_analytics');
	const hasCourses = hasFeature('courses');
	const hasPricing = hasFeature('pricing');
	const hasNewsletter = hasFeature('newsletter');
	const hasDiscussions = hasFeature('discussions');

	interface Props {
		isMobile?: boolean;
		onClose?: () => void;
	}

	let { isMobile = false, onClose }: Props = $props();

	// State for dynamically loaded facets
	let facetsError = $state(false);
	let facetsTotalCount = $state(0);

	// Badge counts
	let draftCount = $state(0);
	let newSubscriberCount = $state(0);

	// Debounce timer to prevent rapid successive loadFacets calls
	let loadFacetsTimer: ReturnType<typeof setTimeout> | null = null;

	// Section IDs for collapsible sections (independent collapse)
	const SECTION_IDS = {
		facets: 'sidebar-facets',
		content: 'sidebar-content',
		audience: 'sidebar-audience',
		settings: 'sidebar-settings'
	};

	// All section IDs as array
	const ALL_SECTION_IDS = Object.values(SECTION_IDS);

	// Default first-visit: Facets + Content expanded
	const DEFAULT_EXPANDED = [SECTION_IDS.facets, SECTION_IDS.content];

	onMount(() => {
		sidebarSectionStates.initialize(ALL_SECTION_IDS, DEFAULT_EXPANDED);
		scheduleFacetsLoad();
		refreshTestimonialsPendingCount();
		loadBadgeCounts();
		checkForNewVersion();
	});

	// Reload facets when sidebarFacetsVersion changes (e.g., after demo mode toggle)
	let lastFacetsVersion = $sidebarFacetsVersion;
	$effect(() => {
		if ($sidebarFacetsVersion !== lastFacetsVersion) {
			lastFacetsVersion = $sidebarFacetsVersion;
			scheduleFacetsLoad();
		}
	});

	// Refresh facets after navigation (e.g., after creating/editing/deleting a view)
	afterNavigate(({ from, shallow, type }) => {
		if (shallow && type === 'goto') return;

		const fromPath = from?.url.pathname || '';
		if (fromPath.includes('/admin/views') || facetsError) {
			scheduleFacetsLoad();
		}
	});

	// Debounced load to prevent rapid successive calls
	function scheduleFacetsLoad() {
		if (loadFacetsTimer) {
			clearTimeout(loadFacetsTimer);
		}
		loadFacetsTimer = setTimeout(() => {
			loadFacetsTimer = null;
			loadFacets();
		}, 100);
	}

	async function loadFacets() {
		facetsError = false;
		try {
			const recentResult = await collection('views').getList(1, 4, {
				sort: '-id',
				$cancelKey: 'sidebar-facets-load'
			});
			facetsTotalCount = recentResult?.totalItems ?? 0;
		} catch (err) {
			if (
				err instanceof Error &&
				(err.message.includes('autocancelled') || err.name === 'AbortError')
			) {
				return;
			}
			console.error('[Sidebar] Failed to load facets:', err);
			facetsError = true;
			facetsTotalCount = 0;
		}
	}

	async function loadBadgeCounts() {
		try {
			// Draft count: unpublished posts, talks, custom content
			const cols = ['posts', 'talks', 'custom_content'];
			let drafts = 0;
			for (const col of cols) {
				try {
					const result = await collection(col).getList(1, 1, {
						filter: 'is_draft = true',
						$cancelKey: `sidebar-draft-${col}`
					});
					drafts += result.totalItems;
				} catch {
					// Collection may not exist or have is_draft field
				}
			}
			draftCount = drafts;

			// New subscriber count (last 7 days)
			try {
				const sevenDaysAgo = new Date(Date.now() - 7 * 24 * 60 * 60 * 1000)
					.toISOString()
					.replace('T', ' ');
				const subResult = await collection('subscribers').getList(1, 1, {
					filter: `created >= "${sevenDaysAgo}"`,
					$cancelKey: 'sidebar-new-subs'
				});
				newSubscriberCount = subResult.totalItems;
			} catch {
				newSubscriberCount = 0;
			}
		} catch {
			// Non-critical - badges just won't show
		}
	}

	// Nav item type with optional subgroup headers
	interface NavItem {
		href: string;
		labelKey: string;
		icon: string;
	}
	interface SubGroupHeader {
		type: 'subgroup';
		labelKey: string;
	}
	type SidebarEntry = NavItem | SubGroupHeader;

	function isSubGroup(entry: SidebarEntry): entry is SubGroupHeader {
		return 'type' in entry && entry.type === 'subgroup';
	}

	// Reactive content items (merged Portfolio + Content)
	const contentItems = $derived.by((): SidebarEntry[] => {
		const items: SidebarEntry[] = [];

		// Portfolio items
		items.push({
			href: '/admin/experience',
			labelKey: 'admin.sidebar.experience',
			icon: 'briefcase'
		});

		items.push({
			href: '/admin/projects',
			labelKey: 'admin.sidebar.projects',
			icon: 'folder'
		});

		items.push({
			href: '/admin/education',
			labelKey: 'admin.sidebar.education',
			icon: 'academic'
		});

		items.push({
			href: '/admin/certifications',
			labelKey: 'admin.sidebar.certifications',
			icon: 'badge'
		});

		items.push({
			href: '/admin/awards',
			labelKey: 'admin.sidebar.awards',
			icon: 'star'
		});

		items.push({
			href: '/admin/skills',
			labelKey: 'admin.sidebar.skills',
			icon: 'chip'
		});

		// Publish subgroup
		items.push({ type: 'subgroup', labelKey: 'admin.sidebar.content' });
		items.push({ href: '/admin/posts', labelKey: 'admin.sidebar.posts', icon: 'document' });
		items.push({ href: '/admin/talks', labelKey: 'admin.sidebar.talks', icon: 'presentation' });
		if ($hasCourses && $siteFeatures.courses) {
			items.push({ href: '/admin/courses', labelKey: 'admin.sidebar.courses', icon: 'academic' });
		}
		items.push({ href: '/admin/custom', labelKey: 'admin.sidebar.custom_content', icon: 'puzzle' });
		items.push({ href: '/admin/import', labelKey: 'admin.sidebar.import_ai', icon: 'sparkle' });
		items.push({
			href: '/admin/settings/tags',
			labelKey: 'admin.sidebar.admin_tags',
			icon: 'chip'
		});

		return items;
	});

	// Reactive audience items (Analytics, Contacts, Testimonials, Comments, Newsletter)
	const audienceItems = $derived.by((): SidebarEntry[] => {
		const items: SidebarEntry[] = [];

		if ($hasAnalytics && $siteFeatures.analytics) {
			items.push({ href: '/admin/analytics', labelKey: 'admin.sidebar.analytics', icon: 'chart' });
		}
		items.push({
			href: '/admin/contacts',
			labelKey: 'admin.sidebar.contact_methods',
			icon: 'mail'
		});

		// Testimonials subgroup
		items.push({ type: 'subgroup', labelKey: 'admin.sidebar.testimonials' });
		items.push({ href: '/admin/testimonials', labelKey: 'admin.sidebar.manage', icon: 'chat' });
		items.push({
			href: '/admin/testimonials/requests',
			labelKey: 'admin.sidebar.request_links',
			icon: 'link'
		});
		if ($hasDiscussions && $siteFeatures.discussions) {
			items.push({ href: '/admin/comments', labelKey: 'admin.sidebar.comments', icon: 'comment' });
		}

		// Newsletter subgroup. With the newsletter switched off, Subscribers
		// stays so the owner can still review, export and remove people;
		// the sending tools are hidden.
		if ($hasNewsletter) {
			items.push({ type: 'subgroup', labelKey: 'admin.sidebar.newsletter' });
			if ($siteFeatures.newsletter) {
				items.push({
					href: '/admin/newsletter',
					labelKey: 'admin.sidebar.newsletter_overview',
					icon: 'mail'
				});
			}
			items.push({
				href: '/admin/subscribers',
				labelKey: 'admin.sidebar.subscribers',
				icon: 'users'
			});
			if ($siteFeatures.newsletter) {
				items.push({
					href: '/admin/newsletter/lists',
					labelKey: 'admin.sidebar.newsletter_lists',
					icon: 'list'
				});
				items.push({
					href: '/admin/newsletter/compose',
					labelKey: 'admin.sidebar.newsletter_compose',
					icon: 'pencil'
				});
			}
		}

		return items;
	});

	// Reactive settings items
	const settingsItems = $derived.by((): SidebarEntry[] => {
		const items: SidebarEntry[] = [];

		items.push({
			href: '/admin/settings/account',
			labelKey: 'admin.sidebar.account_security',
			icon: 'badge'
		});

		items.push({
			href: '/admin/settings/site',
			labelKey: 'admin.sidebar.site_settings',
			icon: 'cog'
		});

		items.push({
			href: '/admin/settings/features',
			labelKey: 'admin.sidebar.features',
			icon: 'puzzle'
		});

		items.push({
			href: '/admin/settings/integrations',
			labelKey: 'admin.sidebar.integrations',
			icon: 'sparkle'
		});

		items.push({
			href: '/admin/settings/webhooks',
			labelKey: 'admin.sidebar.webhooks',
			icon: 'webhook'
		});

		items.push({
			href: '/admin/api',
			labelKey: 'admin.sidebar.api_keys',
			icon: 'key'
		});

		// Commerce subgroup
		if ($hasPricing) {
			items.push({ type: 'subgroup', labelKey: 'admin.sidebar.commerce' });
			items.push({ href: '/admin/pricing', labelKey: 'admin.sidebar.pricing', icon: 'currency' });
			items.push({ href: '/admin/coupons', labelKey: 'admin.sidebar.coupons', icon: 'tag' });
			items.push({
				href: '/admin/settings/payments',
				labelKey: 'admin.sidebar.payments',
				icon: 'currency'
			});
		}

		items.push({
			href: '/admin/settings/audit',
			labelKey: 'admin.sidebar.audit_log',
			icon: 'shield'
		});

		items.push({
			href: '/admin/settings/about',
			labelKey: 'admin.sidebar.about_facet',
			icon: 'info'
		});

		items.push({
			href: '/admin/help',
			labelKey: 'admin.sidebar.help',
			icon: 'help'
		});

		return items;
	});

	// Collect all sidebar hrefs for longest-match comparison
	const allSidebarHrefs = $derived.by(() => {
		const hrefs = new Set<string>();
		hrefs.add('/admin');
		hrefs.add('/admin/homepage');
		hrefs.add('/admin/media');
		hrefs.add('/admin/views/new');
		for (const entry of contentItems) {
			if (!isSubGroup(entry)) hrefs.add(entry.href);
		}
		for (const entry of audienceItems) {
			if (!isSubGroup(entry)) hrefs.add(entry.href);
		}
		for (const entry of settingsItems) {
			if (!isSubGroup(entry)) hrefs.add(entry.href);
		}
		// Individual facet IDs removed — sidebar now shows single link to /admin/views
		return hrefs;
	});

	// Reactive function that updates when $page changes
	// Uses longest-match to avoid highlighting parent items when a child item matches
	let isActive = $derived((href: string): boolean => {
		const currentPath = page.url.pathname;

		// Exact match for dashboard
		if (href === '/admin') {
			return currentPath === '/admin' || currentPath === '/admin/';
		}

		// Exact match always wins
		if (currentPath === href) return true;

		// Prefix match: only if no other sidebar item is a longer match
		if (currentPath.startsWith(href + '/')) {
			for (const other of allSidebarHrefs) {
				if (
					other.length > href.length &&
					other !== href &&
					(currentPath === other || currentPath.startsWith(other + '/'))
				) {
					return false;
				}
			}
			return true;
		}

		return false;
	});

	// Badge values
	const contentBadge = $derived(draftCount);
	const audienceBadge = $derived(
		$testimonialsStore.pendingCount > 0 ? $testimonialsStore.pendingCount : newSubscriberCount
	);
</script>

<aside
	id="admin-sidebar"
	class="fixed top-16 h-[calc(100dvh-4rem)] bg-white dark:bg-gray-800 border-r border-gray-200 dark:border-gray-700 transition-all duration-200 z-30 flex flex-col
		{isMobile
		? $adminSidebarOpen
			? 'left-0 w-64'
			: '-left-64 w-64'
		: $adminSidebarOpen
			? 'left-0 w-64'
			: 'left-0 w-16'}"
	aria-label={$t('shared.aria.admin_navigation')}
>
	{#if isMobile && $adminSidebarOpen}
		<button
			type="button"
			class="shrink-0 self-end m-2 mb-0 p-3 rounded-lg text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-700 sp:text-[var(--ink)] sp:hover:bg-[var(--chip)] transition-colors"
			onclick={onClose}
			aria-label={$t('admin.layout.close_navigation')}
		>
			<svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M6 18L18 6M6 6l12 12"
				></path>
			</svg>
		</button>
	{/if}

	<nav
		class="p-3 space-y-1 flex-1 min-h-0 overflow-y-auto overscroll-contain"
		aria-label={$t('shared.aria.main_menu')}
	>
		<a
			href="/admin"
			class="flex items-center gap-3 px-3 py-2 rounded-lg transition-colors {isActive('/admin')
				? 'bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300 sp:bg-[var(--accent-soft)] sp:text-[var(--accent)]'
				: 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 sp:text-[var(--ink)] sp:hover:bg-[var(--chip)]'}"
			title={!$adminSidebarOpen ? $t('admin.sidebar.dashboard') : undefined}
			aria-current={isActive('/admin') ? 'page' : undefined}
		>
			<svg
				class="w-5 h-5 shrink-0"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
				aria-hidden="true"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z"
				></path>
			</svg>

			<span class={$adminSidebarOpen ? '' : 'sr-only'}>{$t('admin.sidebar.dashboard')}</span>
		</a>
		<a
			href="/admin/homepage"
			class="flex items-center gap-3 px-3 py-2 rounded-lg transition-colors {isActive(
				'/admin/homepage'
			)
				? 'bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300 sp:bg-[var(--accent-soft)] sp:text-[var(--accent)]'
				: 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 sp:text-[var(--ink)] sp:hover:bg-[var(--chip)]'}"
			title={!$adminSidebarOpen ? $t('admin.sidebar.homepage') : undefined}
			aria-current={isActive('/admin/homepage') ? 'page' : undefined}
		>
			<svg
				class="w-5 h-5 shrink-0"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
				aria-hidden="true"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"
				></path>
			</svg>

			<span class={$adminSidebarOpen ? '' : 'sr-only'}>{$t('admin.sidebar.homepage')}</span>
		</a>
		<a
			href="/admin/profile"
			class="flex items-center gap-3 px-3 py-2 rounded-lg transition-colors {isActive(
				'/admin/profile'
			)
				? 'bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300 sp:bg-[var(--accent-soft)] sp:text-[var(--accent)]'
				: 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 sp:text-[var(--ink)] sp:hover:bg-[var(--chip)]'}"
			title={!$adminSidebarOpen ? $t('admin.sidebar.profile') : undefined}
			aria-current={isActive('/admin/profile') ? 'page' : undefined}
		>
			<svg
				class="w-5 h-5 shrink-0"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
				aria-hidden="true"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
				></path>
			</svg>

			<span class={$adminSidebarOpen ? '' : 'sr-only'}>{$t('admin.sidebar.profile')}</span>
		</a>
		<a
			href="/admin/content"
			class="flex items-center gap-3 px-3 py-2 rounded-lg transition-colors {isActive(
				'/admin/content'
			)
				? 'bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300 sp:bg-[var(--accent-soft)] sp:text-[var(--accent)]'
				: 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 sp:text-[var(--ink)] sp:hover:bg-[var(--chip)]'}"
			title={!$adminSidebarOpen ? $t('admin.sidebar.content') : undefined}
			aria-current={isActive('/admin/content') ? 'page' : undefined}
		>
			<svg
				class="w-5 h-5 shrink-0"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
				aria-hidden="true"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
				></path>
			</svg>

			<span class={$adminSidebarOpen ? '' : 'sr-only'}>{$t('admin.sidebar.content')}</span>
			{#if contentBadge > 0}
				<span
					class="ml-auto inline-flex items-center justify-center bg-gray-700 text-gray-300 text-[10px] font-semibold rounded-full h-5 min-w-5 px-1.5 sp:bg-[var(--chip)] sp:text-[var(--ink)] {$adminSidebarOpen
						? ''
						: 'sr-only'}"
					aria-hidden="true"
				>
					{contentBadge}
				</span>
			{/if}
		</a>
		<a
			href="/admin/views"
			class="flex items-center gap-3 px-3 py-2 rounded-lg transition-colors {isActive(
				'/admin/views'
			)
				? 'bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300 sp:bg-[var(--accent-soft)] sp:text-[var(--accent)]'
				: 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 sp:text-[var(--ink)] sp:hover:bg-[var(--chip)]'}"
			title={!$adminSidebarOpen ? $t('admin.sidebar.facets') : undefined}
			aria-current={isActive('/admin/views') ? 'page' : undefined}
		>
			<svg
				class="w-5 h-5 shrink-0"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
				aria-hidden="true"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M12 3l9 9-9 9-9-9 9-9z"
				></path>
			</svg>

			<span class={$adminSidebarOpen ? '' : 'sr-only'}>{$t('admin.sidebar.facets')}</span>
			{#if facetsTotalCount > 0}
				<span
					class="ml-auto inline-flex items-center justify-center bg-gray-700 text-gray-300 text-[10px] font-semibold rounded-full h-5 min-w-5 px-1.5 sp:bg-[var(--chip)] sp:text-[var(--ink)] {$adminSidebarOpen
						? ''
						: 'sr-only'}"
					aria-hidden="true"
				>
					{facetsTotalCount}
				</span>
			{/if}
		</a>
		<a
			href="/admin/audience"
			class="flex items-center gap-3 px-3 py-2 rounded-lg transition-colors {isActive(
				'/admin/audience'
			)
				? 'bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300 sp:bg-[var(--accent-soft)] sp:text-[var(--accent)]'
				: 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 sp:text-[var(--ink)] sp:hover:bg-[var(--chip)]'}"
			title={!$adminSidebarOpen ? $t('admin.sidebar.audience') : undefined}
			aria-current={isActive('/admin/audience') ? 'page' : undefined}
		>
			<svg
				class="w-5 h-5 shrink-0"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
				aria-hidden="true"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0z"
				></path>
			</svg>

			<span class={$adminSidebarOpen ? '' : 'sr-only'}>{$t('admin.sidebar.audience')}</span>
			{#if audienceBadge > 0}
				<span
					class="ml-auto inline-flex items-center justify-center bg-gray-700 text-gray-300 text-[10px] font-semibold rounded-full h-5 min-w-5 px-1.5 sp:bg-[var(--chip)] sp:text-[var(--ink)] {$adminSidebarOpen
						? ''
						: 'sr-only'}"
					aria-hidden="true"
				>
					{audienceBadge}
				</span>
			{/if}
		</a>
		<a
			href="/admin/settings"
			class="flex items-center gap-3 px-3 py-2 rounded-lg transition-colors {isActive(
				'/admin/settings'
			)
				? 'bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300 sp:bg-[var(--accent-soft)] sp:text-[var(--accent)]'
				: 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 sp:text-[var(--ink)] sp:hover:bg-[var(--chip)]'}"
			title={!$adminSidebarOpen ? $t('admin.sidebar.settings') : undefined}
			aria-current={isActive('/admin/settings') ? 'page' : undefined}
		>
			<svg
				class="w-5 h-5 shrink-0"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
				aria-hidden="true"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"
				></path>

				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
				></path>
			</svg>

			<span class={$adminSidebarOpen ? '' : 'sr-only'}>{$t('admin.sidebar.settings')}</span>
		</a>
		<a
			href="/admin/help"
			class="flex items-center gap-3 px-3 py-2 rounded-lg transition-colors {isActive('/admin/help')
				? 'bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300 sp:bg-[var(--accent-soft)] sp:text-[var(--accent)]'
				: 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700 sp:text-[var(--ink)] sp:hover:bg-[var(--chip)]'}"
			title={!$adminSidebarOpen ? $t('admin.sidebar.help') : undefined}
			aria-current={isActive('/admin/help') ? 'page' : undefined}
		>
			<svg
				class="w-5 h-5 shrink-0"
				fill="none"
				viewBox="0 0 24 24"
				stroke="currentColor"
				aria-hidden="true"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					stroke-width="2"
					d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
				></path>
			</svg>

			<span class={$adminSidebarOpen ? '' : 'sr-only'}>{$t('admin.sidebar.help')}</span>
		</a>
	</nav>

	<!-- Version -->
	{#if $adminSidebarOpen}
		<div class="shrink-0 px-3 pb-3 pt-2 border-t border-gray-200 dark:border-gray-700">
			<div class="flex items-center justify-center gap-1.5">
				<span class="text-xs text-gray-600 dark:text-gray-400">{appVersion}</span>
				<button
					type="button"
					class="p-1 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 rounded transition-colors disabled:opacity-50"
					onclick={() => forceVersionCheck()}
					disabled={$isCheckingVersion}
					title={$t('admin.sidebar.check_for_updates')}
				>
					<svg
						class="w-3.5 h-3.5 {$isCheckingVersion ? 'animate-spin' : ''}"
						fill="none"
						viewBox="0 0 24 24"
						stroke="currentColor"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
						></path>
					</svg>
				</button>
			</div>
			{#if $newVersionAvailable}
				<div class="mt-1.5 text-center">
					<span
						class="inline-flex items-center gap-1 px-2 py-0.5 text-xs font-medium rounded-full bg-primary-100 text-primary-700 dark:bg-primary-900 dark:text-primary-300"
					>
						<svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M5 10l7-7m0 0l7 7m-7-7v18"
							></path>
						</svg>
						{$t('admin.sidebar.update_available')}
					</span>
				</div>
			{/if}
		</div>
	{/if}
</aside>
