<script lang="ts">
	import { inactiveZone, loadDragActions, type DragTriggers } from '$lib/admin/drag';
	/**
	 * HomepageSectionManager - Identical to ViewSectionManager but for the homepage
	 *
	 * Allows:
	 * - Drag-and-drop reordering of sections
	 * - Expanding sections to see/select individual items
	 * - Per-item selection (when none selected, shows all public items)
	 * - Drag-and-drop reordering of items within sections
	 */
	import { browser } from '$app/env';
	import { onMount, tick } from 'svelte';
	import { flip } from 'svelte/animate';
	import type { CustomContent } from '$lib/pocketbase';
	import {
		pb,
		VALID_LAYOUTS,
		getValidWidthsForLayout,
		isWidthValidForLayout,
		type SectionWidth
	} from '$lib/pocketbase';
	import AdminTagBadge from '$components/admin/AdminTagBadge.svelte';
	import SkillsCategoryManager from '$components/admin/SkillsCategoryManager.svelte';
	import ReorderAnnouncer from '$lib/components/admin/ReorderAnnouncer.svelte';
	import { t } from 'svelte-i18n';

	// Shared screen-reader announcer for keyboard + drag reorder (DRY).
	let reorderAnnouncer = $state<ReorderAnnouncer | undefined>(undefined);

	// Import DnD safely - only in browser
	let dndzone = $state.raw(inactiveZone);
	let TRIGGERS = $state.raw<DragTriggers | null>(null);
	let SHADOW_PLACEHOLDER_ITEM_ID: string = $state('');
	let dndLoaded = $state(false);

	onMount(async () => {
		if (browser) {
			const {
				dndzone: dnd,
				TRIGGERS: trig,
				SHADOW_PLACEHOLDER_ITEM_ID: shadow
			} = await loadDragActions();
			dndzone = dnd;
			TRIGGERS = trig;
			SHADOW_PLACEHOLDER_ITEM_ID = shadow;
			dndLoaded = true;
			applySavedItemOrder();
		}
		loadTestimonialLists();
	});

	const flipDurationMs = 200;

	// Section definitions - same as ViewSectionManager (label keys map to admin.view_editor.sections.*)
	const SECTION_DEFS: Record<string, { labelKey: string; collection: string }> = {
		experience: { labelKey: 'admin.view_editor.sections.experience', collection: 'experience' },
		projects: { labelKey: 'admin.view_editor.sections.projects', collection: 'projects' },
		education: { labelKey: 'admin.view_editor.sections.education', collection: 'education' },
		certifications: {
			labelKey: 'admin.view_editor.sections.certifications',
			collection: 'certifications'
		},
		awards: { labelKey: 'admin.view_editor.sections.awards', collection: 'awards' },
		skills: { labelKey: 'admin.view_editor.sections.skills', collection: 'skills' },
		posts: { labelKey: 'admin.view_editor.sections.posts', collection: 'posts' },
		talks: { labelKey: 'admin.view_editor.sections.talks', collection: 'talks' },
		contacts: { labelKey: 'admin.view_editor.sections.contacts', collection: 'contact_methods' },
		testimonials: {
			labelKey: 'admin.view_editor.sections.testimonials',
			collection: 'testimonials'
		}
	};

	// Props
	let {
		sections = $bindable(),
		sectionOrder = $bindable(),
		sectionItems = $bindable(),
		customContentItems = [],
		loading = false
	}: {
		sections: Record<
			string,
			{
				enabled: boolean;
				items: string[];
				expanded: boolean;
				layout: string;
				width: string;
				categoryOrder?: string[];
				disabledCategories?: string[];
				categoryDisplayModes?: Record<string, string>;
				featuredId?: string;
				list?: string;
			}
		>;
		sectionOrder: Array<{ id: string; key: string }>;
		sectionItems: Record<
			string,
			Array<{
				id: string;
				label: string;
				visibility: string;
				is_draft?: boolean;
				data: Record<string, unknown>;
				expand?: {
					admin_tags?: Array<{ id: string; name: string; color: string }>;
				};
			}>
		>;
		customContentItems: CustomContent[];
		loading?: boolean;
	} = $props();

	// Build a map for quick custom content title lookup
	let customContentTitleMap = $derived(
		new Map(customContentItems.map((item) => [item.id, item.title]))
	);

	// Apply saved item order after dndzone loads
	function applySavedItemOrder() {
		let didUpdate = false;
		for (const key of Object.keys(sections)) {
			const savedOrder = sections[key]?.items || [];
			const allItems = sectionItems[key] || [];

			if (savedOrder.length === 0 || allItems.length === 0) continue;

			const itemMap = new Map(allItems.map((item) => [item.id, item]));
			const selectedItems: typeof allItems = [];
			for (const id of savedOrder) {
				const item = itemMap.get(id);
				if (item) {
					selectedItems.push(item);
				}
			}

			const selectedSet = new Set(savedOrder);
			const unselectedItems = allItems.filter((item) => !selectedSet.has(item.id));

			sectionItems[key] = [...selectedItems, ...unselectedItems];
			didUpdate = true;
		}
		if (didUpdate) {
			updateSectionItems();
		}
	}

	function updateSections() {
		sections = { ...sections };
	}

	function updateSectionItems() {
		sectionItems = { ...sectionItems };
	}

	function isCustomSection(sectionKey: string): boolean {
		return sectionKey.startsWith('custom:');
	}

	// Get display label key for a section (returns null for custom content, which uses its title)
	function getSectionLabelKey(sectionKey: string): string | null {
		if (isCustomSection(sectionKey)) {
			return null;
		}
		return SECTION_DEFS[sectionKey]?.labelKey || null;
	}

	// Get custom section title (custom content uses its title directly)
	function getCustomSectionTitle(sectionKey: string): string {
		const customId = sectionKey.replace('custom:', '');
		const title = customContentTitleMap.get(customId);
		return title ? `Custom: ${title}` : `Custom: ${customId.slice(0, 8)}...`;
	}

	function toggleSection(key: string) {
		sections[key].enabled = !sections[key].enabled;
		updateSections();
	}

	function toggleSectionExpand(key: string) {
		sections[key].expanded = !sections[key].expanded;
		updateSections();
	}

	function toggleItem(sectionKey: string, itemId: string) {
		const idx = sections[sectionKey].items.indexOf(itemId);
		if (idx === -1) {
			sections[sectionKey].items.push(itemId);
		} else {
			sections[sectionKey].items.splice(idx, 1);
		}
		updateSections();
	}

	function selectAllItems(sectionKey: string) {
		// Add visible choices without dropping saved picks that are currently private or draft.
		const selected = new Set(sections[sectionKey].items);
		const additions = (sectionItems[sectionKey] || [])
			.filter((item) => item.visibility === 'public' && !item.is_draft && !selected.has(item.id))
			.map((item) => item.id);
		sections[sectionKey].items = [...sections[sectionKey].items, ...additions];
		updateSections();
	}

	function clearAllItems(sectionKey: string) {
		sections[sectionKey].items = [];
		updateSections();
	}

	function updateSectionWidth(sectionKey: string, width: string) {
		sections[sectionKey].width = width;
		updateSections();
	}

	// Distinct testimonial list labels in use, for the section list autocomplete (#283).
	let existingLists = $state<string[]>([]);
	async function loadTestimonialLists() {
		try {
			const res = await fetch('/api/testimonials/lists', {
				headers: pb.authStore.isValid
					? { Authorization: `Bearer ${pb.authStore.token}` }
					: undefined
			});
			if (res.ok) {
				const data = await res.json();
				existingLists = Array.isArray(data.lists) ? data.lists : [];
			}
		} catch {
			/* non-fatal: autocomplete is a convenience */
		}
	}

	function updateSectionList(sectionKey: string, list: string) {
		sections[sectionKey].list = list.trim();
		updateSections();
	}

	function updateSectionLayout(sectionKey: string, layout: string) {
		sections[sectionKey].layout = layout;
		if (!isWidthValidForLayout(sectionKey, layout, sections[sectionKey].width as SectionWidth)) {
			sections[sectionKey].width = 'full';
		}
		updateSections();
	}

	// Keyboard-accessible section reordering
	function moveSection(sectionId: string, direction: 'up' | 'down') {
		const idx = sectionOrder.findIndex((s) => s.id === sectionId);
		if (idx === -1) return;
		if (direction === 'up' && idx === 0) return;
		if (direction === 'down' && idx === sectionOrder.length - 1) return;
		const newOrder = [...sectionOrder];
		const targetIdx = direction === 'up' ? idx - 1 : idx + 1;
		[newOrder[idx], newOrder[targetIdx]] = [newOrder[targetIdx], newOrder[idx]];
		sectionOrder = newOrder;
		updateSections();
	}

	// Drag-drop handlers for section reordering
	function handleSectionDndConsider(
		e: CustomEvent<{ items: typeof sectionOrder; info: { trigger: string } }>
	) {
		sectionOrder = e.detail.items.filter((item) => item.id !== SHADOW_PLACEHOLDER_ITEM_ID);
	}

	function handleSectionDndFinalize(
		e: CustomEvent<{ items: typeof sectionOrder; info: { trigger: string } }>
	) {
		sectionOrder = e.detail.items.filter((item) => item.id !== SHADOW_PLACEHOLDER_ITEM_ID);
	}

	// Drag-drop handlers for item reordering within a section
	// Note: dndzone now works with publicItems (filtered list)
	function handleItemDndConsider(
		sectionKey: string,
		e: CustomEvent<{
			items: Array<{
				id: string;
				label: string;
				visibility: string;
				is_draft?: boolean;
				data: Record<string, unknown>;
			}>;
			info: { trigger: string };
		}>
	) {
		// Update sectionItems with the reordered public items
		const publicItems = e.detail.items;
		// Non-public items = private, unlisted, or draft - keep them at the end (not shown in UI)
		const nonPublicItems = (sectionItems[sectionKey] || []).filter(
			(i) => i.visibility !== 'public' || i.is_draft
		);
		sectionItems[sectionKey] = [...publicItems, ...nonPublicItems];
		updateSectionItems();
	}

	function handleItemDndFinalize(
		sectionKey: string,
		e: CustomEvent<{
			items: Array<{
				id: string;
				label: string;
				visibility: string;
				is_draft?: boolean;
				data: Record<string, unknown>;
			}>;
			info: { trigger: string; id?: string };
		}>
	) {
		const trigger = e.detail.info?.trigger;
		const finalPublicItems = e.detail.items.filter(
			(item) => item.id !== SHADOW_PLACEHOLDER_ITEM_ID
		);
		// Non-public items = private, unlisted, or draft - keep them at the end (not shown in UI)
		const nonPublicItems = (sectionItems[sectionKey] || []).filter(
			(i) => i.visibility !== 'public' || i.is_draft
		);
		sectionItems[sectionKey] = [...finalPublicItems, ...nonPublicItems];
		updateSectionItems();

		if (trigger === TRIGGERS?.DROPPED_INTO_ZONE || trigger === TRIGGERS?.DROPPED_INTO_ANOTHER) {
			updateItemsOrderFromDisplay(sectionKey);
			// Announce the dropped item's new position for screen-reader users.
			const droppedId = e.detail.info?.id;
			const droppedIdx = finalPublicItems.findIndex((i) => i.id === droppedId);
			if (droppedIdx !== -1) {
				announceItemMove(
					finalPublicItems[droppedIdx].label,
					droppedIdx + 1,
					finalPublicItems.length
				);
			}
		}
	}

	function updateItemsOrderFromDisplay(sectionKey: string) {
		// Get the order from the public items
		const publicItems = (sectionItems[sectionKey] || []).filter(
			(i) => i.visibility === 'public' && !i.is_draft
		);
		const displayOrder = publicItems.map((i) => i.id);
		const selectedSet = new Set(sections[sectionKey].items);
		const displayed = new Set(displayOrder);
		sections[sectionKey].items = [
			...displayOrder.filter((id) => selectedSet.has(id)),
			// These picks have no visible row to reorder. Keep them until explicitly cleared.
			...sections[sectionKey].items.filter((id) => !displayed.has(id))
		];
		updateSections();
	}

	// Announce a reorder change for screen-reader users (position is 1-based).
	function announceItemMove(label: string, position: number, total: number) {
		reorderAnnouncer?.announce(
			$t('admin.view_editor.sections.item_reorder_announce', {
				values: { item: label, position, total }
			})
		);
	}

	// Keyboard-accessible item reordering within a section (complements drag).
	// Swaps the item with its adjacent neighbor in the displayed public list and
	// reuses the existing drag persistence path (updateItemsOrderFromDisplay).
	async function moveSectionItem(
		sectionKey: string,
		index: number,
		direction: 'up' | 'down',
		btn: HTMLButtonElement
	) {
		const allItems = sectionItems[sectionKey] || [];
		const publicItems = allItems.filter((i) => i.visibility === 'public' && !i.is_draft);
		const targetIdx = direction === 'up' ? index - 1 : index + 1;
		if (targetIdx < 0 || targetIdx >= publicItems.length) return;

		const moved = publicItems[index];
		const newPublic = [...publicItems];
		[newPublic[index], newPublic[targetIdx]] = [newPublic[targetIdx], newPublic[index]];

		// Rebuild sectionItems as [reordered public, ...non-public] (same shape the
		// drag handlers maintain) then persist selection order via the shared path.
		const nonPublicItems = allItems.filter((i) => i.visibility !== 'public' || i.is_draft);
		sectionItems[sectionKey] = [...newPublic, ...nonPublicItems];
		updateSectionItems();
		updateItemsOrderFromDisplay(sectionKey);

		announceItemMove(moved.label, targetIdx + 1, publicItems.length);

		// Keyed {#each} keeps focus on the moving button; redirect at a boundary
		// where the pressed button becomes disabled and would blur to <body>.
		await tick();
		if (btn.disabled) {
			const opposite = direction === 'up' ? 'down' : 'up';
			btn.parentElement?.querySelector<HTMLButtonElement>(`[data-move="${opposite}"]`)?.focus();
		}
	}
</script>

<div class="space-y-4">
	<!-- Polite live region for keyboard + drag reorder announcements -->
	<ReorderAnnouncer bind:this={reorderAnnouncer} />
	<div class="flex items-center justify-between">
		<div>
			<h2 class="text-lg font-semibold text-gray-900 dark:text-white">
				{$t('admin.view_editor.sections.title')}
			</h2>
			<p class="text-sm text-gray-500">{$t('admin.homepage.sections_description')}</p>
		</div>
	</div>

	{#if customContentItems.length > 0}
		<div
			class="mt-3 p-3 bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 rounded-lg"
		>
			<p class="text-sm text-blue-700 dark:text-blue-300">
				{@html $t('admin.homepage.custom_content_note')}
			</p>
		</div>
	{/if}

	{#if loading}
		<div class="animate-pulse text-center py-8">{$t('admin.homepage.loading_sections')}</div>
	{:else}
		{#key dndLoaded}
			<div
				class="space-y-3"
				use:dndzone={{ items: sectionOrder, flipDurationMs, type: 'homepage-sections' }}
				onconsider={handleSectionDndConsider}
				onfinalize={handleSectionDndFinalize}
			>
				{#each sectionOrder as sectionItem (sectionItem.id)}
					{@const sectionIdx = sectionOrder.findIndex((s) => s.id === sectionItem.id)}
					{@const sectionKey = sectionItem.key}
					{@const isCustom = isCustomSection(sectionKey)}
					{@const sectionLabelKey = getSectionLabelKey(sectionKey)}
					{@const sectionLabel = sectionLabelKey
						? $t(sectionLabelKey)
						: getCustomSectionTitle(sectionKey)}
					{@const sectionConfig = sections[sectionKey] || {
						enabled: false,
						items: [],
						expanded: false,
						layout: 'default',
						width: 'full'
					}}
					{@const items = isCustom ? [] : sectionItems[sectionKey] || []}
					{@const publicItems = items.filter((i) => i.visibility === 'public' && !i.is_draft)}
					{@const publicItemIds = new Set(publicItems.map((i) => i.id))}
					{@const selectedPublicCount = sectionConfig.items.filter((id) =>
						publicItemIds.has(id)
					).length}
					{@const layoutKey = isCustom ? 'custom' : sectionKey}

					<div
						class="border border-gray-200 dark:border-gray-700 rounded-lg overflow-hidden bg-white dark:bg-gray-900"
						animate:flip={{ duration: flipDurationMs }}
					>
						<!-- Section Header -->
						<div
							class="flex flex-wrap items-center justify-between p-3 bg-gray-50 dark:bg-gray-800/50"
						>
							<div class="flex items-center gap-3">
								<!-- Drag Handle + Keyboard reorder -->
								<div class="flex items-center gap-1">
									<div
										class="cursor-grab active:cursor-grabbing p-2 min-w-[44px] min-h-[44px] flex items-center justify-center rounded hover:bg-gray-200 dark:hover:bg-gray-700"
										title={$t('admin.view_editor.sections.drag_to_reorder')}
									>
										<svg
											class="w-6 h-6 text-gray-600 dark:text-gray-300"
											fill="none"
											viewBox="0 0 24 24"
											stroke="currentColor"
											stroke-width="2"
										>
											<path stroke-linecap="round" stroke-linejoin="round" d="M4 8h16M4 16h16" />
										</svg>
									</div>
									<button
										type="button"
										disabled={sectionIdx === 0}
										onclick={() => moveSection(sectionItem.id, 'up')}
										aria-label={$t('admin.view_editor.sections.move_up', {
											values: { section: sectionLabel }
										})}
										class="p-1 rounded hover:bg-gray-200 dark:hover:bg-gray-700 disabled:opacity-30 disabled:cursor-not-allowed"
									>
										<svg
											class="w-4 h-4 text-gray-600 dark:text-gray-300"
											fill="none"
											viewBox="0 0 24 24"
											stroke="currentColor"
											stroke-width="2"
											><path
												stroke-linecap="round"
												stroke-linejoin="round"
												d="M5 15l7-7 7 7"
											/></svg
										>
									</button>
									<button
										type="button"
										disabled={sectionIdx === sectionOrder.length - 1}
										onclick={() => moveSection(sectionItem.id, 'down')}
										aria-label={$t('admin.view_editor.sections.move_down', {
											values: { section: sectionLabel }
										})}
										class="p-1 rounded hover:bg-gray-200 dark:hover:bg-gray-700 disabled:opacity-30 disabled:cursor-not-allowed"
									>
										<svg
											class="w-4 h-4 text-gray-600 dark:text-gray-300"
											fill="none"
											viewBox="0 0 24 24"
											stroke="currentColor"
											stroke-width="2"
											><path
												stroke-linecap="round"
												stroke-linejoin="round"
												d="M19 9l-7 7-7-7"
											/></svg
										>
									</button>
								</div>
								<button
									type="button"
									class="w-10 h-6 rounded-full transition-colors relative
									{sectionConfig.enabled ? 'bg-primary-600' : 'bg-gray-300 dark:bg-gray-600'}"
									onclick={() => toggleSection(sectionKey)}
									aria-label={$t('admin.homepage.toggle_section', {
										values: { section: sectionLabel }
									})}
								>
									<span
										class="absolute top-1 w-4 h-4 bg-white rounded-full transition-transform shadow-sm
										{sectionConfig.enabled ? 'left-5' : 'left-1'}"
									></span>
								</button>
								<span class="font-medium text-gray-900 dark:text-white">{sectionLabel}</span>
								{#if !isCustom}
									<span class="text-xs text-gray-500">
										{#if selectedPublicCount > 0}
											{selectedPublicCount} {$t('admin.view_editor.sections.selected')}
										{:else if sectionConfig.enabled}
											{$t('admin.view_editor.sections.all_items', {
												values: { count: publicItems.length }
											})}
										{:else}
											{publicItems.length} {$t('admin.view_editor.sections.available')}
										{/if}
									</span>
								{/if}
							</div>

							<div class="flex items-center gap-2">
								<!-- Layout/Width Selectors -->
								<div class="hidden lg:flex items-center gap-2">
									{#if sectionConfig.enabled}
										{@const validWidths = getValidWidthsForLayout(layoutKey, sectionConfig.layout)}
										{#if validWidths.length > 1}
											<div
												class="flex items-center gap-1"
												title={$t('admin.homepage.section_width_title')}
											>
												<select
													class="text-xs border border-gray-300 dark:border-gray-600 rounded px-2 py-1 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300"
													value={sectionConfig.width}
													onchange={(e) => updateSectionWidth(sectionKey, e.currentTarget.value)}
													onclick={(e) => e.stopPropagation()}
												>
													{#each validWidths as widthOption}
														<option value={widthOption.value}>{widthOption.label}</option>
													{/each}
												</select>
											</div>
										{/if}
									{/if}

									{#if sectionConfig.enabled && VALID_LAYOUTS[layoutKey]}
										{@const layoutConfig = VALID_LAYOUTS[layoutKey]}
										<select
											class="text-xs border border-gray-300 dark:border-gray-600 rounded px-2 py-1 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300"
											value={sectionConfig.layout}
											onchange={(e) => updateSectionLayout(sectionKey, e.currentTarget.value)}
											onclick={(e) => e.stopPropagation()}
											title={$t('admin.homepage.section_layout_title')}
										>
											{#each layoutConfig.layouts as layoutOption}
												<option value={layoutOption}
													>{layoutConfig.labels[layoutOption] || layoutOption}</option
												>
											{/each}
										</select>
									{/if}
								</div>

								{#if sectionConfig.enabled && items.length > 0 && !isCustom}
									<button
										type="button"
										class="p-1 text-gray-500 hover:text-gray-700 dark:hover:text-gray-300 min-w-[44px] min-h-[44px] flex items-center justify-center"
										onclick={() => toggleSectionExpand(sectionKey)}
										aria-label={$t(
											sectionConfig.expanded
												? 'admin.homepage.collapse_section'
												: 'admin.homepage.expand_section',
											{ values: { section: sectionLabel } }
										)}
									>
										<svg
											class="w-5 h-5 transition-transform {sectionConfig.expanded
												? 'rotate-180'
												: ''}"
											fill="none"
											viewBox="0 0 24 24"
											stroke="currentColor"
										>
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M19 9l-7 7-7-7"
											/>
										</svg>
									</button>
								{/if}
							</div>
						</div>

						<!-- Section Items (expanded) -->
						{#if sectionConfig.enabled && sectionConfig.expanded && publicItems.length > 0 && !isCustom}
							<div class="p-3 border-t border-gray-200 dark:border-gray-700">
								{#if sectionKey === 'testimonials'}
									<div
										class="mb-4 p-3 bg-gray-50 dark:bg-gray-800/50 rounded-lg border border-gray-100 dark:border-gray-700"
									>
										<label
											for="list-{sectionKey}"
											class="text-xs font-medium text-gray-500 uppercase mb-1 block"
										>
											{$t('admin.homepage.testimonial_list_label')}
										</label>
										<input
											id="list-{sectionKey}"
											type="text"
											value={sectionConfig.list || ''}
											list="testimonial-lists-{sectionKey}"
											placeholder={$t('admin.homepage.testimonial_list_placeholder')}
											aria-describedby="list-help-{sectionKey}"
											class="w-full text-sm border border-gray-300 dark:border-gray-600 rounded px-2 py-1.5 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300"
											onchange={(e) => updateSectionList(sectionKey, e.currentTarget.value)}
											onclick={(e) => e.stopPropagation()}
										/>
										<datalist id="testimonial-lists-{sectionKey}">
											{#each existingLists as l (l)}
												<option value={l}></option>
											{/each}
										</datalist>
										<p
											id="list-help-{sectionKey}"
											class="mt-1 text-xs text-gray-500 dark:text-gray-400"
										>
											{$t('admin.homepage.testimonial_list_help')}
										</p>
									</div>
								{/if}
								<!-- Mobile Layout/Width Controls -->
								<div
									class="lg:hidden grid grid-cols-1 gap-3 mb-4 p-3 bg-gray-50 dark:bg-gray-800/50 rounded-lg border border-gray-100 dark:border-gray-700"
								>
									{#if sectionConfig.enabled}
										{@const validWidths = getValidWidthsForLayout(layoutKey, sectionConfig.layout)}
										{#if validWidths.length > 1}
											<div>
												<label
													for="width-mobile-{sectionKey}"
													class="text-xs font-medium text-gray-500 uppercase mb-1 block"
													>{$t('admin.view_editor.sections.width_label')}</label
												>
												<div class="flex items-center gap-2">
													<div class="flex gap-0.5">
														{#if sectionConfig.width === 'half'}
															<div class="w-2 h-4 bg-primary-500 rounded-sm"></div>
															<div class="w-2 h-4 bg-gray-300 dark:bg-gray-600 rounded-sm"></div>
														{:else if sectionConfig.width === 'third'}
															<div class="w-1.5 h-4 bg-primary-500 rounded-sm"></div>
															<div class="w-1.5 h-4 bg-gray-300 dark:bg-gray-600 rounded-sm"></div>
															<div class="w-1.5 h-4 bg-gray-300 dark:bg-gray-600 rounded-sm"></div>
														{:else}
															<div class="w-5 h-4 bg-primary-500 rounded-sm"></div>
														{/if}
													</div>
													<select
														id="width-mobile-{sectionKey}"
														class="text-sm border border-gray-300 dark:border-gray-600 rounded px-2 py-1.5 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300 w-full"
														value={sectionConfig.width}
														onchange={(e) => updateSectionWidth(sectionKey, e.currentTarget.value)}
													>
														{#each validWidths as widthOption}
															<option value={widthOption.value}>{widthOption.label}</option>
														{/each}
													</select>
												</div>
											</div>
										{/if}

										{#if VALID_LAYOUTS[layoutKey]}
											{@const layoutConfig = VALID_LAYOUTS[layoutKey]}
											<div>
												<label
													for="layout-mobile-{sectionKey}"
													class="text-xs font-medium text-gray-500 uppercase mb-1 block"
													>{$t('admin.view_editor.sections.layout_label')}</label
												>
												<select
													id="layout-mobile-{sectionKey}"
													class="text-sm border border-gray-300 dark:border-gray-600 rounded px-2 py-1.5 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300 w-full"
													value={sectionConfig.layout}
													onchange={(e) => updateSectionLayout(sectionKey, e.currentTarget.value)}
												>
													{#each layoutConfig.layouts as layoutOption}
														<option value={layoutOption}
															>{layoutConfig.labels[layoutOption] || layoutOption}</option
														>
													{/each}
												</select>
											</div>
										{/if}
									{/if}
								</div>

								{#if sectionKey === 'skills'}
									<!-- Skills use category-based management -->
									<SkillsCategoryManager
										items={sectionItems['skills'] || []}
										bind:selectedItems={sections['skills'].items}
										bind:categoryOrder={sections['skills'].categoryOrder}
										bind:disabledCategories={sections['skills'].disabledCategories}
										bind:categoryDisplayModes={sections['skills'].categoryDisplayModes}
										sectionLayout={sections['skills'].layout || 'grouped'}
										onUpdate={updateSections}
									/>
								{:else}
									<!-- Standard items list for other sections -->
									<div class="flex items-center justify-between mb-2">
										<p class="text-xs text-gray-500">
											{selectedPublicCount === 0
												? $t('admin.view_editor.sections.select_all_hint')
												: $t('admin.view_editor.sections.items_selected', {
														values: { count: selectedPublicCount, total: publicItems.length }
													})}
										</p>
										<div class="flex gap-2">
											<button
												type="button"
												class="text-xs text-primary-600 hover:underline"
												onclick={() => selectAllItems(sectionKey)}
											>
												{$t('admin.view_editor.sections.select_all')}
											</button>
											<button
												type="button"
												class="text-xs text-gray-500 hover:underline"
												onclick={() => clearAllItems(sectionKey)}
											>
												{$t('admin.view_editor.sections.clear')}
											</button>
										</div>
									</div>

									<div
										class="space-y-1 max-h-64 overflow-y-auto"
										use:dndzone={{
											items: publicItems,
											flipDurationMs,
											type: `items-${sectionKey}`,
											dragDisabled: false,
											dropFromOthersDisabled: true
										}}
										onconsider={(e: Parameters<typeof handleItemDndConsider>[1]) =>
											handleItemDndConsider(sectionKey, e)}
										onfinalize={(e: Parameters<typeof handleItemDndFinalize>[1]) =>
											handleItemDndFinalize(sectionKey, e)}
									>
										{#each publicItems as item, itemIdx (item.id)}
											{@const isSelected = sectionConfig.items.includes(item.id)}
											<div
												class="flex items-center gap-2 p-2 rounded hover:bg-gray-100 dark:hover:bg-gray-800 bg-white dark:bg-gray-900"
												animate:flip={{ duration: flipDurationMs }}
											>
												<div
													class="cursor-grab active:cursor-grabbing p-1.5 min-w-[44px] min-h-[44px] flex items-center justify-center rounded hover:bg-gray-200 dark:hover:bg-gray-700"
													title={$t('admin.view_editor.sections.drag_to_reorder')}
												>
													<svg
														class="w-5 h-5 text-gray-500 dark:text-gray-400"
														fill="none"
														viewBox="0 0 24 24"
														stroke="currentColor"
														stroke-width="2"
													>
														<path
															stroke-linecap="round"
															stroke-linejoin="round"
															d="M4 8h16M4 16h16"
														/>
													</svg>
												</div>
												<!-- Keyboard-accessible reorder controls (complement drag) -->
												<div class="flex flex-col flex-shrink-0">
													<button
														type="button"
														data-move="up"
														class="p-0.5 rounded hover:bg-gray-200 dark:hover:bg-gray-700 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30 disabled:cursor-not-allowed"
														disabled={itemIdx === 0}
														onclick={(e) =>
															moveSectionItem(sectionKey, itemIdx, 'up', e.currentTarget)}
														aria-label={$t('admin.view_editor.sections.item_move_up', {
															values: { item: item.label }
														})}
													>
														<svg
															class="w-3.5 h-3.5"
															fill="none"
															viewBox="0 0 24 24"
															stroke="currentColor"
															stroke-width="2.5"
															aria-hidden="true"
														>
															<path
																stroke-linecap="round"
																stroke-linejoin="round"
																d="M5 15l7-7 7 7"
															/>
														</svg>
													</button>
													<button
														type="button"
														data-move="down"
														class="p-0.5 rounded hover:bg-gray-200 dark:hover:bg-gray-700 text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 disabled:opacity-30 disabled:cursor-not-allowed"
														disabled={itemIdx === publicItems.length - 1}
														onclick={(e) =>
															moveSectionItem(sectionKey, itemIdx, 'down', e.currentTarget)}
														aria-label={$t('admin.view_editor.sections.item_move_down', {
															values: { item: item.label }
														})}
													>
														<svg
															class="w-3.5 h-3.5"
															fill="none"
															viewBox="0 0 24 24"
															stroke="currentColor"
															stroke-width="2.5"
															aria-hidden="true"
														>
															<path
																stroke-linecap="round"
																stroke-linejoin="round"
																d="M19 9l-7 7-7-7"
															/>
														</svg>
													</button>
												</div>
												<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
												<label
													class="flex items-center gap-2 flex-1 cursor-pointer"
													onpointerdown={(e) => e.stopPropagation()}
													onmousedown={(e) => e.stopPropagation()}
													ontouchstart={(e) => e.stopPropagation()}
												>
													<input
														type="checkbox"
														checked={isSelected}
														onchange={() => toggleItem(sectionKey, item.id)}
														onclick={(e) => e.stopPropagation()}
														class="w-4 h-4 text-primary-600 rounded border-gray-300"
													/>
													<div class="flex-1 min-w-0">
														<span class="block text-sm text-gray-700 dark:text-gray-300 truncate">
															{item.label}
														</span>
														{#if item.expand?.admin_tags && item.expand.admin_tags.length > 0}
															<div class="flex gap-1 mt-1 flex-wrap">
																{#each item.expand.admin_tags as tag (tag.id)}
																	<AdminTagBadge name={tag.name} color={tag.color} />
																{/each}
															</div>
														{/if}
													</div>
												</label>
											</div>
										{/each}
									</div>

									{#if sectionKey === 'testimonials' && (sectionConfig.layout === 'featured' || sectionConfig.layout === 'carousel')}
										{@const selectedTestimonials = (sectionItems['testimonials'] || []).filter(
											(t) => sectionConfig.items.includes(t.id)
										)}
										{#if selectedTestimonials.length > 0}
											<div class="mt-4 pt-4 border-t border-gray-200 dark:border-gray-700">
												<label
													for="homepage-featured-testimonial"
													class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2"
												>
													{sectionConfig.layout === 'featured'
														? $t('admin.view_editor.sections.featured_testimonial_label')
														: $t('admin.view_editor.sections.primary_testimonial_label')}
												</label>
												<select
													id="homepage-featured-testimonial"
													class="w-full text-sm border border-gray-300 dark:border-gray-600 rounded-lg px-3 py-2 bg-white dark:bg-gray-800 text-gray-700 dark:text-gray-300"
													value={sectionConfig.featuredId || ''}
													onchange={(e) => {
														sections['testimonials'].featuredId =
															e.currentTarget.value || undefined;
														updateSections();
													}}
												>
													<option value=""
														>{$t('admin.view_editor.sections.use_global_featured')}</option
													>
													{#each selectedTestimonials as testimonial}
														<option value={testimonial.id}>{testimonial.label}</option>
													{/each}
												</select>
											</div>
										{/if}
									{/if}
								{/if}
							</div>
						{/if}
					</div>
				{/each}
			</div>
		{/key}
	{/if}
</div>
